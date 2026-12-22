---
type: prompt
plan: "[[2026-11-30-hermes-go-mcp]]"
id: 08
unit:
status: todo
model: opus
effort: high
depends_on: [07]
parallel_group: G
files:
  create:
    - ruribot-hermes/mcp-server/internal/sms/sms.go
    - ruribot-hermes/mcp-server/internal/sms/sms_test.go
    - ruribot-hermes/mcp-server/internal/mcpserver/outbound_tools.go
    - ruribot-hermes/mcp-server/internal/mcpserver/outbound_tools_test.go
  modify:
    - ruribot-hermes/mcp-server/internal/mcpserver/server.go
    - ruribot-hermes/mcp-server/cmd/ruribot/main.go
  delete: []
---
# 08 · `ruribot-outbound`: SMS rules and sender

## Task
Replace the `queue_borrower_sms` spike stub with the real tool. The calling agent is **untrusted and possibly prompt-injected** (it reads borrower photos), so the server, not the prompt, enforces every rule:
- fixed template only;
- the number on record only (never an argument);
- at most one SMS per case per Manila day, race-free;
- an audit row with the approval note, or the call fails.

Real sending through Twilio happens only when explicitly enabled; otherwise the SMS stays `queued`.

## Context
- Repo root `/home/apa/Code/amihan-inclusive-payments`. Module `ruribot` at `ruribot-hermes/mcp-server`.
- Existing:
  - `internal/mcpserver/audit.go`: `addTool`, `refuse`, audit fail-closed (prompt 07). Reuse it and pass the approval note.
  - `case_tools.go`: case validation helpers, lookup and assessment recomputation. Reuse, don't duplicate.
  - `internal/store`: `QueueSMS` (ON CONFLICT on `(case_id, manila_date)`), `MarkSMS`, `SMSForCase`, `AddEvent`, `GetCase`.
  - `internal/rules`: `Assess` → `GapText{en,tl}`, `Lookup.Mobile()`.
