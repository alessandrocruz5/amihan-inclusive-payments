---
type: prompt
plan: "[[2026-12-22-ruri-telegram-agents]]"
id: "12"
unit:
status: todo
model: opus
effort: high
depends_on: ["11"]
parallel_group: L
files:
  create:
    - ruribot-hermes/mcp-server/internal/miniapp/initdata.go
    - ruribot-hermes/mcp-server/internal/miniapp/initdata_test.go
    - ruribot-hermes/mcp-server/internal/miniapp/miniapp.go
    - ruribot-hermes/mcp-server/internal/miniapp/miniapp_test.go
    - ruribot-hermes/mcp-server/internal/miniapp/static/index.html
    - ruribot-hermes/mcp-server/internal/miniapp/static/app.js
  modify:
    - ruribot-hermes/mcp-server/cmd/ruribot/main.go
  delete: []
---
# 12 · Teller Mini App: review and decision

## Task
Build the Telegram Mini App where a **teller, not an agent**, reviews a loan file and approves, declines or asks for more. Every API call is authenticated by Telegram-signed `initData`, checked with the teller bot token, and the user must be in `TELLER_TELEGRAM_IDS`. The decision is recorded in one transaction together with its audit row (`store.Decide`). Then the borrower is notified through the customer bot. Serve the app on its own listener, `APP_ADDR`.

## Context
- Repo root: the output of `git rev-parse --show-toplevel`. Module `ruribot` at `ruribot-hermes/mcp-server`.
- Existing:
  - `internal/caseview` (P11: `Load` → the S4 detail body).
  - `internal/store` (S9: `Decide`, `DocumentFile`, `AddAudit`, `AddNotification`, `AddEvent`, `ErrWrongStatus`, `ErrStaleVersion`, `ErrNotFound`).
  - `internal/notify` (`Sender`, `BorrowerApproved`, `BorrowerDeclined`, `BorrowerMoreInfo`).
  - `internal/policy` (`Get`, `Product.Item`), `internal/rules` (`OneLine`, `ManilaToday`).
  - `cmd/ruribot/main.go` (MCP listener, store, notify).
- Plan: `docs/plans/2026-12-22-ruri-telegram-agents/2026-12-22-ruri-telegram-agents.md`. **S6 is the contract**: auth, routes, decision body, headers, UI and the test vector. Also read **D2, D10, D13, D14**, **S7** (borrower texts, notification recording) and **S8** (decisions, audit).
- Telegram facts:
  - The page loads `https://telegram.org/js/telegram-web-app.js`. Then `Telegram.WebApp.initData` is the raw query string, `initDataUnsafe.start_param` holds the case from a `t.me/<bot>/<app>?startapp=` link, and `Telegram.WebApp.showConfirm(msg, cb)` and `ready()`/`expand()` exist.
  - Web-app buttons pass `?case=` in our URL instead.
- The look: reuse the CSS variables and card/table/button styles from `loan-file-agent/app/static/index.html:7-66` (light and dark), adapted to Telegram's `var(--tg-theme-*)` colours where present. **`textContent` only: never `innerHTML`, `insertAdjacentHTML`, `outerHTML` or `document.write`.**

### `initdata.go` (stdlib)
```go
type User struct{ ID int64 `json:"id"`; FirstName string `json:"first_name"`; LastName string `json:"last_name"`; Username string `json:"username"` }
func (u User) DisplayName() string      // "First Last (@username)"; parts omitted when empty
var ErrInitData = errors.New("invalid init data")
func Verify(initData, botToken string, now time.Time, maxAge time.Duration) (User, string /* hash hex */, error)
func Build(fields map[string]string, botToken string) string   // returns a full signed initData query string (used by tests and the smoke)
```
`Verify` follows S6 exactly:
- `url.ParseQuery`; `hash` is required and removed;
- `data_check_string` = the sorted `k=v` pairs joined by `\n`;
- `secret = HMAC_SHA256(key=[]byte("WebAppData"), msg=botToken)`;
- compare with `hmac.Equal` on the hex-decoded hash;
- `auth_date` must parse, and `now - auth_date` must be ≤ `maxAge` (and not more than 60 s in the future);
- `user` is required and its JSON must decode with `id > 0`.

