---
type: prompt
plan: "[[2026-12-22-ruri-telegram-agents]]"
id: "08a"
unit:
status: todo
model: sonnet
effort: high
depends_on: ["08"]
parallel_group: H2
files:
  create: []
  modify:
    - ruribot-hermes/mcp-server/internal/reader/reader.go
    - ruribot-hermes/mcp-server/internal/reader/reader_test.go
  delete: []
---
# 08a · Gemini reader client

## Task
Replace the Anthropic-Messages client in `internal/reader` (`openCode`, `NewOpenCode`) with a Gemini
`generateContent` client, `NewGemini`, and rewrite its tests. Everything else in the package stays byte for byte:
`Prompt`, `PromptSHA256`, `Sniff`, `Result`, `Reader`, `illegible`, `parseJSON`, the fixture reader.

## Context
- Repo root: `git rev-parse --show-toplevel`. Branch `ruri-bot-proto`; local delivery. Plan:
  `docs/plans/2026-12-22-ruri-telegram-agents/2026-12-22-ruri-telegram-agents.md`. **S13 is the contract**; also read
  D5, D21 and D25. Go 1.27, stdlib only (D20): no new dependency, no `go.mod` change.
- Why: the project no longer uses OpenCode; the reader now uses Gemini `gemini-3.5-flash-lite` (D21).
- Current file: `ruribot-hermes/mcp-server/internal/reader/reader.go`.
  - Lines 90–200 hold `openCode`, `NewOpenCode`, `messagesResponse`, `(*openCode).Read` and `(*openCode).redact`.
    Replace these with the Gemini versions. Keep the existing structure: build the body, POST, the
    `*url.Error` unwrapping on transport errors (`errors.As(err, &ue)` → `ue.Err`), the 8 MiB `io.LimitReader`,
    the 200-byte redacted snippet on non-2xx, and `redact`.
  - Update the package comment (lines 1–8): "over the Gemini generateContent API (plan S13, D5, D21)". Keep the
    divergence paragraph and add one line: "The reader model is Gemini, not the reference's Claude CASE_MODEL."
- **`NewGemini(baseURL, apiKey, model string, hc *http.Client) Reader`.** `hc == nil` → `http.DefaultClient`.
  URL = `strings.TrimRight(baseURL, "/") + "/models/" + url.PathEscape(model) + ":generateContent"`.
- **Request:** `POST`, headers `content-type: application/json` and `x-goog-api-key: <apiKey>`. **Never** put the
  key in the URL (`?key=`): a URL can reach a log or an error. Body, exactly these keys:
  ```json
  {"contents":[{"role":"user","parts":[
      {"inlineData":{"mimeType":"<mediaType>","data":"<std base64>"}},
      {"text":"<Prompt>"}]}],
   "generationConfig":{"maxOutputTokens":16000},
   "store":false}
  ```
  `mediaType == ""` → `Sniff(data)` (as today). PDFs use the same `inlineData` part with `application/pdf`. Add no
  `thinkingConfig`, `temperature`, `responseMimeType`, `safetySettings` or `systemInstruction`.
- **Response** (decode into a small struct):
  ```go
  type generateResponse struct {
      Candidates []struct {
          Content struct{ Parts []struct{ Text string `json:"text"`; Thought bool `json:"thought"` } `json:"parts"` } `json:"content"`
          FinishReason string `json:"finishReason"`
      } `json:"candidates"`
      PromptFeedback struct{ BlockReason string `json:"blockReason"` } `json:"promptFeedback"`
      UsageMetadata struct{ PromptTokenCount, CandidatesTokenCount, ThoughtsTokenCount int } `json:"usageMetadata"`
  }
  ```
  (Tag the usage fields `promptTokenCount`, `candidatesTokenCount`, `thoughtsTokenCount`.) Then, in order:
  1. Non-2xx or transport error → `error`, as today. The message never contains the key.
  2. Body not valid JSON → `Raw = illegible("could not read file (ValueError)")`, nil error.
  3. Set `Model`, `PromptSHA256`, `InputTokens = PromptTokenCount`, `OutputTokens = CandidatesTokenCount + ThoughtsTokenCount`.
  4. No candidates and `BlockReason != ""` → `illegible("reader stopped early (blocked: " + lower(BlockReason) + "); check this document by hand")`.
  5. No candidates otherwise → `illegible("could not read file (ValueError)")`.
  6. `FinishReason` of `Candidates[0]` not `""` and not `"STOP"` → `illegible("reader stopped early (" + lower(reason) + "); check this document by hand")`, e.g. `(max_tokens)`, `(safety)`, `(spii)`.
  7. Otherwise concatenate `Text` of `Candidates[0].Content.Parts` where `!Thought`, then `parseJSON`. A failure →
     `illegible("could not read file (ValueError)")`.