- Plan: `docs/plans/2026-11-30-hermes-go-mcp/2026-11-30-hermes-go-mcp.md`. **S3 (`/mcp/outbound` table and refusal list) is the contract.** Also read **D4** (number source and masking; empty seed mobiles), **D12** (sending is off by default), **D18** (only `gap_list`; Tagalog default, and it's a draft), **D19** and **S2** (env keys).
- Approval note constant: `approved in Hermes before this call; approval mode and approver are not visible to the server`.

### Files
- **`internal/sms/sms.go`:**
  - `const TemplateGapList = "gap_list"`.
  - `func Render(template, lang string, a rules.Assessment) (string, error)`: only `gap_list` and `tl`/`en`; returns `a.GapText[lang]`.
  - `func ValidMobile(n string) bool` (`^\+639\d{9}$`).
  - `func Mask(n string) string` → `+63•••••` + the last 4 digits; `""` → `""`.
  - `type Sender interface{ Send(ctx context.Context, to, body string) (sid string, err error) }`.
  - `type Twilio struct{ AccountSID, AuthToken, From, BaseURL string; HTTP *http.Client }` (BaseURL default `https://api.twilio.com`). `Send` POSTs form `To`, `From`, `Body` to `/2010-04-01/Accounts/{sid}/Messages.json` with basic auth and a 10 s timeout, and parses `sid`. On non-2xx, return an error with Twilio's `message` field (never include the token).
  - `func SenderFromEnv() Sender` returns nil unless `SMS_SEND_ENABLED == "true"` and all three `TWILIO_*` values are set. If enabled with values missing, log a warning and return nil.
- **`internal/mcpserver/outbound_tools.go`:** `queue_borrower_sms` on `ruribot-outbound`, no read-only hint.
  - **Explicit `InputSchema`:** `type: object`, properties `case_no` (string), `template` (enum `["gap_list"]`), `lang` (enum `["tl","en"]`); `required: [case_no, template]`; **`additionalProperties: false`**.
  - **Also reject unknown keys in the handler** from the raw arguments (defence in depth; don't rely on SDK validation). Test that `{"to": "+639…"}` and `{"phone": …}` are refused.
  - Steps, in order. Each failure is a `refuse` with the S3 wording, and **no outbox row is written**:
    1. Validate the template and lang (default `tl`).
    2. The case exists and its status is `open`.
    3. Assess; `complete` → "nothing missing".
    4. Number = core mobile when the lookup is `found` and `Mobile() != ""`, else `case.Mobile`. Empty → "no mobile number on record; ask a staff member to add the borrower's mobile in the teller screen". Then `ValidMobile` (defence).
    5. `Render`.
    6. `QueueSMS`; not queued → "one SMS per case per day: an SMS for this case was already queued today".
    7. Timeline `sms_queued {sms_id, status:"queued", to: Mask}`.
    8. If a `Sender` is configured: `Send`, then `MarkSMS` sent/failed plus timeline `sms_sent` / `sms_failed {error}`. A send failure **isn't** a tool error: return `status: failed`.
  - Output `{sms_id, status, to: Mask(n), body}`. The audit approval note is the constant above. Audit args are stored as received; they contain no number, because the schema forbids one.
- **`server.go` (modify):** `Config` gains `Sender sms.Sender` (nil = queue only). Register the real tool and delete the `// SPIKE STUBS` block entirely.
- **`cmd/ruribot/main.go` (modify):** `Sender: sms.SenderFromEnv()`. Log `sms sending: enabled` or `disabled (queued only)`.
- **`sms_test.go`:** Render, ValidMobile and Mask tables. `SenderFromEnv` with and without env (`t.Setenv`). `Twilio.Send` against an `httptest` server: the method, path, form fields and basic auth are correct; a 400 with `{"message":"x"}` → an error containing `x`.
- **`outbound_tools_test.go`:** storetest, clock 2026-11-29 10:00 Manila, a fake `Sender` recording calls (nil for the queue-only cases).
  1. B14 case (attach golden B14 raw) with no mobile → refused "no mobile number", no outbox row, audit `ok=false` with the approval note.
  2. Set a staff mobile via `store.SetMobile(…, "+639171234567", "teller:test")` → `queued`, `body == GapText["tl"]`, `to == "+63•••••4567"`, timeline `sms_queued`, audit `ok=true`.
  3. Same day again → refused, still one row. Clock +24 h → queued again.
  4. 8 concurrent calls on a fresh case → exactly one queued (count rows).
  5. Template `promo`, lang `fr`, or an extra key `to`/`phone` → refused before any read.
  6. A complete case (attach B01 golden raw for `Juan M. Dela Cruz`) → "nothing missing".
  7. A case set to `parked` (SQL in the test) → refused.
  8. **Core number wins.** `ImportCore` with a seed copy where C0003 has mobile `+639180000003`; a case for `Ricardo Pascual` with a different staff mobile → sent to the core number (check the fake Sender's `to`).
  9. Fake Sender success → `sent` plus a provider sid. Fake error → `failed` plus `sms_failed`, and the tool result isn't `IsError`.
  10. `tools/list` on `/mcp/outbound` → exactly `queue_borrower_sms`, `ReadOnlyHint` not true, the schema has `additionalProperties: false` and no property named `to`, `phone`, `number` or `mobile`.

## Do not
- Touch files outside the `files` list.
- Accept a number, a free-text body or a template name from the agent in any form.
- Send when `SMS_SEND_ENABLED` isn't exactly `true`. Never log a full phone number or a Twilio token.
- Add dependencies (no Twilio SDK), or add inbound webhooks.
- Create or switch branches, commit, or push.

## Done when
```bash
cd ruribot-hermes/mcp-server && test -z "$(gofmt -l .)"
cd ruribot-hermes/mcp-server && go vet ./...
cd ruribot-hermes/mcp-server && TEST_DATABASE_URL='postgres://postgres:test@localhost:55432/postgres?sslmode=disable' go test ./...
! grep -rn 'SPIKE STUB' ruribot-hermes/mcp-server --include='*.go'
! grep -rniE '"(approve|decline|reject|update_checklist|set_status)[a-z_]*"' ruribot-hermes/mcp-server --include='*.go'
```
- `go test ./internal/mcpserver/ ./internal/sms/ -v` shows all ten outbound scenarios passing, not skipped.
