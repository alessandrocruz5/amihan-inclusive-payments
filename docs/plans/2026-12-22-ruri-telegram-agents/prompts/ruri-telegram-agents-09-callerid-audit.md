---
type: prompt
plan: "[[2026-12-22-ruri-telegram-agents]]"
id: "09"
unit:
status: todo
model: opus
effort: high
depends_on: ["07", "08a"]
parallel_group: I
files:
  create:
    - ruribot-hermes/mcp-server/internal/callerid/callerid.go
    - ruribot-hermes/mcp-server/internal/callerid/callerid_test.go
    - ruribot-hermes/mcp-server/internal/mcpserver/audit.go
  modify:
    - ruribot-hermes/mcp-server/internal/mcpserver/server.go
    - ruribot-hermes/mcp-server/internal/mcpserver/server_test.go
    - ruribot-hermes/mcp-server/cmd/ruribot/main.go
  delete: []
---
# 09 · Caller stamp, audit wrapper, server wiring

## Task
Build the identity boundary and the tool-registration wrapper that every Customer and Teller tool will go through:
1. Verify the `_caller` stamp (S5) with the endpoint's key.
2. On the teller endpoint, require the caller to be a known teller.
3. Run the handler.
4. Write **exactly one audit row per call**, and **fail the call if that row can't be written**.

Then remove prompt 01's spike stubs, and wire the store, reader and notifier into the server config and `main`. The tools themselves come in prompts 10 and 11.

**Gate:** run this only after G1 is GO on `ruribot-hermes/SPIKE.md` item 1 (identity). If item 1 is NO-GO or blank, stop and report: fallback F1 changes this prompt.

## Context
- Repo root: the output of `git rev-parse --show-toplevel`. Module `ruribot` at `ruribot-hermes/mcp-server`.
- Existing:
  - `internal/mcpserver/server.go` (P01): two endpoints with per-endpoint bearer auth, the `// SPIKE STUBS` block, and `registerCustomer`/`registerTeller`.
  - `internal/store` (P07, the S9 API, `storetest.Open`).
  - `internal/reader` (P08, Gemini client from P08a: `Reader`, `NewGemini`, `NewFixture`, `LoadFixtures`).
  - `internal/notify` (P08: `Sender`, `NewTelegram`, `NewLogOnly`).
- Plan: `docs/plans/2026-12-22-ruri-telegram-agents/2026-12-22-ruri-telegram-agents.md`. **S5 is the contract** (format, verify rules, test vectors). Also read **S2** (env), **S8** (audit columns, actors), **D7**, **D22** and the G1 results in `ruribot-hermes/SPIKE.md`.
- The MCP SDK refusal shape: `&mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: reason}}}`. Confirm with `go doc`. A handler that returns a Go `error` makes the call fail at the protocol level.

### `internal/callerid/callerid.go` (stdlib only)
```go
type Caller struct{ Agent, Tool, Ref string; TgID int64; TS int64 }
var ErrInvalid = errors.New("caller could not be verified")
func Sign(key []byte, agent, tg, tool string, ts int64, ref string) string            // hex HMAC-SHA256 of "v1|agent|tg|tool|ts|ref"
func Verify(key []byte, agent, tool, ref string, stamp map[string]any, now time.Time) (Caller, error)
func Strip(stamp map[string]any) map[string]any                                       // copy without "sig", for audit
```
`Verify` applies every rule in S5:
- `v == 1`;
- `agent` and `tool` match;
- `|now−ts| ≤ 300 s`;
- `tg` matches `^[1-9][0-9]{0,18}$` and parses as int64;
- `ref` equals the call's ref;
- the signature matches (`hmac.Equal` on decoded bytes).

JSON numbers arrive as `float64`, so accept `float64` or `json.Number` for `v`/`ts` only when the value is integral. Any failure → `ErrInvalid` (wrap the detail for server logs only).

### `internal/callerid/callerid_test.go`
- `TestVector`: `Sign` reproduces all three S5 vectors exactly.
- `Verify` accepts a freshly signed stamp. It rejects each of:
  - the wrong agent;
  - the wrong tool;
  - `ts` at +301 s and at −301 s;
  - `tg` of `"0123"`, `"abc"` or 20 digits;
  - a ref mismatch;
  - one flipped sig character;
  - a missing `sig`;
  - `v: 2`;
  - a non-integral `ts`.
- `Strip` removes `sig` and leaves the input unchanged.

### `internal/mcpserver/server.go` (modify)
- The config grows to:
  ```go
  type Config struct {
    CustomerToken, TellerToken, CustomerStampKey, TellerStampKey string
    TellerIDs map[int64]bool
    MediaPrefix, MediaRoot, PublicHost, TellerBotUsername, MiniAppShortName string
    MaxNewCasesPerDay int
    Store *store.Store; Reader reader.Reader; Notify notify.Sender
    Now func() time.Time // defaults to Store.Now
  }
  ```
- `New` returns an error when:
  - a token or stamp key is shorter than 32 characters;
  - any two of the four secrets are equal;
  - `Store`, `Reader` or `Notify` is nil.
- **Delete the whole `// SPIKE STUBS` block.** After this prompt both endpoints list zero tools; prompts 10/11 register theirs in `registerCustomer`/`registerTeller`.

