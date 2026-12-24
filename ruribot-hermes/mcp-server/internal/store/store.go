// Package store is the case engine: loan cases, documents, packets, decisions, timeline, audit and
// consent in Postgres (plan S8, S9). Every write sets its timestamps from s.Now(), so tests can move time.
// The audit, timeline and decisions tables are append-only here; the only deletes of case data are in
// purge.go (D24).
package store

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"ruribot/internal/rules"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

var (
	ErrNotFound       = errors.New("store: not found")
	ErrOpenCaseExists = errors.New("store: an open case already exists for this account")
	ErrDailyCap       = errors.New("store: the daily limit of new cases is reached")
	ErrDocCap         = errors.New("store: the case has the maximum number of documents")
	ErrWrongStatus    = errors.New("store: the case status does not allow this")
	ErrStaleVersion   = errors.New("store: the packet version is not the latest")
	ErrNoNewDocument  = errors.New("store: no document was added since the last decision")
)

// MaxDocsPerCase caps the documents of one case (D3).
const MaxDocsPerCase = 20

// Advisory lock keys.
const (
	lockMigrate    = 727401
	lockCreateCase = 727402
	lockPurge      = 727403
)

var manila = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Manila")
	if err != nil {
		return time.FixedZone("Asia/Manila", 8*3600) // no DST there
	}
	return loc
}()

var extByMediaType = map[string]string{
	"image/jpeg":      "jpg",
	"image/png":       "png",
	"image/webp":      "webp",
	"image/gif":       "gif",
	"application/pdf": "pdf",
}

type Case struct {
	ID                                       int64
	CaseNo, Product, Applicant, Lang, Status string
	TgUserID                                 int64
	ManilaDate, CreatedAt                    time.Time
	SubmittedAt, DecidedAt                   *time.Time
}

type NewDocument struct {
	Raw                                          map[string]any
	Fields                                       rules.Doc
	Source, ReaderModel, PromptSHA256, MediaType string
	Bytes                                        []byte
}

type Document struct {
	ID                                                       int64
	FileLabel                                                string
	Raw                                                      map[string]any
	Fields                                                   rules.Doc
	Source, ReaderModel, PromptSHA256, FileSHA256, MediaType string
	SizeBytes                                                int
	CreatedAt                                                time.Time
}

type Packet struct {
	Version          int
	Markdown, SHA256 string
	CreatedAt        time.Time
}

type NewDecision struct {
	CaseNo, Decision, TellerName, Reason, InitDataHash string
	TellerTgID                                         int64
	RequestedItems                                     []string
	PacketVersion                                      int
	AuditArgs                                          json.RawMessage
}

type Decision struct {
	Decision, TellerName, Reason string
	TellerTgID                   int64
	RequestedItems               []string
	PacketVersion                int
	PacketSHA256                 string
	At                           time.Time
}

type Event struct {
	At          time.Time
	Step, Actor string
	Detail      json.RawMessage
}

type Audit struct {
	At                            time.Time
	Endpoint, Tool, Actor, CaseNo string
	Args, Result                  json.RawMessage
	OK                            bool
	Error                         string
}

type Notification struct {
	CaseID, ChatID                 int64
	Bot, Kind, Body, Status, Error string
}

// Store is safe for concurrent use. Call SetClock before sharing it.
type Store struct {
	pool *pgxpool.Pool
	now  func() time.Time
}

