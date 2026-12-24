---
type: prompt
plan: "[[2026-12-22-ruri-telegram-agents]]"
id: "11"
unit:
status: todo
model: sonnet
effort: high
depends_on: ["10"]
parallel_group: K
files:
  create:
    - ruribot-hermes/mcp-server/internal/caseview/caseview.go
    - ruribot-hermes/mcp-server/internal/caseview/caseview_test.go
    - ruribot-hermes/mcp-server/internal/mcpserver/teller_tools.go
    - ruribot-hermes/mcp-server/internal/mcpserver/teller_tools_test.go
  modify:
    - ruribot-hermes/mcp-server/internal/mcpserver/server.go
  delete: []
---
# 11 · Teller Ruri's tools

## Task
Implement the two **read-only** Teller Ruri tools from plan S4 (`list_cases`, `get_case`) on `/mcp/teller`. Put the case-detail assembly in a small shared package, `internal/caseview`, so the Mini App (prompt 12) returns the same body without importing `mcpserver`. Teller Ruri gets no write tool: decisions happen only in the Mini App (D2, D15).

## Context
- Repo root: the output of `git rev-parse --show-toplevel`. Module `ruribot` at `ruribot-hermes/mcp-server`.
- Existing:
  - `internal/mcpserver/audit.go` (P09: `addTool`, `refuse`, `noteCase`, the teller endpoint with `tellersOnly: true`).
  - `customer_tools.go` (P10: patterns for registration and tests).
  - `internal/store` (S9), `internal/rules` (S10), `internal/policy`, `internal/callerid.Sign`.
- Plan: `docs/plans/2026-12-22-ruri-telegram-agents/2026-12-22-ruri-telegram-agents.md`. **S4 is the contract.** Also read **D9** (tellers see everything), **D15** (`review_link`) and **S6** (the Mini App reuses the detail body).
- **Untrusted text.** Field values in documents come from borrower photos, and `applicant` is what the borrower typed. Return them as JSON data and never build instructions or descriptions from them. The tool's `note` field (S4) reminds the agent of this.

### `internal/caseview/caseview.go`
```go
type Detail struct { /* JSON exactly as S4 get_case, minus review_link and note */ }
func Load(ctx context.Context, st *store.Store, caseNo string, today time.Time) (Detail, error) // store.ErrNotFound passes through
func Summary(ctx context.Context, st *store.Store, c store.Case, today time.Time) (Row, error)  // one list_cases row
```
- `Load` does:
  1. `GetCase` → documents → `namedDocs`;
  2. `store.Core` + `rules.LookupCustomer(applicant, …)`;
  3. `rules.Assess(p, applicant, docs, lk, today)`;
  4. `LatestPacket`, `Decisions`, `Timeline`.
- `documents[]` = `{file_label, doc_type, legible, legibility_note, fields, reader_model, created_at}`.
- `Row` = `{case_no, applicant, product, status, days_open, submitted_at, counts, gaps (ids of items not present), flags (ids), packet_version (0 if none)}`. `days_open` = the Manila-date difference from `manila_date`.

### `internal/mcpserver/teller_tools.go`
Register in `registerTeller`. **Both tools have `ReadOnlyHint: true`.**
- **`list_cases`:**
  - `status` enum per S4, default `open` (= `collecting`, `in_review`, `more_info`).
  - `store.ListCases(statuses, 200)` → `caseview.Summary` per case → sort per S4: `in_review` by `submitted_at` ascending, then `more_info`, then `collecting`, then the others by `case_no`.
  - Cap at 50 rows. `as_of` comes from `store.Core`.
- **`get_case`:**
  - `case_no` must match `^LF-\d{4}-\d{4,}$`, else refuse "case number looks wrong (LF-YYMM-NNNN)". Unknown → "no such case".
  - `noteCase`.
  - Return `caseview.Load` plus `review_link` = `https://t.me/` + `TellerBotUsername` + `/` + `MiniAppShortName` + `?startapp=` + case_no, plus the S4 `note` text verbatim.

### Tests
**`caseview_test.go`** (storetest, clock 2026-11-29 10:00 Manila):
- Build a case through the store: `CreateCase`, `AddDocument` for each `golden/B18.json` `raw` (fields = `rules.Clean(raw)`, with tiny distinct byte payloads with a PNG header), then `Submit` with a `BuildLoanFile` markdown.
- `Load`: `assessment.flags` equal `golden/B18.json` flags (ids and records); `lookup` equals the fixture's lookup; `packet.version == 1`.
- `Summary`: the row has `packet_version == 1`.

**`teller_tools_test.go`** (over `httptest` with the teller token; stamps via `callerid.Sign` with agent `teller`):
1. The tool list is exactly `list_cases` and `get_case`, both with `ReadOnlyHint == true`.
2. A tg not in `TellerIDs` → "not a teller", audited.
3. Ordering: 3 cases (one `collecting`; two `in_review`, submitted 1 min apart) → `in_review` oldest, `in_review` newer, `collecting`.
4. `get_case`:
   - full detail with flags, lookup, documents, packet and timeline;
   - `review_link == "https://t.me/RuriTellerTestBot/review?startapp=<case_no>"` (config `TellerBotUsername: "RuriTellerTestBot"`, `MiniAppShortName: "review"`);
   - `note` present.
5. A bad case number format and an unknown case → refusals, each audited with `ok=false`.
6. No teller tool changes state: the counts of cases, documents, packets and decisions are unchanged after calling both tools.

## Do not
- Touch files outside the `files` list. Don't import `internal/miniapp` from anywhere in `mcpserver` or `caseview`.
- Add any write tool, or any tool or field that approves, declines, decides, scores or recommends.
- Create or switch branches, commit, or push.

## Done when
```bash
(cd ruribot-hermes/mcp-server && test -z "$(gofmt -l .)")
(cd ruribot-hermes/mcp-server && go vet ./...)
(cd ruribot-hermes/mcp-server && TEST_DATABASE_URL='postgres://postgres:test@localhost:55432/postgres?sslmode=disable' go test -race ./...)
! grep -rnE 'Name: *"[a-z_]*(approv|declin|decid|decision)[a-z_]*"' ruribot-hermes/mcp-server/internal/mcpserver
```
- `go test ./internal/mcpserver/ -run Teller -v` and `go test ./internal/caseview/ -v` pass, not skipped.
