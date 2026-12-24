---
type: prompt
plan: "[[2026-12-22-ruri-telegram-agents]]"
id: "08"
unit:
status: done
model: sonnet
effort: high
depends_on: ["06"]
parallel_group: H
files:
  create:
    - ruribot-hermes/mcp-server/internal/reader/reader.go
    - ruribot-hermes/mcp-server/internal/reader/reader_test.go
    - ruribot-hermes/mcp-server/internal/notify/notify.go
    - ruribot-hermes/mcp-server/internal/notify/templates.go
    - ruribot-hermes/mcp-server/internal/notify/notify_test.go
  modify: []
  delete: []
---
# 08 · Reader and notifier

## Task
Build two stdlib-only packages:
- **`internal/reader`**: the server-side photo reader, a port of the Python `read_one` path over OpenCode Zen's Anthropic Messages endpoint, plus a fixture reader for tests and the smoke.
- **`internal/notify`**: Telegram Bot API sends and every fixed borrower- and teller-facing text.

Nothing is wired into `main` yet.

## Context
- Repo root: the output of `git rev-parse --show-toplevel`. Module `ruribot` at `ruribot-hermes/mcp-server`. Existing: `internal/rules` (`OneLine`), `internal/policy`.
- Plan: `docs/plans/2026-12-22-ruri-telegram-agents/2026-12-22-ruri-telegram-agents.md`. **S13 (Reader) and S7 (Notifications and fixed texts) are the contract.** Also read **D5** (divergences), **D10** and **D12**.
- Python reference: `loan-file-agent/app/app.py:61-79` (`PROMPT`), `:98-151` (`sniff`, `to_block`, `parse_json`, `read_live`), `:154-157` (`read_offline`).
- `testdata/golden/prompt.txt` holds the exact Python `PROMPT` bytes. `testdata/golden/sidecars.json` maps sha256 → sidecar. `testdata/samples/B14/*.png` are real sample photos.
- Stdlib only (D20): `net/http`, `encoding/json`, `encoding/base64`, `crypto/sha256`.

### `internal/reader/reader.go`
- `const Prompt = "…"`: byte-identical to `testdata/golden/prompt.txt`. Use a raw string literal; mind the Python list repr of `DOC_TYPES` (single quotes, `, ` separators). `func PromptSHA256() string`.
- `func Sniff(data []byte) string`, ported exactly: `%PDF` → `application/pdf`; `\x89PNG` → `image/png`; `\xff\xd8\xff` → `image/jpeg`; `RIFF…WEBP` → `image/webp`; `GIF8` → `image/gif`; else `""`.
- `type Result struct{ Raw map[string]any; Model, PromptSHA256 string; InputTokens, OutputTokens int }` and `type Reader interface{ Read(ctx context.Context, data []byte, mediaType string) (Result, error) }`.
- **`NewOpenCode(baseURL, apiKey, model, auth string, hc *http.Client) Reader`.** It implements S13 exactly:
  - URL `strings.TrimRight(baseURL, "/") + "/v1/messages"`.
  - Headers: `content-type: application/json`, `anthropic-version: 2023-06-01`, and `x-api-key: <key>`, or `Authorization: Bearer <key>` when `auth == "bearer"`.
  - Body: `max_tokens` 16000; the document block for PDFs, otherwise an image block with the sniffed media type; then the text block with `Prompt`.
  - Read the response: `stop_reason`, `content[].{type,text}`, `usage.{input_tokens,output_tokens}`.
  - A non-2xx status or a transport error → return an `error` whose text holds the status code and at most 200 bytes of the response body, **never the API key or the request headers**.
  - `stop_reason` `max_tokens` or `refusal` → the S13 illegible `Raw`, with no error.
  - A JSON parse failure (first `{` to last `}`) → the S13 `could not read file (ValueError)` `Raw`, with no error.
  - On success, `Raw` is the parsed object.
- **`NewFixture(index)` and `LoadFixtures(path)`.** The fixture reader looks up `hex(sha256(data))`. An unknown sha → the S13 offline `Raw`. Model `fixture`.