- **Tests** (`reader_test.go`): keep `TestPromptMatchesGolden`, `TestSniff`, `TestFixtureReader` and `testKey`
  unchanged. Change `captured`/`fake` to record `r.URL.Path`, `r.URL.RawQuery`, the `x-goog-api-key` header and the
  decoded body. Replace `msgReply` with `genReply(finish, text string) string` that builds a `generateResponse`-shaped
  body with `usageMetadata` `{promptTokenCount: 11, candidatesTokenCount: 5, thoughtsTokenCount: 2}`. Replace the five
  `TestOpenCode*` tests with:
  1. `TestGeminiRequestShape`: model `gemini-3.5-flash-lite`, base `srv.URL + "/v1beta/"` → path
     `/v1beta/models/gemini-3.5-flash-lite:generateContent`; `RawQuery == ""`; header equals `testKey`; body has
     exactly the keys `contents`, `generationConfig`, `store`; `store == false`; `maxOutputTokens == 16000`; parts
     are `[inlineData{mimeType:"image/png", data: base64(png)}, {text: Prompt}]`; `Raw` parsed from a reply text
     wrapped in a ```` ```json ```` fence; `Model`, `PromptSHA256`, `InputTokens == 11`, `OutputTokens == 7`.
  2. `TestGeminiPDF`: a `%PDF` input → `inlineData.mimeType == "application/pdf"`.
  3. `TestGeminiThoughtPartsSkipped`: parts `[{thought:true, text:"{\"doc_type\":\"bogus\"}"}, {text:"{\"doc_type\":\"other\"}"}]` → `Raw["doc_type"] == "other"`.
  4. `TestGeminiUnusableReplies` (table): `MAX_TOKENS` → note `reader stopped early (max_tokens); check this document by hand`;
     `SAFETY` → `(safety)`; `SPII` → `(spii)`; `{"promptFeedback":{"blockReason":"PROHIBITED_CONTENT"}}` →
     `(blocked: prohibited_content)`; `{}` → `could not read file (ValueError)`; `STOP` with text "no json here" →
     ValueError note; a non-JSON body with status 200 → ValueError note. Each with `legible == false`,
     `doc_type == "other"`, nil error.
  5. `TestGeminiHTTPErrorHasNoKey`: status 429 with a body that echoes `testKey` → error, message lacks `testKey`.
  6. `TestGeminiTransportErrorHasNoKeyOrURL`: an unreachable URL (copy the current test's approach) → error lacking
     the key and the URL.
- No caller outside the package uses `NewOpenCode` yet (P09 wires the reader later, from S13). Check:
  `grep -rn 'NewOpenCode' ruribot-hermes` must show only the two files you edit, before you start.

## Do not
- Touch files outside the `files` list. Change `Prompt`, `Sniff`, `parseJSON`, the fixture reader or the `Reader`
  interface. Add dependencies.
- Keep a `NewOpenCode` alias or any OpenCode/Anthropic code path.
- Log or return the API key anywhere.
- Create or switch branches, commit, or push.

## Done when
```bash
(cd ruribot-hermes/mcp-server && test -z "$(gofmt -l .)")
(cd ruribot-hermes/mcp-server && go vet ./...)
(cd ruribot-hermes/mcp-server && go test ./internal/reader/ -v -count=1)     # TestGemini* and the kept tests pass
(cd ruribot-hermes/mcp-server && TEST_DATABASE_URL='postgres://postgres:test@localhost:55432/postgres?sslmode=disable' go test ./...)
! grep -rniE 'opencode|anthropic|x-api-key|NewOpenCode' ruribot-hermes/mcp-server/internal/reader
(cd ruribot-hermes/mcp-server && go list -f '{{join .Imports "\n"}}' ./internal/reader | grep '\.' || true)   # prints nothing
(cd ruribot-hermes/mcp-server && test -z "$(go mod tidy -diff 2>&1)")   # no module change
```
- `Prompt` is unchanged: `TestPromptMatchesGolden` passes.
