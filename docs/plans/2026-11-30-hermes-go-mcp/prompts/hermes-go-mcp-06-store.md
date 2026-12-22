---
type: prompt
plan: "[[2026-11-30-hermes-go-mcp]]"
id: 06
unit:
status: todo
model: sonnet
effort: high
depends_on: [05]
parallel_group: E
files:
  create:
    - ruribot-hermes/mcp-server/internal/store/migrations/001_init.sql
    - ruribot-hermes/mcp-server/internal/store/store.go
    - ruribot-hermes/mcp-server/internal/store/storetest/storetest.go
    - ruribot-hermes/mcp-server/internal/store/store_test.go
    - ruribot-hermes/mcp-server/internal/core/seed.go
  modify:
    - ruribot-hermes/mcp-server/cmd/ruribot/main.go
    - ruribot-hermes/mcp-server/go.mod
    - ruribot-hermes/mcp-server/go.sum
  delete: []
---
# 06 · Postgres case engine and core import

## Task
Build the case engine: an embedded migration, a `store` package with exactly the plan's Store API, a per-test schema helper, and the embedded synthetic core seed. Then wire it into `main`: connect, migrate, import the core at startup and daily at 01:00 Manila. No MCP tool changes; prompt 07 uses the store.

## Context
- Repo root `/home/apa/Code/amihan-inclusive-payments`. Module `ruribot` at `ruribot-hermes/mcp-server`.
- Existing:
  - `cmd/ruribot/main.go`: MCP listener (prompt 01).
  - `internal/rules`: `rules.Doc`, `rules.Customer`, `rules.Loan`, `rules.ParseCustomersCSV`, `rules.ParseLoansCSV`, `rules.ManilaToday`.
  - `internal/core/seed/customers.csv` (with a `mobile` column) and `loans.csv` (prompt 03).
- Plan: `docs/plans/2026-11-30-hermes-go-mcp/2026-11-30-hermes-go-mcp.md`. **S4 (schema) and S5 (Store API) are the contract: implement them exactly.** Also read **D4**, **D11**, **D19** (audit append-only) and **S2** (env).
- New dependency (D21): `github.com/jackc/pgx/v5` (pgxpool). Nothing else.
- Test DB: `TEST_DATABASE_URL='postgres://postgres:test@localhost:55432/postgres?sslmode=disable'`, started with `docker run -d --rm --name ruribot-pg-test -e POSTGRES_PASSWORD=test -p 55432:5432 postgres:17-alpine` (ignore "already in use").

### Files
- **`migrations/001_init.sql`:** S4 verbatim, minus the `schema_migrations` table (the runner owns it).
- **`store.go`:**
  - `//go:embed migrations/*.sql`.
  - `Open(ctx, url)` builds the pgxpool, pings with up to 10 retries 2 s apart (Postgres may still be starting), then migrates: in one transaction, `SELECT pg_advisory_xact_lock(727401)`, `CREATE TABLE IF NOT EXISTS schema_migrations(...)`, then each `NNN_*.sql` not yet applied, in order, inserting its version.
  - Types:
    - `Case{ID int64; CaseNo, Product, Applicant, Mobile, MobileSetBy, Status string; CreatedAt time.Time}`
    - `Document{ID int64; FileLabel string; Fields rules.Doc; Source string; CreatedAt time.Time}`
    - `Packet{Version int; Markdown string; CreatedAt time.Time}`
    - `Event{At time.Time; Step, Actor string; Detail json.RawMessage}`
    - `Audit{At time.Time; Endpoint, Tool, Actor, CaseNo string; Args, Result json.RawMessage; OK bool; Error, Approval string}`
    - `SMS{ID, CaseID int64; Template, Lang, Body, To, Status, ProviderSID, Error string; ManilaDate time.Time; QueuedAt time.Time; SentAt *time.Time}`
  - Rules:
    - The clock defaults to `time.Now`; `SetClock` overrides it.
    - `CreateCase` sets `case_no = fmt.Sprintf("LF-%s-%04d", <Manila YYMM of s.Now()>, nextval('case_no_seq'))`.
    - `AddDocument` dedupes the label the way Python does: `label`, then `label (2)`, `label (3)`, … within the case, in one transaction.
    - `Documents` returns rows ordered by id.
    - `AddPacket` uses version = max+1 for the case.
    - `ImportCore` deletes and re-inserts both core tables plus one `core_import` row with `as_of = s.Now()`, in one transaction, and returns `as_of`. `Core` returns the rows plus the latest `as_of`.
    - `QueueSMS` computes `manila_date` from `s.Now()` in Asia/Manila and runs `INSERT … ON CONFLICT (case_id, manila_date) DO NOTHING RETURNING …`. No row means `(SMS{}, false, nil)`.
    - `AuditForCase` and `Timeline` return rows ordered by id.
    - `GetCase` returns `ErrNotFound` (wrapped is fine) for an unknown case.
    - The store never runs UPDATE or DELETE on `audit` or `timeline` (D19).
