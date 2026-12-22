---
type: prompt
plan: "[[2026-11-30-hermes-go-mcp]]"
id: 09
unit:
status: todo
model: sonnet
effort: high
depends_on: [08]
parallel_group: H
files:
  create:
    - ruribot-hermes/mcp-server/internal/teller/teller.go
    - ruribot-hermes/mcp-server/internal/teller/static/index.html
    - ruribot-hermes/mcp-server/internal/teller/teller_test.go
  modify:
    - ruribot-hermes/mcp-server/cmd/ruribot/main.go
  delete: []
---
# 09 · Teller screen

## Task
Build the minimal **people-only** teller screen. It has three parts:
- a queue of open files;
- one file's view: checklist, flags, documents, loan packet, SMS outbox, timeline and audit;
- one staff action: add a borrower's mobile number when the core has none.

It's served on its own listener with basic auth that fails closed. There are no decision buttons.

## Context
- Repo root `/home/apa/Code/amihan-inclusive-payments`. Module `ruribot` at `ruribot-hermes/mcp-server`.
- Existing: `internal/store` (S5), `internal/rules` (Assess, LookupCustomer, ManilaToday, the Lookup JSON with no mobile), `internal/policy`, `internal/sms` (`ValidMobile`, `Mask`), `cmd/ruribot/main.go`.
- Plan: `docs/plans/2026-11-30-hermes-go-mcp/2026-11-30-hermes-go-mcp.md`. Read **D4** (number rules: core wins, masked everywhere), **D10** (no decision buttons), **D15** (basic auth, 503 when unset, CSRF rule), **D19** (audit for staff actions), **D20** (the checklist is derived) and **S4** (timeline steps; `audit.endpoint = "teller"`).
- The look: copy the CSS variables and the base card, table and button styles from `loan-file-agent/app/static/index.html:7-66` (light and dark). Keep the phone-friendly layout. **Render with `textContent` only: never `innerHTML`, `insertAdjacentHTML` or `document.write`.**

### Files
- **`teller.go`:** `func New(st *store.Store, user, pass string) http.Handler`, routes under `/teller/`.
  - If `user` or `pass` is empty, every route returns `503 "teller screen disabled: set TELLER_USER and TELLER_PASSWORD"`.
  - Otherwise basic auth with constant-time compares; a failure → `401` with `WWW-Authenticate: Basic realm="ruribot"`.
  - Headers on every response: `Cache-Control: no-store`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `Content-Security-Policy: default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; img-src 'self'; frame-ancestors 'none'`.
  - Routes:
    - `GET /teller/` → the embedded `static/index.html`.
    - `GET /teller/api/cases` → `{as_of, cases:[{case_no, applicant, product, created_at, days_open, counts, gaps, flags, mobile_on_record, sms_today}]}`, sorted by flag count desc, then `case_no`.
    - `GET /teller/api/cases/{case_no}` → `{case:{case_no,product,applicant,status,created_at}, lookup, mobile:{on_record, masked, source:"core"|"staff"|"", can_set}, assessment, documents:[{file_label, source, created_at, fields}], packet:{version, markdown}|null, sms:[{queued_at, status, to (masked), lang, body}], timeline:[…], audit:[…]}`. Unknown case → 404. **No unmasked number anywhere in any response.** `can_set` = no core mobile for a found lookup.
    - `POST /teller/api/cases/{case_no}/mobile`, JSON `{"mobile":"+639…"}`.
      - **CSRF:** require `Sec-Fetch-Site: same-origin` or an `Origin` equal to `http://`/`https://` + `r.Host`; otherwise 403.
      - `Content-Type: application/json`, body ≤ 1 KiB.
      - `ValidMobile`, else 400. A core mobile exists → 409 "this borrower's number comes from the core record".
      - Then `SetMobile(caseNo, n, "teller:"+user)`, timeline `mobile_set {to: Mask, by}`, and audit `{Endpoint:"teller", Tool:"set_mobile", Actor:"teller:"+user, CaseNo, Args:{"mobile":Mask}, OK:true}`. If the audit write fails, return 500 and don't report success.
      - Success → 204.
  - No other state-changing routes.
- **`static/index.html`** (one file, inline CSS and JS):
  - A banner: "Synthetic data only · RuriBot prepares the file; people decide. Record the decision in the bank's own system."
  - **Queue view:** case no, applicant, product, days open, gaps, flags, SMS today. Auto-refresh every 15 s. Click a row to open the case (`#/case/LF-…`).
  - **Case view:**
    - checklist (status, label, file, reason, `[rule]`) and flags;
    - documents, each labelled "Read by the agent from the photo; check the original";
    - the loan packet in a `<pre>`;
    - SMS outbox, with the note "Tagalog wording is a draft pending a native speaker's check";
    - timeline and audit tables;
    - a mobile form only when `can_set`; it sends `fetch` with `Content-Type: application/json`.
  - No approve, decline, recommend or score controls or wording.
- **`teller_test.go`** (storetest; create cases and documents via the store, attaching golden B14 raw through `rules.Clean`):
  - Unset creds → 503. Wrong creds → 401.
  - List and detail JSON shapes. Detail has the B14 counts.
  - The detail response contains no `+639` other than masked forms: assert by regex `\+639\d{9}` not found after a staff mobile is set.
  - POST without `Sec-Fetch-Site`/`Origin` → 403. With `Sec-Fetch-Site: same-origin` → 204, plus timeline and audit rows. Invalid number → 400.
  - Core mobile present (import a seed copy with a mobile) → 409.
  - The `index.html` bytes contain none of `innerHTML`, `insertAdjacentHTML`, `document.write`, and no case-insensitive `approve` or `decline`.
- **`cmd/ruribot/main.go` (modify):** a second `http.Server` on `TELLER_ADDR` (default `:8080`) serving `teller.New(st, os.Getenv("TELLER_USER"), os.Getenv("TELLER_PASSWORD"))`, with the same timeouts and graceful shutdown. Log when the teller is disabled.

## Do not
- Touch files outside the `files` list. No new dependencies or frameworks; vanilla JS only.
- Add decision buttons, status changes, document edits, or any route the MCP agent could use. The agent has no teller credentials.
- Show or log an unmasked phone number.
- Create or switch branches, commit, or push.

## Done when
```bash
cd ruribot-hermes/mcp-server && test -z "$(gofmt -l .)"
cd ruribot-hermes/mcp-server && go vet ./...
cd ruribot-hermes/mcp-server && TEST_DATABASE_URL='postgres://postgres:test@localhost:55432/postgres?sslmode=disable' go test ./...
! grep -nE 'innerHTML|insertAdjacentHTML|document\.write' ruribot-hermes/mcp-server/internal/teller/static/index.html
! grep -niE 'approve|decline' ruribot-hermes/mcp-server/internal/teller/static/index.html
```
- Running locally with `TELLER_USER=t TELLER_PASSWORD=p`, `http://localhost:8080/teller/` asks for a login and shows the queue. A case attached through the MCP tools appears within 15 s.
