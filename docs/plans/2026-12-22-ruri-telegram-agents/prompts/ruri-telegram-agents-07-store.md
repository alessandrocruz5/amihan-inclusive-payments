---
type: prompt
plan: "[[2026-12-22-ruri-telegram-agents]]"
id: "07"
unit:
status: done
model: opus
effort: high
depends_on: ["06"]
parallel_group: G
files:
  create:
    - ruribot-hermes/mcp-server/internal/store/migrations/001_init.sql
    - ruribot-hermes/mcp-server/internal/store/store.go
    - ruribot-hermes/mcp-server/internal/store/storetest/storetest.go
    - ruribot-hermes/mcp-server/internal/store/store_test.go
    - ruribot-hermes/mcp-server/internal/store/purge.go
    - ruribot-hermes/mcp-server/internal/store/purge_test.go
    - ruribot-hermes/mcp-server/internal/core/seed.go
  modify:
    - ruribot-hermes/mcp-server/cmd/ruribot/main.go
    - ruribot-hermes/mcp-server/go.mod
    - ruribot-hermes/mcp-server/go.sum
  delete: []
---
# 07 · Case engine (Postgres) and core import

## Task
Build the case engine:
- an embedded migration;
- a `store` package that implements exactly the plan's Store API, with **race-free** caps and lifecycle guards;
- a per-test schema helper;
- the embedded synthetic core seed;
- the 30-day retention purge (D24).

Then wire it into `main`: connect, migrate, import the core and purge at startup and daily at 01:00 Manila. No MCP tool changes; prompts 09–12 use the store.

## Context
- Repo root: the output of `git rev-parse --show-toplevel`. Module `ruribot` at `ruribot-hermes/mcp-server`.
- Existing:
  - `cmd/ruribot/main.go`: the MCP listener (prompt 01).
  - `internal/rules`: `Doc`, `Customer`, `Loan`, `ParseCustomersCSV`, `ParseLoansCSV`, `ManilaToday`.
  - `internal/core/seed/customers.csv` and `loans.csv` (prompt 04).
- Plan: `docs/plans/2026-12-22-ruri-telegram-agents/2026-12-22-ruri-telegram-agents.md`. **S8 (schema) and S9 (Store API) are the contract: implement them exactly.** Also read **D3** (caps), **D13** (lifecycle), **D14** (packet version), **D22** (append-only audit) and **D24** (retention).
- New dependency (D20): `github.com/jackc/pgx/v5` (pgxpool). Nothing else.
- Test DB: `TEST_DATABASE_URL='postgres://postgres:test@localhost:55432/postgres?sslmode=disable'`, started with `docker run -d --rm --name ruribot-pg-test -e POSTGRES_PASSWORD=test -p 55432:5432 postgres:17-alpine` (ignore "already in use").