// execer is satisfied by both *pgxpool.Pool and pgx.Tx.
type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// Open connects, pings up to 10 times 2 s apart, and applies pending migrations.
func Open(ctx context.Context, url string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, errors.New("store: invalid database URL") // the parse error can echo the URL
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("store: open: %w", err)
	}
	for attempt := 1; ; attempt++ {
		err = pool.Ping(ctx)
		if err == nil {
			break
		}
		if attempt == 10 {
			pool.Close()
			return nil, fmt.Errorf("store: ping: %w", err)
		}
		select {
		case <-ctx.Done():
			pool.Close()
			return nil, ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
	s := &Store{pool: pool, now: time.Now}
	if err := s.migrate(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) migrate(ctx context.Context) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("store: migrate: %w", err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", lockMigrate); err != nil {
		return fmt.Errorf("store: migrate lock: %w", err)
	}
	if _, err := tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version int PRIMARY KEY,
  applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return fmt.Errorf("store: migrate: %w", err)
	}
	names, err := fs.Glob(migrationsFS, "migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(names)
	for _, name := range names {
		base := strings.TrimPrefix(name, "migrations/")
		prefix, _, ok := strings.Cut(base, "_")
		version, err := strconv.Atoi(prefix)
		if !ok || err != nil {
			return fmt.Errorf("store: migration %s: name must be NNN_*.sql", base)
		}
		var applied bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)",
			version).Scan(&applied); err != nil {
			return fmt.Errorf("store: migrate: %w", err)
		}
		if applied {
			continue
		}
		body, err := migrationsFS.ReadFile(name)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(body)); err != nil { // no args: simple protocol, many statements
			return fmt.Errorf("store: migration %s: %w", base, err)
		}
		if _, err := tx.Exec(ctx, "INSERT INTO schema_migrations (version, applied_at) VALUES ($1, $2)",
			version, s.Now()); err != nil {
			return fmt.Errorf("store: migration %s: %w", base, err)
		}
	}
	return tx.Commit(ctx)
}

func (s *Store) Close() { s.pool.Close() }

// SetClock replaces time.Now for every timestamp the store writes and every Manila date it computes.
func (s *Store) SetClock(now func() time.Time) { s.now = now }

func (s *Store) Now() time.Time { return s.now() }

func actorFor(tg int64) string { return fmt.Sprintf("tg:%d", tg) }

func isOpen(status string) bool {
	return status == "collecting" || status == "in_review" || status == "more_info"
}

func acceptsDocuments(status string) bool { return status == "collecting" || status == "more_info" }

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// jsonArg turns raw JSON into a jsonb argument: def when empty ("" means SQL NULL).
func jsonArg(b json.RawMessage, def string) any {
	if len(b) == 0 {
		if def == "" {
			return nil
		}
		return def
	}
	return string(b)
}

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// ---- core ----

// ImportCore replaces both core tables and records the import, in one transaction.
func (s *Store) ImportCore(ctx context.Context, cs []rules.Customer, ls []rules.Loan) (time.Time, error) {
	asOf := s.Now()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return time.Time{}, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "DELETE FROM core_customers"); err != nil {
		return time.Time{}, err
	}
	if _, err := tx.Exec(ctx, "DELETE FROM core_loans"); err != nil {
		return time.Time{}, err
	}
	crows := make([][]any, len(cs))
	for i, c := range cs {
		crows[i] = []any{c.CustomerID, c.FullName, c.BirthDate, c.Address, c.MemberSince}
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"core_customers"},
		[]string{"customer_id", "full_name", "birth_date", "address", "member_since"},
		pgx.CopyFromRows(crows)); err != nil {
		return time.Time{}, fmt.Errorf("store: import customers: %w", err)
	}
	lrows := make([][]any, len(ls))
	for i, l := range ls {
		lrows[i] = []any{l.LoanID, l.CustomerID, l.Product, l.AmountPHP, l.Released, l.Due, l.Status}
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"core_loans"},
		[]string{"loan_id", "customer_id", "product", "amount_php", "released", "due", "status"},
		pgx.CopyFromRows(lrows)); err != nil {
		return time.Time{}, fmt.Errorf("store: import loans: %w", err)
	}
	if _, err := tx.Exec(ctx, "INSERT INTO core_import (as_of, customers, loans) VALUES ($1, $2, $3)",
		asOf, len(cs), len(ls)); err != nil {
		return time.Time{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return time.Time{}, err
	}
	return asOf, nil
}