### `miniapp.go`
- `type Config struct{ Store *store.Store; Notify notify.Sender; BotToken string; TellerIDs map[int64]bool; Now func() time.Time }` and `func New(cfg Config) http.Handler`, routes under `/app/`.
- **Static files:** embed `static/*`. `GET /app/` → `index.html`; `GET /app/app.js` → `app.js` (`text/javascript; charset=utf-8`).
- **Headers:** set the S6 headers on every response.
- **API auth.** For every `/app/api/...` route:
  - `cfg.BotToken == ""` → 503 "mini app disabled";
  - read `Authorization: tma <initData>`;
  - `Verify` with `maxAge` 24 h for GET and 1 h for POST; failure → 401 `{"error":"reopen the review from Telegram"}`;
  - the user isn't a teller → 403 `{"error":"not a teller"}`.
- **`GET /app/api/cases/{case_no}`:**
  - `caseview.Load` (404 on `ErrNotFound`);
  - add `url` = `/app/api/cases/<case_no>/files/<file_label>` to each document;
  - write the audit row `{Endpoint:"miniapp", Tool:"view_case", Actor:"tg:<id>", CaseNo, Args:{}, OK:true}`. If that write fails → 500, and the body isn't sent.
- **`GET /app/api/cases/{case_no}/files/{file_label}`:** `DocumentFile` → the bytes with the stored media type, `Content-Disposition: inline`, and `Content-Security-Policy: sandbox` for this response. 404 if not found.
- **`POST /app/api/cases/{case_no}/decision`:**
  1. Request checks: `Content-Type: application/json` and a body ≤ 4 KiB (`http.MaxBytesReader`), decoded with `DisallowUnknownFields`.
  2. Validation per S6 (400 with a message):
     - `decision` is one of the three values;
     - `reason` = `rules.OneLine(strings.TrimSpace)`, 3–500 runes for decline and more_info, ≤500 for approve;
     - `items`: for more_info, ≥1 and each a valid `policy.Get(case.Product)` item id, deduplicated; otherwise it must be empty.
  3. `store.Decide(NewDecision{CaseNo, Decision, TellerTgID, TellerName: user.DisplayName(), Reason, RequestedItems, PacketVersion, InitDataHash: hash, AuditArgs: {decision, packet_version, reason, items}})`. Errors: `ErrWrongStatus` → 409 "this file is not waiting for a decision"; `ErrStaleVersion` → 409 "the file changed; reload it"; `ErrNotFound` → 404.
  4. Notify the borrower: build the text in the case's `lang` (more_info uses the items' `label` or `label_tl` and the reason as the note), then `cfg.Notify.Send(ctx, "customer", case.TgUserID, text, "")`. Record it with `AddNotification` and timeline `notified {bot:"customer", kind:<decision>, status}`. A notification failure doesn't undo the decision.
  5. Respond 200 `{case_no, status, notified: status != "failed"}`.
- No other state-changing route.

### `static/index.html` + `static/app.js`
- `index.html` loads `https://telegram.org/js/telegram-web-app.js` and then `/app/app.js`, with no inline script.
- **Banner:** "Synthetic data only · Ruri prepares the file; you decide."
- **Sections:**
  - case header (number, applicant, product, status);
  - checklist (status, label, file, reason, `[rule]`);
  - flags (label, message, files, record);
  - bank records (lookup status, member since, loans summary);
  - documents: thumbnail via `fetch(url, {headers:{Authorization:'tma '+initData}})` → `URL.createObjectURL`. PDFs get an "Open PDF" link built the same way. Each document carries the caption "Read by the server's reader from the photo; check the original."
  - the loan file in a `<pre>`;
  - decision history;
  - the timeline (collapsed).
