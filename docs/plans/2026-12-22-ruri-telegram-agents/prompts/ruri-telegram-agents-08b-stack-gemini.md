---
type: prompt
plan: "[[2026-12-22-ruri-telegram-agents]]"
id: "08b"
unit:
status: todo
model: haiku
effort: low
depends_on: ["08a"]
parallel_group: B2
files:
  create: []
  modify:
    - ruribot-hermes/docker-compose.yml
    - ruribot-hermes/.env.example
    - ruribot-hermes/SPIKE.md
  delete: []
---
# 08b · Stack env and SPIKE for Gemini

## Task
Switch the compose env and `.env.example` from OpenCode to Gemini, and rewrite SPIKE items 8 and 9 and add item 13,
so the user's G1 spike checks Gemini instead of OpenCode. Text and key changes only; the exact text is below.

## Context
- Repo root: `git rev-parse --show-toplevel`. Branch `ruri-bot-proto`. Plan:
  `docs/plans/2026-12-22-ruri-telegram-agents/2026-12-22-ruri-telegram-agents.md` (S2, D21, D25).
- One key, `GEMINI_API_KEY`, under the same name in `mcp-server`, `hermes-customer` and `hermes-teller`.
  `READER_AUTH` is removed everywhere.
- Never put a real key or token in any file.

### `ruribot-hermes/docker-compose.yml`
- `mcp-server.environment`:
  - `OPENCODE_API_KEY: ${OPENCODE_API_KEY:-}` → `GEMINI_API_KEY: ${GEMINI_API_KEY:-}`
  - `READER_MODEL: ${READER_MODEL:-claude-haiku-5-5}` → `READER_MODEL: ${READER_MODEL:-gemini-3.5-flash-lite}`
  - `READER_BASE_URL: ${READER_BASE_URL:-https://opencode.ai/inference/anthropic}` → `READER_BASE_URL: ${READER_BASE_URL:-https://generativelanguage.googleapis.com/v1beta}`
  - delete the `READER_AUTH: …` line.
- `hermes-customer.environment` and `hermes-teller.environment`: `OPENCODE_ZEN_API_KEY: ${OPENCODE_API_KEY:-}` →
  `GEMINI_API_KEY: ${GEMINI_API_KEY:-}`.
- Change nothing else.

### `ruribot-hermes/.env.example`
Replace the block from `# --- OpenCode / document reader ---` through the `READER_AUTH=` line with:
```
# --- Gemini / document reader (plan D21, D25) ---
# Gemini API key from a Google Cloud project WITH BILLING ENABLED (paid tier). Never use an
# unpaid-tier key: Google may use those prompts to improve its products. The reader in
# mcp-server and both Hermes agents use it.
GEMINI_API_KEY=
# live, or fixture (tests and smoke only).
READER_MODE=live
# Reader model (default gemini-3.5-flash-lite).
READER_MODEL=
# Reader endpoint (default https://generativelanguage.googleapis.com/v1beta).
READER_BASE_URL=
```
Keep the `READER_FIXTURES` lines that follow, and everything else.

### `ruribot-hermes/SPIKE.md`
- **Item 8 (Env):** replace `OPENCODE_ZEN_API_KEY` with `GEMINI_API_KEY`.
- **Item 9:** replace the whole item (heading through its `Result:` line) with:
  ````markdown
  ### 9. Reader endpoint (Gemini)

  **What to do:** on the box, with `GEMINI_API_KEY` exported in your shell (don't paste it into a file):

  ```bash
  IMG=$(base64 < loan-file-agent/app/samples/borrowers/B14/01_id.png | tr -d '\n')
  BODY='{"contents":[{"role":"user","parts":[
    {"inlineData":{"mimeType":"image/png","data":"'"$IMG"'"}},
    {"text":"What name and dates are printed? Reply in one line."}]}],
    "generationConfig":{"maxOutputTokens":400},"store":false}'
  curl -s https://generativelanguage.googleapis.com/v1beta/models/gemini-3.5-flash-lite:generateContent \
    -H "x-goog-api-key: $GEMINI_API_KEY" -H 'content-type: application/json' -d "$BODY"
  ```

  **Pass looks like:** a response whose `candidates[0].finishReason` is `STOP` and whose text contains the name
  printed on the sample ID.

  **Record:**
  - That `x-goog-api-key` worked (no `?key=` in the URL).
  - Whether `"store":false` was accepted. If the API rejects the field, remove it from `BODY`, retry, and write
    "store rejected" (the reader then drops it, and logging is turned off in AI Studio instead; plan D25).
  - The `finishReason`. `SPII`, `SAFETY` or a `promptFeedback.blockReason` means Google blocked the ID photo:
    write it down; the CTO decides before prompt 09.
  - That the key's project shows the **Paid** tier in AI Studio (plan D25).

  Result:
  ````
- **New item 13**, after item 12 and before `## Outcome`:
  ```markdown
  ### 13. GO/NO-GO Gemini in Hermes

  Plan D21; prompts 09 and 14 read this.

  **What to do:**
  - `docker compose logs hermes-customer | grep -iE 'gemini|google|provider'` after start-up.
  - Message Customer Ruri in Tagalog: "Magandang araw, gusto kong mag-apply ng pautang." Then "call whoami".
  - Message Customer Ruri: "call give_consent" and check that the approval prompt appears (item 4).
  - Message Teller Ruri: "call whoami".

  **Pass looks like:** both bots answer on `gemini-3.5-flash-lite`; the Tagalog reply is natural; `whoami` is
  called with no tool-schema error; the consent prompt appears.

  **Record:**
  - Whether the `gemini` provider loaded with `plugins.enabled: [ruri_guard]`, or `google` had to be added to that
    list, or `hermes plugins install google` was needed (it must be bundled in the pinned image: the egress proxy
    will block installs).
  - Whether the key was read as `GEMINI_API_KEY` from the container env.
  - Tagalog quality (ok / weak, one line) and any tool-call errors.

  Result: GO / NO-GO —
  ```
- **`## Outcome`:** add a third bullet after NO-GO 2:
  `- NO-GO 3 (item 13): stop before prompt 09; re-plan the model with the CTO (a larger Gemini model is a config change).`
- Leave every other item, and any `Result:` the user already filled in, unchanged.

## Do not
- Touch files outside the `files` list. Change any other compose service, key, volume or port.
- Put real keys, tokens or Telegram IDs in any file.
- Create or switch branches, commit, or push.

## Done when
```bash
cd "$(git rev-parse --show-toplevel)"
docker compose -f ruribot-hermes/docker-compose.yml config -q
! grep -niE 'opencode|READER_AUTH|x-api-key|anthropic' ruribot-hermes/docker-compose.yml ruribot-hermes/.env.example ruribot-hermes/SPIKE.md
test "$(grep -c 'GEMINI_API_KEY: \${GEMINI_API_KEY:-}' ruribot-hermes/docker-compose.yml)" = 3
grep -q 'READER_MODEL:-gemini-3.5-flash-lite' ruribot-hermes/docker-compose.yml
grep -q '^GEMINI_API_KEY=$' ruribot-hermes/.env.example
grep -q '^### 13. GO/NO-GO Gemini in Hermes' ruribot-hermes/SPIKE.md && grep -q 'NO-GO 3 (item 13)' ruribot-hermes/SPIKE.md
test "$(grep -c '^Result:' ruribot-hermes/SPIKE.md)" = 13
```
