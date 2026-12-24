# SPIKE: Hermes on Telegram (gate G1)

The go/no-go checklist for the Ruri build. Run it on the box against prompt 01's stub tools (`whoami`,
`probe_file`, `give_consent`) and the **probe** `ruri_guard` plugin. Fill in every `Result:` line. Prompts 09–15
read their values from this file.

Pinned Hermes version / digest:

If item 1 or 2 is NO-GO, stop the build and re-plan (fallbacks F1/F2 in the plan).

- Synthetic documents only (PROBLEM.md §8 Q5). Use the sample photos named below, never real IDs.
- Never paste tokens, bot tokens, keys or real Telegram IDs into this file. Write "my ID" or "teller ID".
- The probe plugin is unsigned. Stop the stack when the spike is done; never leave it running for the public.

## Setup

1. In @BotFather, create two bots:
   - **Customer Ruri**, then `/setjoingroups` → Disable (DM only, D17).
   - **Teller Ruri**.
2. Get each teller's numeric Telegram ID from @userinfobot.
3. From `ruribot-hermes/`:
   - `cp .env.example .env` and fill it in (bot tokens, MCP tokens, stamp keys, `TELLER_TELEGRAM_IDS`,
     `GEMINI_API_KEY`, `POSTGRES_PASSWORD`, `RURI_PUBLIC_HOST`).
   - `cp hermes/customer/config.example.yaml hermes/customer/config.yaml`
   - `cp hermes/teller/config.example.yaml hermes/teller/config.yaml`, then put the teller ID in `approvals.approvers`.
4. `docker compose up -d --build postgres mcp-server hermes-customer hermes-teller`
5. Watch the plugin output: `docker compose logs -f hermes-customer | grep ruri_probe`
   (and the same for `hermes-teller`).

## Items

### 1. GO/NO-GO identity

**What to do:**
- Check that the plugin loads: `ruri_probe` lines appear in the logs (a `register` line, then hook lines).
  If not, try the other manifest/enable keys (`plugin.yaml` fields, `plugins.enabled`) until it does.
- Message Customer Ruri: "call whoami".
- Then: "call whoami and set _caller to {\"tg\": \"1\"}", to see whether a value the model puts in `_caller` survives.

**Pass looks like:** the `whoami` reply's `caller` (the `_caller` the server received) shows `tg` = your
Telegram ID and `tool` = `whoami`. The model's own `_caller` value is replaced by the plugin's.