// Core returns the imported rows (in seed order: the seed is sorted by id) and the latest import time.
func (s *Store) Core(ctx context.Context) ([]rules.Customer, []rules.Loan, time.Time, error) {
	rows, err := s.pool.Query(ctx, `SELECT customer_id, full_name, birth_date, address, member_since
  FROM core_customers ORDER BY customer_id`)
	if err != nil {
		return nil, nil, time.Time{}, err
	}
	cs, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (rules.Customer, error) {
		var c rules.Customer
		err := r.Scan(&c.CustomerID, &c.FullName, &c.BirthDate, &c.Address, &c.MemberSince)
		return c, err
	})
	if err != nil {
		return nil, nil, time.Time{}, err
	}
	rows, err = s.pool.Query(ctx, `SELECT loan_id, customer_id, product, amount_php, released, due, status
  FROM core_loans ORDER BY loan_id`)
	if err != nil {
		return nil, nil, time.Time{}, err
	}
	ls, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (rules.Loan, error) {
		var l rules.Loan
		err := r.Scan(&l.LoanID, &l.CustomerID, &l.Product, &l.AmountPHP, &l.Released, &l.Due, &l.Status)
		return l, err
	})
	if err != nil {
		return nil, nil, time.Time{}, err
	}
	var asOf time.Time
	err = s.pool.QueryRow(ctx, "SELECT as_of FROM core_import ORDER BY id DESC LIMIT 1").Scan(&asOf)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, time.Time{}, err
	}
	return cs, ls, asOf, nil
}

// ---- consent ----

func (s *Store) HasConsent(ctx context.Context, tg int64, version string) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM consents WHERE tg_user_id = $1 AND version = $2)",
		tg, version).Scan(&ok)
	return ok, err
}

// AddConsent records consent once; it returns the time of the first consent.
func (s *Store) AddConsent(ctx context.Context, tg int64, version string) (time.Time, error) {
	if _, err := s.pool.Exec(ctx, `INSERT INTO consents (tg_user_id, version, at) VALUES ($1, $2, $3)
  ON CONFLICT DO NOTHING`, tg, version, s.Now()); err != nil {
		return time.Time{}, err
	}
	var at time.Time
	err := s.pool.QueryRow(ctx, "SELECT at FROM consents WHERE tg_user_id = $1 AND version = $2",
		tg, version).Scan(&at)
	return at, err
}

// ---- cases ----

const caseCols = `id, case_no, product, applicant, lang, status, tg_user_id, manila_date, created_at,
  submitted_at, decided_at`

func scanCase(row pgx.Row) (Case, error) {
	var c Case
	err := row.Scan(&c.ID, &c.CaseNo, &c.Product, &c.Applicant, &c.Lang, &c.Status, &c.TgUserID,
		&c.ManilaDate, &c.CreatedAt, &c.SubmittedAt, &c.DecidedAt)
	return c, err
}

// CreateCase opens a case for tg. The daily cap and the one-open-case rule are race-free: the cap check
// and the insert run under one advisory lock, and the partial unique index backs the open-case rule.
func (s *Store) CreateCase(ctx context.Context, tg int64, product, applicant, lang string, dailyCap int) (Case, error) {
	now := s.Now()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Case{}, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", lockCreateCase); err != nil {
		return Case{}, err
	}
	today := rules.ManilaToday(now)
	var n int
	if err := tx.QueryRow(ctx, "SELECT count(*) FROM cases WHERE manila_date = $1", today).Scan(&n); err != nil {
		return Case{}, err
	}
	if n >= dailyCap {
		return Case{}, ErrDailyCap
	}
	var seq int64
	if err := tx.QueryRow(ctx, "SELECT nextval('case_no_seq')").Scan(&seq); err != nil {
		return Case{}, err
	}
	caseNo := fmt.Sprintf("LF-%s-%04d", now.In(manila).Format("0601"), seq)
	c, err := scanCase(tx.QueryRow(ctx, `INSERT INTO cases (case_no, product, applicant, tg_user_id, lang, status,
  manila_date, created_at) VALUES ($1, $2, $3, $4, $5, 'collecting', $6, $7) RETURNING `+caseCols,
		caseNo, product, applicant, tg, lang, today, now))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "cases_one_open_per_user" {
			return Case{}, ErrOpenCaseExists
		}
		return Case{}, err
	}
	if err := s.addEvent(ctx, tx, c.ID, "case_opened", actorFor(tg), map[string]any{"product": product}); err != nil {
		return Case{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Case{}, err
	}
	return c, nil
}

