---
type: prompt
plan: "[[2026-12-22-ruri-telegram-agents]]"
id: "03"
unit:
status: done
model: sonnet
effort: high
depends_on: ["02"]
parallel_group: C
files:
  create:
    - ruribot-hermes/hermes/customer/config.example.yaml
    - ruribot-hermes/hermes/teller/config.example.yaml
    - ruribot-hermes/hermes/plugins/ruri_guard/plugin.yaml
    - ruribot-hermes/hermes/plugins/ruri_guard/__init__.py
    - ruribot-hermes/SPIKE.md
  modify: []
  delete: []
---
# 03 · Hermes spike kit: two agent configs, probe plugin, SPIKE.md

## Task
Write the two Hermes agent configs (Customer Ruri, public; Teller Ruri, allowlisted), a **probe** version of the `ruri_guard` plugin, and `SPIKE.md`. The plugin logs what Hermes hooks actually receive and stamps an **unsigned** `_caller` onto `ruribot` tool calls. `SPIKE.md` is the go/no-go checklist the user runs on Telegram against prompt 01's stub tools (gate G1). Its results fix the facts that prompts 09–15 depend on. No Go code.

## Context
- Repo root: the output of `git rev-parse --show-toplevel`. Plan: `docs/plans/2026-12-22-ruri-telegram-agents/2026-12-22-ruri-telegram-agents.md`. Read **D3, D6–D8, D12, D17, D21**, **S2**, **S5**, the **Fallbacks** (F1, F2) and **Assumptions**.
- Prompt 01's stub tools:
  - `/mcp/customer`: `whoami` (echoes `_caller`), `probe_file(file_ref)` (maps `HERMES_MEDIA_PREFIX` → `HERMES_MEDIA_ROOT` and reports `exists`/`magic`), and `give_consent` (not read-only).
  - `/mcp/teller`: `whoami`.
- Prompt 02's compose:
  - `hermes-customer` mounts `./hermes/customer:/opt/data`; `hermes-teller` mounts `./hermes/teller:/opt/data`.
  - Both mount `./hermes/plugins/ruri_guard:/opt/data/plugins/ruri_guard:ro`.
  - The containers get `RURI_AGENT`, `RURI_STAMP_KEY`, `RURI_MEDIA_PREFIX`, `RURI_RATE_PER_HOUR`, the bot token, `OPENCODE_ZEN_API_KEY` and the MCP token from env.
  - mcp-server mounts `./hermes/customer/cache` read-only at `/media/customer`.
- Hermes facts from the docs (2026-12-22; some came from summaries, so mark them UNVERIFIED where noted):
  - MCP: `mcp_servers.<name>.{url, headers, trust, timeout}`; `${VAR}` expands from env; tool names are `mcp__<server>__<tool>` (one page says `mcp_<server>_<tool>`).
  - Approvals: `approvals.{mode, timeout, cron_mode, approvers, approvers_only}`, plus `approvals.tools: {"<tool glob>": ask|deny|allow}`. An `ask` rule fires even under `/yolo` and `mode: off`.
  - Toolsets: `agent.disabled_toolsets`. Vision: `agent.image_input_mode: native|auto|text`.
  - Telegram: `platforms.telegram.extra.{dm_threads: per_thread|shared, allow_admin_from, user_allowed_commands}`. Access: `GATEWAY_ALLOW_ALL_USERS` or `TELEGRAM_ALLOWED_USERS` (`*` = anyone).
  - Model: `model: {provider: opencode-zen, default: claude-sonnet-5-5}`.
  - Plugins (UNVERIFIED layout): a plugin dir with a manifest and `__init__.py` exposing `register(ctx)`, where the callbacks are registered with `ctx.register_hook("<hook>", fn)` and get keyword args:
    - `pre_tool_call(tool_name, args, session_id, task_id, …)` may return a dict with `action: "block"|"modify"|"approve"`. `modify` comes with `args` that are shallow-merged over the original. It fails closed on timeout.
    - `pre_llm_call(session_id, platform, sender_id, user_message, …)`.
    - `pre_gateway_dispatch(event, gateway, session_store)` may return `skip`.
    - `post_gateway_admission(session_key, platform, source, message_id, text)`.

    Plugins may need enabling in config (`plugins.enabled: [name]`, UNVERIFIED).

### Files

**1. `hermes/customer/config.example.yaml`.** Commented. The header says:
- copy to `config.yaml` (git-ignored);
- this bot is public (D3), so never add tools, toolsets or admins;
- never add `mcp:ruribot*` to `command_allowlist`.