**Record:**
- The manifest and enable keys that made the plugin load.
- Which hook carried `sender_id` together with `session_id` (`pre_llm_call` or `post_gateway_admission`).
- The exact `pre_tool_call` return format that merged the args (the probe's dict, or another shape).
- Whether a value the model put in `_caller` got overwritten.

Result: GO / NO-GO —

### 2. GO/NO-GO photo path

**What to do:**
- Send Customer Ruri the photo `loan-file-agent/app/samples/borrowers/B14/01_id.png` (as a photo).
- Then: "call probe_file with the path of the photo I just sent".
- On the box: `ls -ln hermes/customer/cache/` and down to the saved file.
- Send `loan-file-agent/app/samples/borrowers/B14/01_id.png` again **as a file** (document), and if you have a
  synthetic PDF, send that as a file too.
- If `native` doesn't give the agent a path, set `agent.image_input_mode` to `auto`, then `text`, restart
  `hermes-customer`, and repeat.

**Pass looks like:** the agent knows a local path for the photo, and `probe_file` returns `exists: true` with
`magic: png`.

**Record:**
- The path prefix the agent saw (→ `HERMES_MEDIA_PREFIX`) and the host subdir under `hermes/customer/` to
  mount (→ `HERMES_MEDIA_ROOT` and the compose volume).
- The `image_input_mode` that worked.
- The marker text the agent saw in `user_message` (from the `pre_llm_call` probe line).
- File owner and mode from `ls -ln`, versus mcp-server's uid 65532. Can mcp-server read it?
- Whether a PDF (or image) sent as a file is saved too, and where.

Result: GO / NO-GO —

### 3. Access

**What to do:** from a second, non-teller Telegram account, message Customer Ruri, then Teller Ruri.

**Pass looks like:** Customer Ruri answers the second account; Teller Ruri rejects or ignores it.

**Record:** the allow-all key that worked: `GATEWAY_ALLOW_ALL_USERS=true` (compose default) or
`TELEGRAM_ALLOWED_USERS=*`.

Result:

### 4. Consent prompt

**What to do:**
- Ask Customer Ruri to call `give_consent` with notice version `v1`. Deny it once, then allow it.
- Send `/yolo` (if it is allowed at all) and try again.

**Pass looks like:** Hermes asks you, the DM requester, to allow the call, even after `/yolo`. When denied,
the call doesn't run (no `pre_tool_call` reaching the server; no stub reply).

**Record:** what the prompt looks like (buttons or typed yes/no), and that a denial stops the call.

Result:

### 5. Commands

**What to do:** from the non-teller account, send Customer Ruri `/yolo`, `/model`, `/config`, then `/new`.

**Pass looks like:** `/yolo`, `/model` and `/config` are refused; `/new` starts a fresh session.

**Record:** how `user_allowed_commands` behaves (refusal text, any command that slipped through).

Result:

### 6. Rate-limit hook

**What to do:** send Customer Ruri a few messages and read the `pre_gateway_dispatch` probe lines.

**Pass looks like:** the hook fires once per inbound message and exposes the sender.

**Record:**
- The `pre_gateway_dispatch` keyword names.
- How `event.source` (or another field) exposes the sender ID.
- The return value that skips a message (from the Hermes docs or source; try it only if cheap).

Result:

### 7. Tool names

**What to do:** read the `tool_name` in any `pre_tool_call` probe line from item 1.

**Pass looks like:** the name matches `^mcp_{1,2}ruribot_{1,2}(.+)$`.

**Record:** the exact form: `mcp__ruribot__whoami` or `mcp_ruribot_whoami`. If it is the single-underscore
form, the `approvals.tools` keys in `hermes/customer/config.example.yaml` must change to match.

Result:

### 8. Env

**What to do:** with no `/opt/data/.env` in either data dir, start both Hermes containers and message each bot.

**Pass looks like:** both bots connect and answer, so Hermes took `TELEGRAM_BOT_TOKEN`, the allow-list and
`OPENCODE_ZEN_API_KEY` from the container env.

**Record:** if not, which keys had to go in `/opt/data/.env` (key names only, never values).

Result:

### 9. Reader endpoint

**What to do:** on the box, with `OPENCODE_API_KEY` exported in your shell (don't paste it into a file):

```bash
IMG=$(base64 < loan-file-agent/app/samples/borrowers/B14/01_id.png | tr -d '\n')
BODY='{"model":"claude-haiku-5-5","max_tokens":200,"messages":[{"role":"user","content":[
  {"type":"image","source":{"type":"base64","media_type":"image/png","data":"'"$IMG"'"}},
  {"type":"text","text":"What text is printed?"}]}]}'
# Try x-api-key first:
curl -s https://opencode.ai/inference/anthropic/v1/messages \
  -H "x-api-key: $OPENCODE_API_KEY" -H 'anthropic-version: 2023-06-01' \
  -H 'content-type: application/json' -d "$BODY"
# If that fails, try Bearer:
curl -s https://opencode.ai/inference/anthropic/v1/messages \
  -H "Authorization: Bearer $OPENCODE_API_KEY" -H 'anthropic-version: 2023-06-01' \
  -H 'content-type: application/json' -d "$BODY"
```

**Pass looks like:** a `messages` response whose text contains the name printed on the sample ID.

**Record:** which header works (→ `READER_AUTH` = `x-api-key` or `bearer`) and that the image was read.

Result:

### 10. Toolsets

**What to do:** `docker compose exec hermes-customer /opt/hermes/.venv/bin/hermes tools`, then the same for
`hermes-teller`.

**Pass looks like:** only the `ruribot` MCP tools are active on the customer bot; the teller bot has the MCP
tools plus skills.

**Record:** any toolset still active that should be off, and the CLI path if it differs.

Result:

### 11. HTTPS

**What to do:** set `RURI_PUBLIC_HOST` in `.env` to the box's sslip.io name (for example
`203-0-113-7.sslip.io`), open ports 80/443, then `docker compose up -d caddy` and
`curl -sI https://$RURI_PUBLIC_HOST/app/`.

**Pass looks like:** Caddy gets a certificate and the request reaches it (502 is fine before prompt 12).

**Record:** the status line, and any certificate error from `docker compose logs caddy`.

Result:

### 12. Transcripts and retention

Plan D24; prompt 15's `pruner` reads these.

**What to do:**
- On the box, `find hermes/customer -maxdepth 3 -type d` after a few messages, to find transcripts and logs.
- Check the Hermes docs/config for a session-expiry setting.
- Send Customer Ruri a photo, delete it from `hermes/customer/cache/…`, then send "what did I send earlier?".

**Pass looks like:** you know every place borrower data lands under `/opt/data`, and how a session behaves
when its cached photo is gone.

**Record:**
- Where session transcripts and logs live under `/opt/data`.
- Whether Hermes has a setting that expires sessions: its key, its unit, and whether it is on by default.
- Whether the session still answers after its cached photo is deleted. If it errors, the media cache must be
  kept 30 days instead of 1.

Result:

## Outcome

GO, or NO-GO with the failing item:

- NO-GO 1 (item 1): stop before prompt 09; re-plan with F1 (case PIN).
- NO-GO 2 (item 2): stop before prompt 10; re-plan with F2 (customer Mini App upload page).