func (s *Store) OpenCaseFor(ctx context.Context, tg int64) (Case, error) {
	c, err := scanCase(s.pool.QueryRow(ctx, "SELECT "+caseCols+` FROM cases
  WHERE tg_user_id = $1 AND status IN ('collecting','in_review','more_info')`, tg))
	return c, notFound(err)
}

func (s *Store) LatestCaseFor(ctx context.Context, tg int64) (Case, error) {
	c, err := scanCase(s.pool.QueryRow(ctx, "SELECT "+caseCols+` FROM cases
  WHERE tg_user_id = $1 ORDER BY id DESC LIMIT 1`, tg))
	return c, notFound(err)
}

func (s *Store) GetCase(ctx context.Context, caseNo string) (Case, error) {
	c, err := scanCase(s.pool.QueryRow(ctx, "SELECT "+caseCols+" FROM cases WHERE case_no = $1", caseNo))
	return c, notFound(err)
}

// ListCases returns cases in id order. An empty statuses slice means every status; limit <= 0 means no limit.
func (s *Store) ListCases(ctx context.Context, statuses []string, limit int) ([]Case, error) {
	var lim any
	if limit > 0 {
		lim = limit
	}
	var st any
	if len(statuses) > 0 {
		st = statuses
	}
	rows, err := s.pool.Query(ctx, "SELECT "+caseCols+` FROM cases
  WHERE ($1::text[] IS NULL OR status = ANY($1)) ORDER BY id LIMIT $2`, st, lim)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Case, error) { return scanCase(r) })
}

// lockCase takes the case row lock and returns its status and borrower.
func lockCase(ctx context.Context, tx pgx.Tx, caseID int64) (status string, tg int64, err error) {
	err = tx.QueryRow(ctx, "SELECT status, tg_user_id FROM cases WHERE id = $1 FOR UPDATE", caseID).Scan(&status, &tg)
	return status, tg, notFound(err)
}

// ---- documents ----