### `internal/mcpserver/audit.go`
- An endpoint descriptor: `type endpoint struct{ name string /* "customer"|"teller" */; key []byte; tellersOnly bool }`.
- Inputs embed `type base struct{ Caller map[string]any \`json:"_caller,omitempty" jsonschema:"Set by the system. Leave this out."\` }`. A tool whose input has a `file_ref` implements `interface{ fileRef() string }`; every other tool's ref is `""`.
- A generic registration helper:
  `func addTool[In stamped, Out any](srv *mcp.Server, d *deps, ep endpoint, tool *mcp.Tool, h func(ctx context.Context, c callerid.Caller, in In) (Out, error))`.

  The wrapper does this, in order:
  1. Read the raw argument JSON from the request. Its `_caller` stripped of `sig` (`callerid.Strip`) goes into the audit `args`.
  2. `callerid.Verify(ep.key, ep.name, tool.Name, ref, in.Caller, d.now())`. On failure, audit `{actor:"unverified", ok:false, error:"caller could not be verified"}` → refusal with that text.
  3. If `ep.tellersOnly && !d.cfg.TellerIDs[c.TgID]`, audit `{actor:"tg:<id>", ok:false, error:"not a teller"}` → refusal "not a teller".
  4. Run `h` with a context that carries a per-call `*callInfo{caseNo string}`. Handlers record the case they touched through `noteCase(ctx, caseNo)`, because customer tools find the case from the caller, not from the args.
  5. Error mapping:
     - `refuse(format, args...)` creates a `refusal` error → `IsError` with its text;
     - any other error → logged server-side (no SQL or stack text in the result) → `IsError` "internal error; please try again".
  6. Write the audit row: `store.Audit{Endpoint: ep.name, Tool: tool.Name, Actor: "tg:<id>", CaseNo: callInfo.caseNo, Args, OK, Error, Result: <output JSON; if over 16 KiB, {"truncated":true,"bytes":n}>}`.
  7. **If any audit write fails, return a Go error from the MCP handler** (a protocol error), so no result reaches the agent unlogged.
- A helper `func (d *deps) today() time.Time { return rules.ManilaToday(d.now()) }`.

### `internal/mcpserver/server_test.go` (modify)
Build the test config with `storetest.Open(t)`, `reader.NewFixture(nil)` and `notify.NewLogOnly(t.Logf)`, with keys and tokens of 32+ chars. Keep the auth and `/healthz` tests (a, f, g from P01). Replace the stub tests with:
- Both endpoints list zero tools.
- `New` rejects a short stamp key, a stamp key equal to a token, and a nil Store.
- **Wrapper tests.** Register test-only tools with `addTool` on fresh `mcp.Server`s served through the real auth handler (the test is in package `mcpserver`):
  - (1) A valid stamp → the handler gets the right `TgID`; one audit row with actor `tg:<id>`, `ok=true`, and args holding `_caller` without `sig`.
  - (2) A forged sig → refusal "caller could not be verified"; an audit row with actor `unverified`; the handler didn't run.
  - (3) A stamp signed for another tool name → refused.
  - (4) A stamp ref that differs from the `file_ref` arg → refused.
  - (5) On a `tellersOnly` endpoint, a tg not in `TellerIDs` → "not a teller", audited.
  - (6) A handler returning `refuse("nope")` → `IsError` "nope", audit `ok=false`, `error="nope"`.
  - (7) A handler returning a plain error → `IsError` "internal error; please try again".
  - (8) After `store.Close()`, a call returns a protocol error or `IsError`, **never a success**.
  - (9) A 20 KiB result is stored as `{"truncated":true,…}`.

### `cmd/ruribot/main.go` (modify)
Read every mcp-server key in S2:
- **Reader.** `READER_MODE=live` (the default) needs `GEMINI_API_KEY` (fatal if empty; never log it) and builds `reader.NewGemini(READER_BASE_URL, key, READER_MODEL, &http.Client{Timeout: 90 * time.Second})`. Defaults: `READER_MODEL` = `gemini-3.5-flash-lite`, `READER_BASE_URL` = `https://generativelanguage.googleapis.com/v1beta` (S2). There is no `READER_AUTH`. `fixture` builds `reader.NewFixture(LoadFixtures(READER_FIXTURES))`. Anything else is fatal.
- **Notifier.** `NOTIFY_ENABLED=true` needs both bot tokens and builds `notify.NewTelegram`. Otherwise `notify.NewLogOnly(log.Printf)`.
- **Tellers.** Parse `TELLER_TELEGRAM_IDS` as comma-separated int64s. A bad entry is fatal; an empty list logs a warning.
- **Cap.** `MAX_NEW_CASES_PER_DAY` defaults to 30.
- Pass everything into `mcpserver.Config`. Never log a secret's value.

## Do not
- Touch files outside the `files` list. Don't change the store, reader or notify APIs.
- Trust any identity field other than a verified stamp. Don't add an "unauthenticated" or "dev" bypass of `Verify`.
- Create or switch branches, commit, or push.

## Done when
```bash
(cd ruribot-hermes/mcp-server && test -z "$(gofmt -l .)")
(cd ruribot-hermes/mcp-server && go vet ./...)
(cd ruribot-hermes/mcp-server && go test ./internal/callerid/ -run Vector -v)
(cd ruribot-hermes/mcp-server && TEST_DATABASE_URL='postgres://postgres:test@localhost:55432/postgres?sslmode=disable' go test -race ./...)
! grep -n 'SPIKE STUB' -r ruribot-hermes/mcp-server/internal
```
- `go test ./internal/mcpserver/ -v` shows the nine wrapper scenarios passing, not skipped.