### Files
- **`migrations/001_init.sql`:** S8 verbatim, minus the `schema_migrations` table (the runner owns it).
- **`store.go`:**
  - **Open and migrate.** `//go:embed migrations/*.sql`. `Open(ctx, url)` builds the pgxpool and pings with up to 10 retries 2 s apart. Then it migrates in one transaction: `SELECT pg_advisory_xact_lock(727401)`, `CREATE TABLE IF NOT EXISTS schema_migrations(...)`, then each `NNN_*.sql` not yet applied, in order, inserting its version.
  - **Clock.** It defaults to `time.Now`; `SetClock` overrides it. Manila dates come from `s.Now().In(Asia/Manila)`. Every `created_at`, `at`, `submitted_at` and `decided_at` the store writes is set from `s.Now()` explicitly, never left to the column default (S8), so tests can move time.
  - **`CreateCase`**, in one transaction:
    1. `pg_advisory_xact_lock(727402)`.
    2. Count cases where `manila_date = today`; if the count is `>= dailyCap`, return `ErrDailyCap`.
    3. `case_no = fmt.Sprintf("LF-%s-%04d", <Manila YYMM>, nextval('case_no_seq'))`.
    4. Insert with `manila_date`, status `collecting`, and timeline `case_opened {product}` with actor `tg:<id>`.
    5. A unique violation on `cases_one_open_per_user` (SQLSTATE 23505) → `ErrOpenCaseExists`.
  - **`AddDocument`**, in one transaction:
    1. `SELECT … FROM cases WHERE id=$1 FOR UPDATE`.
    2. The status must be `collecting` or `more_info`; otherwise `ErrWrongStatus`.
    3. If the case already has `MaxDocsPerCase` (20) documents → `ErrDocCap`.
    4. Label = `fmt.Sprintf("doc-%02d.%s", n+1, ext)`, with ext from the media type: `image/jpeg`→`jpg`, `image/png`→`png`, `image/webp`→`webp`, `image/gif`→`gif`, `application/pdf`→`pdf`.
    5. Compute `file_sha256` and `size_bytes`, insert `documents` + `document_files`, and add timeline `document_added {file_label, doc_type, legible}`.
  - **`Documents`** never selects the bytes. **`DocumentFile`** returns them.
  - **`Submit`**, in one transaction, with the case `FOR UPDATE`:
    1. The status must be `collecting` or `more_info` → else `ErrWrongStatus`.
    2. If it's `more_info`, at least one document must have `created_at` after the latest decision's `at` → else `ErrNoNewDocument`.
    3. Insert the packet with `version = max+1` and `sha256` of the markdown, set status `in_review` and `submitted_at = now`, and add timeline `submitted {packet_version}`.
    4. Return the version.
  - **`Withdraw`**: the case `FOR UPDATE`; the status must be open → `withdrawn`; timeline `withdrawn` with `actor`.
  - **`Decide`**, in one transaction:
    1. `GetCase` by `CaseNo` with `FOR UPDATE` (`ErrNotFound`).
    2. The status must be `in_review` → else `ErrWrongStatus`.
    3. The latest packet version must equal `d.PacketVersion` → else `ErrStaleVersion`.
    4. Insert into `decisions` (with that packet's sha256).
    5. Update status (`approve`→`approved`, `decline`→`declined`, `more_info`→`more_info`) and `decided_at`.
    6. Timeline `decided {decision, packet_version, by:"tg:<id>"}`.
    7. **Insert the audit row `{endpoint:"miniapp", tool:"decide", actor:"tg:<id>", case_no, args:d.AuditArgs, ok:true}` in the same transaction**, so a decision can never exist without its audit row.
    8. Return the updated case.
  - **`ImportCore`** deletes and re-inserts both core tables plus one `core_import` row (`as_of = s.Now()`) in one transaction. `Core` returns the rows plus the latest `as_of`.
  - **Consent.** `AddConsent` is `INSERT … ON CONFLICT DO NOTHING`, then it selects `at`.
  - **`ListCases`**: the statuses filter (an empty slice means all) and the limit, ordered by id. The tools sort.
  - **`GetCase`, `OpenCaseFor`, `LatestCaseFor`** return `ErrNotFound` when no row exists (wrapped is fine).
  - **Append-only.** `store.go` never runs UPDATE or DELETE on `audit`, `timeline` or `decisions` (D22). The only DELETEs live in `purge.go`.
- **`purge.go`** (D24): `const RetentionDays = 30`, `type PurgeCounts struct{ Cases, Audit, Consents int64 }`, `func (s *Store) Purge(ctx) (PurgeCounts, error)`. One transaction:
  1. `pg_advisory_xact_lock(727403)`; `cutoff = s.Now().Add(-RetentionDays * 24 * time.Hour)`.
  2. Stale cases: `id` where `COALESCE((SELECT max(at) FROM timeline WHERE case_id = cases.id), created_at) < cutoff`, any status.
  3. Delete their rows child-first: `document_files` (through `documents`), `documents`, `packets`, `decisions`, `timeline`, `notifications`, then `cases`.
  4. `DELETE FROM audit WHERE at < cutoff`.
  5. `DELETE FROM consents c WHERE at < cutoff AND NOT EXISTS (SELECT 1 FROM cases WHERE tg_user_id = c.tg_user_id)`.
  6. Return the counts. No UPDATE anywhere in the file; never touch `core_*` or `schema_migrations`.
- **`purge_test.go`** (clock T = 2026-12-22 10:00 Manila):
  - At T: case A (tg 1) with a document, a submitted packet, a `more_info` decision, a notification, consent and audit rows. At T+20 d: case B (tg 2) with a document and consent.
  - Purge at T+29 d → all zero; A is intact.
  - Purge at T+31 d → `Cases == 1`: A and every one of its child rows are gone (count each table by `case_id`), A's consent and the audit rows from T are gone; B, its document bytes, its consent and the T+20 d audit rows remain. `core_customers` count is unchanged.
  - A second Purge at T+31 d → all zero.
  - Purge on an empty schema → all zero, no error.
- **`storetest/storetest.go`:** `func Open(t testing.TB) *store.Store`.
  - `t.Skip` if `TEST_DATABASE_URL` is empty.
  - Create schema `t_<16 hex>` on a plain connection, then `store.Open(url + "&search_path=t_…")` (handle a URL with no `?`).
  - Seed the core with `core.Seed()`.
  - `t.Cleanup` closes the store and runs `DROP SCHEMA … CASCADE`.
- **`internal/core/seed.go`:** `//go:embed seed/*.csv` and `func Seed() ([]rules.Customer, []rules.Loan, error)`.
- **`store_test.go`** (clock at 2026-12-22 10:00 Manila unless a test says otherwise):
  - The case number matches `^LF-2612-\d{4}$`, `manila_date` = 2026-12-22, and `case_opened` is in the timeline.
  - One open case per user: a second `CreateCase` for the same tg → `ErrOpenCaseExists`. After `Withdraw`, a new case is allowed. **10 concurrent `CreateCase` for one tg → exactly 1 success.**
  - Daily cap: with `dailyCap=2`, the third case of the day (three different tgs) → `ErrDailyCap`. With the clock +24 h, it's allowed again. **10 concurrent creates by 10 tgs with `dailyCap=3` → exactly 3 successes.**
  - Documents:
    - labels `doc-01.png`, `doc-02.jpg`;
    - a `rules.Doc` with nulls round-trips intact;
    - `DocumentFile` returns the exact bytes;
    - the 21st document → `ErrDocCap`;
    - `AddDocument` on an `in_review` case → `ErrWrongStatus`.
  - Submit → version 1, status `in_review`. A second Submit → `ErrWrongStatus`.
  - Decide:
    - approve with version 1 → `approved`, a decision row, **and an audit row with tool `decide`**;
    - Decide again → `ErrWrongStatus`;
    - on another case: `more_info` → Submit with no new document → `ErrNoNewDocument`; then AddDocument (clock +1 min) → Submit → version 2; Decide with version 1 → `ErrStaleVersion`; with version 2 → OK.
    - **Two concurrent Decide calls on one `in_review` case → exactly one succeeds.**
  - Consent: `AddConsent` twice returns the same `at`; `HasConsent` is true.
  - `ImportCore` twice leaves the counts equal to the seed and advances `as_of`.
  - Audit and timeline rows come back in insertion order.
- **`cmd/ruribot/main.go` (modify):**
  - Require `DATABASE_URL` (a clear fatal error if missing), then `store.Open`, then `core.Seed()` + `ImportCore`, with the log line `core import: N customers, M loans, as_of …`.
  - Then `store.Purge`, logging `purge: N cases, M audit rows, K consents` (counts only, never names or case data). A purge error is logged as `purge failed: <err>` and doesn't stop the server.
  - A goroutine sleeps until the next 01:00 Asia/Manila, re-imports, purges the same way, and repeats. It stops on context cancel.
  - Keep the MCP listener unchanged. Don't pass the store to `mcpserver` yet (prompt 09 does).

## Do not
- Touch files outside the `files` list. Don't change S8/S9 shapes; if one can't work, stop and report.
- Add dependencies other than pgx/v5, an ORM or a migration library.
- Edit `loan-file-agent/` or the seed CSVs.
- Create or switch branches, commit, or push.

## Done when
```bash
docker run -d --rm --name ruribot-pg-test -e POSTGRES_PASSWORD=test -p 55432:5432 postgres:17-alpine 2>/dev/null || true
(cd ruribot-hermes/mcp-server && test -z "$(gofmt -l .)")
(cd ruribot-hermes/mcp-server && go vet ./...)
(cd ruribot-hermes/mcp-server && TEST_DATABASE_URL='postgres://postgres:test@localhost:55432/postgres?sslmode=disable' go test -race ./...)
(cd ruribot-hermes/mcp-server && TEST_DATABASE_URL='postgres://postgres:test@localhost:55432/postgres?sslmode=disable' go test ./internal/store/ -v -run . | grep -c -- '--- SKIP')   # 0
! grep -niE '(update|delete +from) +(audit|timeline|decisions)\b' ruribot-hermes/mcp-server/internal/store/store.go
! grep -niE '\bupdate\b' ruribot-hermes/mcp-server/internal/store/purge.go
(cd ruribot-hermes/mcp-server && TEST_DATABASE_URL='postgres://postgres:test@localhost:55432/postgres?sslmode=disable' go test ./internal/store/ -run Purge -v | grep -c -- '--- PASS')   # ≥ 1
```
- `MCP_CUSTOMER_TOKEN=$(openssl rand -hex 32) MCP_TELLER_TOKEN=$(openssl rand -hex 32) DATABASE_URL='postgres://postgres:test@localhost:55432/postgres?sslmode=disable' go run ./cmd/ruribot` logs `core import: … customers, … loans` and then `purge: 0 cases, …`. Without `DATABASE_URL` it exits non-zero with a clear message.
