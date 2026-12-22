---
type: prompt
plan: "[[2026-11-30-hermes-go-mcp]]"
id: 07
unit:
status: todo
model: sonnet
effort: high
depends_on: [06]
parallel_group: F
files:
  create:
    - ruribot-hermes/mcp-server/internal/mcpserver/audit.go
    - ruribot-hermes/mcp-server/internal/mcpserver/case_tools.go
    - ruribot-hermes/mcp-server/internal/mcpserver/case_tools_test.go
    - ruribot-hermes/mcp-server/internal/rules/search.go
  modify:
    - ruribot-hermes/mcp-server/internal/mcpserver/server.go
    - ruribot-hermes/mcp-server/internal/mcpserver/server_test.go
    - ruribot-hermes/mcp-server/cmd/ruribot/main.go
  delete: []
---
# 07 · `ruribot-case` tools and the audit wrapper

## Task
Replace the `get_case` spike stub with the ten real `ruribot-case` tools from plan S3, each wrapped so that **every call writes one audit row and fails if it can't (fail closed)**. Add keyword `search_policy`. Leave the outbound stub alone; prompt 08 replaces it.

## Context
- Repo root `/home/apa/Code/amihan-inclusive-payments`. Module `ruribot` at `ruribot-hermes/mcp-server`.
- Existing:
  - `internal/mcpserver/server.go`: endpoints, bearer auth, `// SPIKE STUBS`.
  - `internal/rules`: Clean, Assess, BuildLoanFile, Compare, LookupCustomer, ManilaToday, OneLine, `Lookup.Mobile()`.
  - `internal/policy`: Get, Names, DocTypes.
  - `internal/store`: the S5 API and `storetest.Open(t)`.
  - `internal/core`: Seed.
- Plan: `docs/plans/2026-11-30-hermes-go-mcp/2026-11-30-hermes-go-mcp.md`. **S3 (`/mcp/case` table) is the contract**: tool names, inputs, outputs and `readOnlyHint`. Also read **D3** (extract saves nothing; attach re-coerces), **D4** (never return a mobile; only `mobile_on_record`), **D14**, **D19**, **D20** and **S4** (timeline step names).
- MCP SDK: `github.com/modelcontextprotocol/go-sdk/mcp`. Confirm the handler signature and how to set an explicit `InputSchema` with `go doc`. Return a refusal as `&mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: reason}}}`.
- Field descriptions for `fields`: copy the per-field text **word for word** from `loan-file-agent/app/app.py:64-79`. Prefix the `extract_document`/`attach_document` descriptions with the sentence quoted in S3. The `doc_type` enum is `policy.DocTypes()`. `farm_size_ha` and `amount_php` accept `number | string | null` (strings like `"PHP 48,500.00"` are coerced by Clean). `alteration_signs` is an array of strings.

### Files
- **`audit.go`:**
  - A generic registration helper, e.g. `addTool[In, Out any](srv *mcp.Server, d *deps, endpoint string, tool *mcp.Tool, h func(ctx context.Context, in In) (Out, error))`.
  - After the handler runs, write `store.Audit{Endpoint: endpoint, Tool: tool.Name, Actor: "hermes-agent", CaseNo: <"case_no" from the args, if any>, Args: <raw arguments JSON>, OK, Error, Result: <output JSON; if over 16 KiB store {"truncated":true,"bytes":n}>, Approval: <"" for case; prompt 08 passes the outbound note>}`.
  - A `refusal` error type (`refuse(format, args...)`) becomes `IsError` with that message.
  - Any other error is logged server-side and becomes `IsError` "internal error; please try again". Never leak SQL or stack details.
  - **If `AddAudit` fails, return a Go error from the handler** (a protocol error), so the call never succeeds unlogged.