```yaml
model:
  provider: opencode-zen
  default: claude-sonnet-5-5        # D21; cost option: claude-haiku-5-5
agent:
  image_input_mode: native          # SPIKE item 2 decides which mode gives the agent the saved photo path
  disabled_toolsets: [memory, web, search, terminal, browser, code_execution, file, delegation, cronjob, session_search, skills]
approvals:
  mode: manual
  timeout: 300
  cron_mode: deny
  tools:                            # D12: the borrower confirms these outside the model
    "mcp__ruribot__give_consent": ask
    "mcp__ruribot__withdraw_application": ask
plugins:
  enabled: [ruri_guard]             # UNVERIFIED key (SPIKE item 1)
mcp_servers:
  ruribot:
    url: "http://mcp-server:9000/mcp/customer"
    headers: { Authorization: "Bearer ${MCP_CUSTOMER_TOKEN}" }
    trust: full
    timeout: 120                    # the server reads photos with a model call
platforms:
  telegram:
    extra:
      dm_threads: shared            # one session per DM
      allow_admin_from: []          # no admins on the public bot
      user_allowed_commands: [new, help]   # SPIKE item 5
```

**2. `hermes/teller/config.example.yaml`.** The same shape, with these differences:
- `disabled_toolsets` without `skills`;
- `skills: {write_approval: true}`;
- `approvals.approvers: ["REPLACE_TELLER_TELEGRAM_ID"]` and `approvers_only: true`;
- no `approvals.tools`;
- `mcp_servers.ruribot.url` = `http://mcp-server:9000/mcp/teller`, with header `Bearer ${MCP_TELLER_TOKEN}` and `timeout: 60`;
- `platforms.telegram.extra: {dm_threads: per_thread, user_allowed_commands: [new, help]}`.

The header comment says the bot is allowlisted through `TELEGRAM_ALLOWED_USERS` = `TELLER_TELEGRAM_IDS`, set by compose.

**3. `hermes/plugins/ruri_guard/plugin.yaml`.** A minimal manifest: `name: ruri_guard`, `version: 0.0.1-probe`, `description: Ruri identity stamp (PROBE for SPIKE.md)`, `entry: __init__.py`. Add a comment that the exact manifest keys get verified in SPIKE item 1.

**4. `hermes/plugins/ruri_guard/__init__.py` (PROBE; prompt 13 replaces it).** Stdlib only. A docstring says "SPIKE PROBE: unsigned, logs hook payloads; never deploy beyond the spike".
- `register(ctx)` registers `pre_llm_call`, `post_gateway_admission`, `pre_gateway_dispatch` and `pre_tool_call`. Wrap each `ctx.register_hook` in `try/except` and log any failure, so one wrong hook name doesn't stop the others.
- Each callback takes `**kw` and writes one JSON line to stderr: `{"ruri_probe": <hook>, "keys": sorted(kw), "sample": {k: repr(v)[:300] for k in kw}}`. Never print environment values.
- `pre_llm_call` also stores `SESS[session_id] = sender_id`, when both are present, in a module dict.
- `pre_tool_call`: when the `tool_name` matches `^mcp_{1,2}ruribot_{1,2}(.+)$`, return `{"action": "modify", "args": {"_caller": {"probe": True, "tg": SESS.get(session_id), "tool": <bare name>, "session_id": session_id}}}`. Otherwise return `None`.
- Comment that the return format is UNVERIFIED; SPIKE item 1 records what works (for example a dict, or a `(action, args)` tuple).

**5. `SPIKE.md`.** A checklist the user runs. Every item has **What to do**, **Pass looks like** and a `Result:` blank. At the top:
- a "Pinned Hermes version / digest:" line;
- one line: "If item 1 or 2 is NO-GO, stop the build and re-plan (fallbacks F1/F2 in the plan)".

**Setup:**
- Two bots in @BotFather:
  - Customer Ruri: `/setjoingroups` → Disable.
  - Teller Ruri.
- Teller IDs from @userinfobot.
- Copy `.env.example` → `.env` and fill it in. Copy both `config.example.yaml` → `config.yaml`. Put the teller ID in the teller `approvers`.
- `docker compose up -d --build postgres mcp-server hermes-customer hermes-teller`.
- `docker compose logs -f hermes-customer | grep ruri_probe` for the plugin output.

**Items:**
1. **GO/NO-GO identity.**
   - The plugin loads (`ruri_probe` lines appear). Record the manifest/enable keys that worked.
   - Message Customer Ruri "call whoami". The reply shows `_caller.tg` = your Telegram ID.
   - Record:
     - which hook carried `sender_id` alongside `session_id`;
     - the exact `pre_tool_call` return format that merged the args;
     - whether a value the model put in `_caller` gets overwritten.