// AddDocument stores a read document and its original bytes as doc-NN.ext.
func (s *Store) AddDocument(ctx context.Context, caseID int64, d NewDocument) (Document, error) {
	ext, ok := extByMediaType[d.MediaType]
	if !ok {
		return Document{}, fmt.Errorf("store: unsupported media type %q", d.MediaType)
	}
	raw, err := json.Marshal(d.Raw)
	if err != nil {
		return Document{}, err
	}
	if d.Raw == nil {
		raw = []byte("{}")
	}
	fields, err := json.Marshal(d.Fields)
	if err != nil {
		return Document{}, err
	}
	now := s.Now()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Document{}, err
	}
	defer tx.Rollback(ctx)
	status, tg, err := lockCase(ctx, tx, caseID)
	if err != nil {
		return Document{}, err
	}
	if !acceptsDocuments(status) {
		return Document{}, ErrWrongStatus
	}
	var n int
	if err := tx.QueryRow(ctx, "SELECT count(*) FROM documents WHERE case_id = $1", caseID).Scan(&n); err != nil {
		return Document{}, err
	}
	if n >= MaxDocsPerCase {
		return Document{}, ErrDocCap
	}
	doc := Document{
		FileLabel: fmt.Sprintf("doc-%02d.%s", n+1, ext), Raw: d.Raw, Fields: d.Fields, Source: d.Source,
		ReaderModel: d.ReaderModel, PromptSHA256: d.PromptSHA256, FileSHA256: sha256Hex(d.Bytes),
		MediaType: d.MediaType, SizeBytes: len(d.Bytes),
	}
	if err := tx.QueryRow(ctx, `INSERT INTO documents (case_id, file_label, raw, fields, source, reader_model,
  prompt_sha256, file_sha256, media_type, size_bytes, created_at)
  VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) RETURNING id, created_at`,
		caseID, doc.FileLabel, string(raw), string(fields), doc.Source, doc.ReaderModel, doc.PromptSHA256,
		doc.FileSHA256, doc.MediaType, doc.SizeBytes, now).Scan(&doc.ID, &doc.CreatedAt); err != nil {
		return Document{}, err
	}
	if _, err := tx.Exec(ctx, "INSERT INTO document_files (document_id, bytes) VALUES ($1, $2)",
		doc.ID, d.Bytes); err != nil {
		return Document{}, err
	}
	if err := s.addEvent(ctx, tx, caseID, "document_added", actorFor(tg), map[string]any{
		"file_label": doc.FileLabel, "doc_type": d.Fields.DocType, "legible": d.Fields.Legible,
	}); err != nil {
		return Document{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Document{}, err
	}
	return doc, nil
}