### `internal/reader/reader_test.go`
- `Prompt` equals the bytes of `../../testdata/golden/prompt.txt`.
- `Sniff` on the five magic prefixes and on junk.
- An `httptest.Server` fake of the Messages API checks:
  - the path `/v1/messages`;
  - the `x-api-key` header (and Bearer when `auth=bearer`), plus `anthropic-version`;
  - the request JSON: the model, `max_tokens == 16000`, the image block's media type and base64 data equal to the input, and the text block `== Prompt`.

  Responses to cover:
  - a JSON reply wrapped in prose → `Raw` parsed;
  - `stop_reason: "refusal"` → the illegible note;
  - non-JSON text → the ValueError note;
  - HTTP 500 → error, with no API key substring in `err.Error()`.
- The fixture reader: `LoadFixtures("../../testdata/golden/sidecars.json")`. The bytes of `../../testdata/samples/B14/01_id.png` return the same raw as `golden/B14.json` `raw[0][1]`; unknown bytes return the offline note.

### `internal/notify/templates.go`
Go constants or functions with the S7 texts **exactly**:
- `PrivacyNotice(version string) (en, tl string, ok bool)` (only `v1`).
- `BorrowerApproved(lang, caseNo string) string`, `BorrowerDeclined(lang, caseNo string) string`.
- `BorrowerMoreInfo(lang, caseNo string, labels []string, note string) string`. The caller passes `label` or `label_tl` per `lang`. The note goes through `rules.OneLine` and is capped at 300 runes.
- `TellerReady(caseNo, applicant, product string, present, total, flags int) string`. The applicant goes through `rules.OneLine` and is capped at 80 runes.
- A header comment: Tagalog strings are drafts pending a native speaker's check.

### `internal/notify/notify.go`
- `type Sender interface{ Send(ctx context.Context, bot string, chatID int64, text string, webAppURL string) (status string, err error) }`. `bot` is `customer` or `teller`. `status` is `sent`, `failed` or `logged`.
- `func NewTelegram(customerToken, tellerToken string, hc *http.Client) Sender`:
  - `POST https://api.telegram.org/bot<token>/sendMessage` (the base URL is overridable in a package var, for tests).
  - JSON `{chat_id, text}`, plus `reply_markup: {"inline_keyboard":[[{"text":"Review","web_app":{"url":webAppURL}}]]}` when `webAppURL != ""`.
  - 10 s timeout. Treat non-2xx or `"ok": false` as `failed`.
  - The returned error **redacts the token**: build the error yourself; never return a `*url.Error` that contains the URL.
- `func NewLogOnly(logf func(format string, args ...any)) Sender`: logs `bot`, `chat_id` and the first 80 chars of the text, and returns `logged`.

### `internal/notify/notify_test.go`
- With an `httptest` fake Bot API:
  - check the path `/bot<token>/sendMessage`;
  - check the JSON fields and the `web_app` button;
  - `{"ok":false}` → `failed`;
  - a transport error → `failed`, with no token substring in the error.
- `NewLogOnly` → `logged`.
- Templates:
  - each borrower text contains the case number, in both languages;
  - `BorrowerMoreInfo` lists the labels one per line;
  - a 1,000-char note is capped;
  - `TellerReady` flattens newlines in the applicant name.

## Do not
- Touch files outside the `files` list. No new dependencies (no Anthropic or Telegram SDKs).
- Resize or re-encode images (D5 divergence), or change the prompt text.
- Log or return the API key or a bot token anywhere.
- Create or switch branches, commit, or push.

## Done when
```bash
(cd ruribot-hermes/mcp-server && test -z "$(gofmt -l .)")
(cd ruribot-hermes/mcp-server && go vet ./...)
(cd ruribot-hermes/mcp-server && go test ./internal/reader/ ./internal/notify/ -v)
(cd ruribot-hermes/mcp-server && TEST_DATABASE_URL='postgres://postgres:test@localhost:55432/postgres?sslmode=disable' go test ./...)
(cd ruribot-hermes/mcp-server && go list -f '{{join .Imports "\n"}}' ./internal/reader ./internal/notify | grep '\.' || true)   # prints nothing (direct imports are stdlib or ruribot/…)
```