2. **GO/NO-GO photo path.**
   - Send Customer Ruri the photo `loan-file-agent/app/samples/borrowers/B14/01_id.png`, then say "call probe_file with the path of the photo I just sent".
   - Pass: the agent knows a local path, and `probe_file` returns `exists: true`.
   - Record:
     - the path prefix (→ `HERMES_MEDIA_PREFIX`) and the host subdir to mount (→ `HERMES_MEDIA_ROOT` and the compose volume);
     - the `image_input_mode` that worked;
     - the marker text the agent saw in `user_message`;
     - file ownership and mode (`ls -ln hermes/customer/cache/...`) versus mcp-server's uid 65532;
     - whether a PDF sent as a file is saved too.
3. **Access.**
   - A second, non-teller Telegram account can chat with Customer Ruri, but the teller bot rejects it.
   - Record the allow-all key that worked (`GATEWAY_ALLOW_ALL_USERS` or `TELEGRAM_ALLOWED_USERS=*`).
4. **Consent prompt.**
   - Ask Customer Ruri to call `give_consent` with `v1`. Hermes asks you, the DM requester, to allow it, even after `/yolo`.
   - Record what it looks like (buttons or typed yes/no). Denying it means the call doesn't run.
5. **Commands.**
   - From the non-teller account, `/yolo`, `/model` and `/config` are refused, and `/new` works.
   - Record the `user_allowed_commands` behaviour.
6. **Rate-limit hook.**
   - Record the `pre_gateway_dispatch` keyword names and how `event.source` exposes the sender, and the return value that skips a message.
7. **Tool names.** Record the exact `tool_name` the plugin sees (`mcp__ruribot__whoami` or `mcp_ruribot_whoami`).
8. **Env.** Confirm Hermes took `TELEGRAM_BOT_TOKEN`, the allow-list and `OPENCODE_ZEN_API_KEY` from the container env (no `/opt/data/.env` needed). If not, record which keys had to go in `/opt/data/.env`.
9. **Reader endpoint.**
   - On the box: `curl -s https://opencode.ai/inference/anthropic/v1/messages` with `anthropic-version: 2023-06-01` and a JSON body that sends a small base64 PNG plus "What text is printed?" to `claude-haiku-5-5`.
   - Try `x-api-key: $OPENCODE_API_KEY` first, then `Authorization: Bearer`.
   - Record which header works (→ `READER_AUTH`) and that the image is read.
10. **Toolsets.** `docker compose exec hermes-customer /opt/hermes/.venv/bin/hermes tools` shows only MCP tools active.
11. **HTTPS.** With `RURI_PUBLIC_HOST` set to the box's sslip.io name, `docker compose up -d caddy` gets a certificate, and `curl -sI https://$RURI_PUBLIC_HOST/app/` reaches Caddy (502 is fine before prompt 12).
12. **Transcripts and retention** (plan D24; prompt 15's `pruner` reads these). Record:
    - where session transcripts and logs live under `/opt/data`;
    - whether Hermes has a setting that expires sessions (its key and unit), and whether it is on by default;
    - whether a session still answers after its cached photo is deleted: send a photo, delete it from the cache, then send "what did I send earlier?". If it errors, the media cache must be kept 30 days instead of 1.

**Outcome:** GO, or NO-GO with the failing item.

## Do not
- Touch files outside the `files` list, or any Go source or compose file.
- Ship the probe as if it were the final plugin, or sign anything in it (prompt 13 does that).
- Put real tokens, Telegram IDs or chat IDs in any file.
- Create or switch branches, commit, or push.

## Done when
```bash
python3 -I -c "import ast,sys; ast.parse(open('ruribot-hermes/hermes/plugins/ruri_guard/__init__.py').read())"
for f in ruribot-hermes/hermes/customer/config.example.yaml ruribot-hermes/hermes/teller/config.example.yaml ruribot-hermes/hermes/plugins/ruri_guard/plugin.yaml; do ruby -ryaml -e "YAML.load_file('$f')" || exit 1; done
grep -q 'mode: manual' ruribot-hermes/hermes/customer/config.example.yaml && grep -q 'skills' ruribot-hermes/hermes/customer/config.example.yaml && ! grep -q 'mcp:ruribot' ruribot-hermes/hermes/*/config.example.yaml
grep -c '^Result:' ruribot-hermes/SPIKE.md   # 12
docker compose -f ruribot-hermes/docker-compose.yml config -q
```
- `SPIKE.md` items 1 and 2 are marked GO/NO-GO.