- **`case_tools.go`:** the ten tools, behaving exactly as S3 says.
  - Validation: `case_no` regex; the case must exist; the case must be `open` for `extract_document`/`attach_document`/`draft_loan_packet`; `product` must be in `policy.Names()`; `applicant` and `file_label` are trimmed + `rules.OneLine`, with lengths 1–120 / 1–80.
  - Each call that needs bank data reads the current core with `store.Core` and recomputes `rules.LookupCustomer` (the case doesn't snapshot the lookup).
  - Today = `rules.ManilaToday(store.Now())`.
  - `mobile_on_record` = (lookup `found` and `lookup.Mobile() != ""`) OR `case.Mobile != ""`.
  - `extract_document`: Clean; notes cover doc_type replaced by `other`, a number that couldn't be read → null, and alteration signs capped at 5; plus `would_satisfy`. **No store write except the audit row.**
  - `attach_document`: before = Assess; AddDocument (`source "hermes-agent"`); after = Assess; `changed = rules.Compare(before…, after…)`; timeline `document_attached` (`file_label, doc_type, legible, source`).
  - `draft_loan_packet`: `BuildLoanFile(p, applicant, items, flags, docs, unrec, extra, &lookup, case_no, today "2006-01-02")` → AddPacket → timeline `packet_drafted {version, lines}`.
  - `open_case`: CreateCase → timeline `case_opened {product, lookup_status}`.
  - `list_open_cases`: sort and fields as S3. `days_open` = Manila-date difference; `sms_today` = any SMS with today's `manila_date`.
  - `get_customer` / `get_loan_history`: as S3, `as_of` from `store.Core`. Unknown `customer_id` → refusal.
- **`internal/rules/search.go`:** `type PolicyHit struct{ Product, Kind, ID, Clause, Label string; Accepts []string; Citation string }`, JSON lower-case. `func SearchPolicy(query, product string) []PolicyHit`:
  - Lowercase ASCII tokens of length ≥ 3 from the query.
  - Score each policy item (id, label, label_tl, accepts, clause) and each cross-check (id, label, clause) by the number of distinct tokens found as substrings.
  - Return the top 10 by score (desc), then product, then id, with `Citation = "[rule: <clause>]"`.
  - An empty product means all products.
  - The tool's `note` = "Keyword search over the synthetic policy (policy.yaml). The loan manual and BSP circulars are not loaded in this demo."
- **`server.go` (modify):** `Config{Token string; Store *store.Store}` (Store required). Register the ten tools on `ruribot-case`; delete the `get_case` stub; keep the outbound stub.
- **`server_test.go` (modify):** keep the auth/healthz tests, using `storetest.Open`. Drop the stub assertions. Assert that `/mcp/case` lists exactly the ten S3 names with the S3 `readOnlyHint` values.
- **`cmd/ruribot/main.go` (modify):** pass the store into `mcpserver.Config`.
- **`case_tools_test.go`.** Using `storetest.Open`, the clock at 2026-11-29 10:00 Manila, `httptest` and the SDK client with a bearer token:
  1. **B14 parity.** `open_case("Teresa Lopez","agri")`. Attach every `[name, raw]` from `../../testdata/golden/B14.json` (`raw`), in order, with `file_label = name`. Then:
     - `check_completeness` items/unrecognised/extra/flags equal the fixture.
     - `draft_loan_packet` markdown equals the fixture's `loan_file_markdown` with `case GOLDEN` replaced by `case <case_no>`.
  2. **Re-check.** Attach B14-R's `01_id.png` and `03_rsbsa.png` raw as `r_01_id.png` / `r_03_rsbsa.png`. `changed.resolved == ["identity","farmer_registration"]`. A following `check_completeness` gives `complete == true`, `extra == ["01_id.png"]` (the expired ID is no longer the chosen identity document) and `unrecognised == ["07_unrelated_photo.png"]`.
  3. **Extract saves nothing.** `extract_document` with `doc_type:"banana"` and `amount_php:"PHP 1,234.50"` → `fields.doc_type == "other"`, `amount_php == 1234.5`, a note present, and no new document row.
  4. **Refusals.** Unknown `case_no`, bad product and an empty applicant each give `IsError`, and each still writes an audit row with `ok=false`.
  5. **No mobile.** `get_customer("Ricardo Pascual")` → found C0003; the raw result JSON has no `mobile` key and no `+63`.
  6. **Search.** `search_policy("RSBSA")` returns `farmer_registration` with `[rule: POL-AGRI-1.3]`.
  7. **Audit count.** Audit rows for the case equal the number of case-scoped calls made.
  8. **Fail closed.** After `store.Close()`, a tool call returns an error or `IsError` and never a success.

## Do not
- Touch files outside the `files` list. Don't change the store API or the rules output.
- Add a tool not in S3, or any tool or field that approves, declines, scores, sets a status or returns a phone number.
- Store a checklist status anywhere (D20).
- Create or switch branches, commit, or push.

## Done when
```bash
cd ruribot-hermes/mcp-server && test -z "$(gofmt -l .)"
cd ruribot-hermes/mcp-server && go vet ./...
cd ruribot-hermes/mcp-server && TEST_DATABASE_URL='postgres://postgres:test@localhost:55432/postgres?sslmode=disable' go test ./...
! grep -rniE '"(approve|decline|reject|update_checklist|set_status)[a-z_]*"' ruribot-hermes/mcp-server --include='*.go'
docker compose -f ruribot-hermes/docker-compose.yml config -q
```
- `go test ./internal/mcpserver/ -v` shows the eight scenarios passing, not skipped.