- **`storetest/storetest.go`:** `func Open(t testing.TB) *store.Store`.
  - `t.Skip` if `TEST_DATABASE_URL` is empty.
  - Otherwise create schema `t_<16 hex>` on a plain connection, then `store.Open(url + "&search_path=t_…")` (pgx passes unknown params as runtime params; handle a URL with no `?`).
  - `t.Cleanup` closes the store and runs `DROP SCHEMA … CASCADE`.
  - Seeds the core with `core.Seed()`.
- **`internal/core/seed.go`:** `//go:embed seed/*.csv` and `func Seed() ([]rules.Customer, []rules.Loan, error)`, which parses with the `rules` CSV functions.
- **`store_test.go`:**
  - Case numbers match `^LF-2611-\d{4}$` with the clock at 2026-11-29 12:00 Manila.
  - Label dedupe gives `x.png`, `x.png (2)`.
  - `Documents` round-trips a `rules.Doc` with nulls intact.
  - Packet versions go 1, 2.
  - `QueueSMS`: the first call is true; a second call the same Manila day is false; with the clock +24 h it's true again; **10 concurrent calls on a fresh case → exactly one true**.
  - `ImportCore` twice leaves the counts equal to the seed (4 customers, 5 loans) and advances `as_of`.
  - `ListOpenCases` excludes a case set to `parked` (via a direct SQL update in the test).
  - Audit and timeline rows come back in insertion order.
- **`cmd/ruribot/main.go` (modify):**
  - Require `DATABASE_URL` (a clear fatal error if missing), then `store.Open`, then `core.Seed()` and `ImportCore`, with a log line `core import: N customers, M loans, as_of …`.
  - Start a goroutine that sleeps until the next 01:00 Asia/Manila, re-imports, and repeats. It stops on context cancel.
  - Keep the MCP listener as it is. Don't pass the store to `mcpserver` yet (prompt 07 does).

## Do not
- Touch files outside the `files` list. Don't change S4/S5 shapes; if one can't work, stop and report.
- Add dependencies other than pgx/v5, an ORM, or a migration library.
- Edit `loan-file-agent/` or the seed CSVs.
- Create or switch branches, commit, or push.

## Done when
```bash
docker run -d --rm --name ruribot-pg-test -e POSTGRES_PASSWORD=test -p 55432:5432 postgres:17-alpine 2>/dev/null || true
cd ruribot-hermes/mcp-server && test -z "$(gofmt -l .)"
cd ruribot-hermes/mcp-server && go vet ./...
cd ruribot-hermes/mcp-server && TEST_DATABASE_URL='postgres://postgres:test@localhost:55432/postgres?sslmode=disable' go test ./...
cd ruribot-hermes/mcp-server && TEST_DATABASE_URL='postgres://postgres:test@localhost:55432/postgres?sslmode=disable' go test ./internal/store/ -v -run . | grep -c -- '--- SKIP'   # 0
docker compose -f ruribot-hermes/docker-compose.yml config -q
```
- `MCP_TOKEN=$(openssl rand -hex 32) DATABASE_URL='postgres://postgres:test@localhost:55432/postgres?sslmode=disable' go run ./cmd/ruribot` logs `core import: 4 customers, 5 loans`. Without `DATABASE_URL` it exits non-zero with a clear message.