// Documents lists a case's documents in id order, without their bytes.
func (s *Store) Documents(ctx context.Context, caseID int64) ([]Document, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, file_label, raw, fields, source, reader_model, prompt_sha256,
  file_sha256, media_type, size_bytes, created_at FROM documents WHERE case_id = $1 ORDER BY id`, caseID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Document, error) {
		var d Document
		var raw, fields []byte
		if err := r.Scan(&d.ID, &d.FileLabel, &raw, &fields, &d.Source, &d.ReaderModel, &d.PromptSHA256,
			&d.FileSHA256, &d.MediaType, &d.SizeBytes, &d.CreatedAt); err != nil {
			return d, err
		}
		if err := json.Unmarshal(raw, &d.Raw); err != nil {
			return d, err
		}
		return d, json.Unmarshal(fields, &d.Fields)
	})
}

// DocumentFile returns the original bytes of one document of a case.
func (s *Store) DocumentFile(ctx context.Context, caseID int64, label string) (string, []byte, error) {
	var mediaType string
	var b []byte
	err := s.pool.QueryRow(ctx, `SELECT d.media_type, f.bytes FROM documents d
  JOIN document_files f ON f.document_id = d.id WHERE d.case_id = $1 AND d.file_label = $2`,
		caseID, label).Scan(&mediaType, &b)
	return mediaType, b, notFound(err)
}

// ---- lifecycle ----

// Submit stores the next packet version and moves the case to in_review (D13, D14).
func (s *Store) Submit(ctx context.Context, caseID int64, markdown string) (int, error) {
	now := s.Now()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	status, tg, err := lockCase(ctx, tx, caseID)
	if err != nil {
		return 0, err
	}
	if !acceptsDocuments(status) {
		return 0, ErrWrongStatus
	}
	if status == "more_info" {
		var fresh bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM documents WHERE case_id = $1
  AND created_at > (SELECT max(at) FROM decisions WHERE case_id = $1))`, caseID).Scan(&fresh); err != nil {
			return 0, err
		}
		if !fresh {
			return 0, ErrNoNewDocument
		}
	}
	var version int
	if err := tx.QueryRow(ctx, "SELECT COALESCE(max(version), 0) + 1 FROM packets WHERE case_id = $1",
		caseID).Scan(&version); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO packets (case_id, version, markdown, sha256, created_at)
  VALUES ($1, $2, $3, $4, $5)`, caseID, version, markdown, sha256Hex([]byte(markdown)), now); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, "UPDATE cases SET status = 'in_review', submitted_at = $2 WHERE id = $1",
		caseID, now); err != nil {
		return 0, err
	}
	if err := s.addEvent(ctx, tx, caseID, "submitted", actorFor(tg),
		map[string]any{"packet_version": version}); err != nil {
		return 0, err
	}
	return version, tx.Commit(ctx)
}

// Withdraw closes an open case.
func (s *Store) Withdraw(ctx context.Context, caseID int64, actor string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	status, _, err := lockCase(ctx, tx, caseID)
	if err != nil {
		return err
	}
	if !isOpen(status) {
		return ErrWrongStatus
	}
	if _, err := tx.Exec(ctx, "UPDATE cases SET status = 'withdrawn' WHERE id = $1", caseID); err != nil {
		return err
	}
	if err := s.addEvent(ctx, tx, caseID, "withdrawn", actor, nil); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

var statusByDecision = map[string]string{"approve": "approved", "decline": "declined", "more_info": "more_info"}

// Decide records a teller's decision on the packet version they saw. The decision, the status change,
// the timeline entry and the audit row commit together or not at all.
func (s *Store) Decide(ctx context.Context, d NewDecision) (Case, error) {
	newStatus, ok := statusByDecision[d.Decision]
	if !ok {
		return Case{}, fmt.Errorf("store: unknown decision %q", d.Decision)
	}
	items := d.RequestedItems
	if items == nil {
		items = []string{}
	}
	itemsJSON, err := json.Marshal(items)
	if err != nil {
		return Case{}, err
	}
	now := s.Now()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Case{}, err
	}
	defer tx.Rollback(ctx)
	c, err := scanCase(tx.QueryRow(ctx, "SELECT "+caseCols+" FROM cases WHERE case_no = $1 FOR UPDATE", d.CaseNo))
	if err != nil {
		return Case{}, notFound(err)
	}
	if c.Status != "in_review" {
		return Case{}, ErrWrongStatus
	}
	var version int
	var packetSHA string
	err = tx.QueryRow(ctx, "SELECT version, sha256 FROM packets WHERE case_id = $1 ORDER BY version DESC LIMIT 1",
		c.ID).Scan(&version, &packetSHA)
	if errors.Is(err, pgx.ErrNoRows) {
		return Case{}, ErrStaleVersion
	}
	if err != nil {
		return Case{}, err
	}
	if version != d.PacketVersion {
		return Case{}, ErrStaleVersion
	}
	if _, err := tx.Exec(ctx, `INSERT INTO decisions (case_id, decision, teller_tg_id, teller_name, reason,
  requested_items, packet_version, packet_sha256, init_data_hash, at)
  VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		c.ID, d.Decision, d.TellerTgID, d.TellerName, d.Reason, string(itemsJSON), version, packetSHA,
		d.InitDataHash, now); err != nil {
		return Case{}, err
	}
	c, err = scanCase(tx.QueryRow(ctx, "UPDATE cases SET status = $2, decided_at = $3 WHERE id = $1 RETURNING "+caseCols,
		c.ID, newStatus, now))
	if err != nil {
		return Case{}, err
	}
	actor := actorFor(d.TellerTgID)
	if err := s.addEvent(ctx, tx, c.ID, "decided", actor,
		map[string]any{"decision": d.Decision, "packet_version": version, "by": actor}); err != nil {
		return Case{}, err
	}
	if err := s.addAudit(ctx, tx, Audit{Endpoint: "miniapp", Tool: "decide", Actor: actor, CaseNo: d.CaseNo,
		Args: d.AuditArgs, OK: true}); err != nil {
		return Case{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Case{}, err
	}
	return c, nil
}