- **Decision form,** only when the status is `in_review`:
  - three buttons, **Approve**, **Decline**, **Ask for more**;
  - Ask for more shows checkboxes of the checklist items and a note box; Decline shows a reason box;
  - each button calls `Telegram.WebApp.showConfirm("Record <decision> for <case_no>? This is final.")` before POSTing `{decision, packet_version, reason, items}`;
  - after a 2xx, reload the case; on 409, show the message and reload.
- **Case source:** `Telegram.WebApp.initDataUnsafe.start_param`, else `new URLSearchParams(location.search).get('case')`.
- **Errors:** show the API's `error` text.

### Tests
**`initdata_test.go`:**
- The S6 vector verifies at now = 1767225660, returning `ID == 111222333` and `DisplayName() == "Tess (@tess_teller)"`.
- It fails with a changed `user`, a different bot token, `hash` removed, or `auth_date` older than `maxAge`.
- `Build` round-trips through `Verify`.

**`miniapp_test.go`** (storetest; a case taken to `in_review` through store calls with `golden/B14.json` + `B14-R` raw → `rules.Clean`; a recording fake `Sender`; teller 111222333; `initData` from `Build` at the store clock):
- `GET` with a valid teller → 200; the body has `assessment.flags`, `packet.version == 1`, `documents[0].url`; one `view_case` audit row.
- A non-teller user → 403. No header → 401. A bad hash → 401. `BotToken == ""` → 503.
- The file route returns the exact bytes and media type.
- **POST `more_info`:**
  - with no reason → 400;
  - with an unknown item → 400;
  - with `{items:["identity"], reason:"Please send a clearer ID photo"}` → 200, `status: "more_info"`;
  - the recording sender got one `customer` send to the case's tg, whose text contains the case number and "Please send a clearer ID photo";
  - one decision row; one `decide` audit row;
  - a second POST → 409.
- **Approve path:** add a document (clock +1 min) → `Submit` (version 2) → POST approve with version 1 → 409 stale; with version 2 → 200 `approved`.
- A POST whose `initData` `auth_date` is 2 h old → 401, while a GET with the same → 200.
- **Body hygiene:** 5 KiB → 413 or 400; an unknown field → 400; `text/plain` → 415 or 400.
- **Static files:** `index.html` and `app.js` contain none of `innerHTML`, `insertAdjacentHTML`, `outerHTML`, `document.write` or `eval(`. `index.html` has no inline `<script>` with a body.

### `cmd/ruribot/main.go` (modify)
- A second `http.Server` on `APP_ADDR` (default `:8080`) serving `miniapp.New(miniapp.Config{Store, Notify, BotToken: TELLER_BOT_TOKEN, TellerIDs, Now: store.Now})`.
- Timeouts: ReadHeader 10 s, Read 30 s, Write 60 s. Graceful shutdown with the MCP server.
- Log `mini app disabled: TELLER_BOT_TOKEN unset` when the token is empty.

## Do not
- Touch files outside the `files` list. Don't import `internal/miniapp` from `internal/mcpserver` or `internal/caseview`.
- Use cookies, sessions or any auth other than `initData`. No "dev mode" that skips `Verify`.
- Add frameworks or CDNs other than `telegram-web-app.js`. Vanilla JS only.
- Change a decision after it's recorded (no update or delete routes).
- Create or switch branches, commit, or push.

## Done when
```bash
(cd ruribot-hermes/mcp-server && test -z "$(gofmt -l .)")
(cd ruribot-hermes/mcp-server && go vet ./...)
(cd ruribot-hermes/mcp-server && TEST_DATABASE_URL='postgres://postgres:test@localhost:55432/postgres?sslmode=disable' go test -race ./...)
! grep -nE 'innerHTML|insertAdjacentHTML|outerHTML|document\.write|eval\(' ruribot-hermes/mcp-server/internal/miniapp/static/*
! grep -rn '"ruribot/internal/miniapp"' ruribot-hermes/mcp-server/internal/mcpserver ruribot-hermes/mcp-server/internal/caseview
```
- Locally, with `TELLER_BOT_TOKEN` set, `curl -s localhost:8080/app/` returns the page, and `curl -s -o /dev/null -w '%{http_code}' localhost:8080/app/api/cases/LF-2612-0001` prints `401`.