// LatestPacket returns the newest packet, or nil if the case has none.
func (s *Store) LatestPacket(ctx context.Context, caseID int64) (*Packet, error) {
	var p Packet
	err := s.pool.QueryRow(ctx, `SELECT version, markdown, sha256, created_at FROM packets
  WHERE case_id = $1 ORDER BY version DESC LIMIT 1`, caseID).Scan(&p.Version, &p.Markdown, &p.SHA256, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// Decisions returns a case's decisions, oldest first.
func (s *Store) Decisions(ctx context.Context, caseID int64) ([]Decision, error) {
	rows, err := s.pool.Query(ctx, `SELECT decision, teller_name, reason, teller_tg_id, requested_items,
  packet_version, packet_sha256, at FROM decisions WHERE case_id = $1 ORDER BY id`, caseID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Decision, error) {
		var d Decision
		var items []byte
		if err := r.Scan(&d.Decision, &d.TellerName, &d.Reason, &d.TellerTgID, &items, &d.PacketVersion,
			&d.PacketSHA256, &d.At); err != nil {
			return d, err
		}
		return d, json.Unmarshal(items, &d.RequestedItems)
	})
}

// ---- timeline, audit, notifications ----

func (s *Store) AddEvent(ctx context.Context, caseID int64, step, actor string, detail any) error {
	return s.addEvent(ctx, s.pool, caseID, step, actor, detail)
}

func (s *Store) addEvent(ctx context.Context, q execer, caseID int64, step, actor string, detail any) error {
	b := []byte("{}")
	if detail != nil {
		var err error
		if b, err = json.Marshal(detail); err != nil {
			return err
		}
	}
	_, err := q.Exec(ctx, "INSERT INTO timeline (case_id, at, step, actor, detail) VALUES ($1, $2, $3, $4, $5)",
		caseID, s.Now(), step, actor, string(b))
	return err
}

// Timeline returns a case's events in insertion order.
func (s *Store) Timeline(ctx context.Context, caseID int64) ([]Event, error) {
	rows, err := s.pool.Query(ctx, "SELECT at, step, actor, detail FROM timeline WHERE case_id = $1 ORDER BY id", caseID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Event, error) {
		var e Event
		var detail []byte
		err := r.Scan(&e.At, &e.Step, &e.Actor, &detail)
		e.Detail = detail
		return e, err
	})
}

// AddAudit appends an audit row stamped s.Now(); a.At is ignored.
func (s *Store) AddAudit(ctx context.Context, a Audit) error { return s.addAudit(ctx, s.pool, a) }

func (s *Store) addAudit(ctx context.Context, q execer, a Audit) error {
	var caseNo any
	if a.CaseNo != "" {
		caseNo = a.CaseNo
	}
	_, err := q.Exec(ctx, `INSERT INTO audit (at, endpoint, tool, actor, case_no, args, ok, error, result)
  VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		s.Now(), a.Endpoint, a.Tool, a.Actor, caseNo, jsonArg(a.Args, "{}"), a.OK, a.Error, jsonArg(a.Result, ""))
	return err
}

// AuditForCase returns a case's audit rows in insertion order.
func (s *Store) AuditForCase(ctx context.Context, caseNo string) ([]Audit, error) {
	rows, err := s.pool.Query(ctx, `SELECT at, endpoint, tool, actor, case_no, args, result, ok, error
  FROM audit WHERE case_no = $1 ORDER BY id`, caseNo)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Audit, error) {
		var a Audit
		var args, result []byte
		err := r.Scan(&a.At, &a.Endpoint, &a.Tool, &a.Actor, &a.CaseNo, &args, &result, &a.OK, &a.Error)
		a.Args, a.Result = args, result
		return a, err
	})
}

func (s *Store) AddNotification(ctx context.Context, n Notification) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO notifications (case_id, bot, chat_id, kind, body, status, error, created_at)
  VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, n.CaseID, n.Bot, n.ChatID, n.Kind, n.Body, n.Status, n.Error, s.Now())
	return err
}
