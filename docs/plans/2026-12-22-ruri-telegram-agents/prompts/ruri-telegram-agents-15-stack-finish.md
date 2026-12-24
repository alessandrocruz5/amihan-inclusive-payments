---
type: prompt
plan: "[[2026-12-22-ruri-telegram-agents]]"
id: "15"
unit:
status: todo
model: sonnet
effort: medium
depends_on: ["14"]
parallel_group: O
files:
  create:
    - ruribot-hermes/proxy/squid.conf
    - ruribot-hermes/README.md
  modify:
    - ruribot-hermes/docker-compose.yml
    - ruribot-hermes/.env.example
  delete: []
---
# 15 · Stack finish: proxy, networks, README

## Task
Finish the deployable stack and its documentation:
- the squid egress allowlist and Docker networks, so the Hermes containers reach only the Gemini API and Telegram;
- the final media mount and env from the SPIKE results;
- the `pruner` service that enforces Hermes-side retention (plan D24);
- a complete `.env.example`;
- the README: setup (including both BotFather bots and the Mini App), the demo runbook, pre-demo checks, after-demo cleanup, deviations from `docs/hermes-setup.md`, and troubleshooting.

## Context
- Repo root: the output of `git rev-parse --show-toplevel`. Plan: `docs/plans/2026-12-22-ruri-telegram-agents/2026-12-22-ruri-telegram-agents.md`. Read **S1, S2**, **D2–D17**, **D24** (retention) and the Assumptions.
- Current files:
  - `ruribot-hermes/docker-compose.yml` (P02: postgres, mcp-server, hermes-customer, hermes-teller, caddy on the default network);
  - `Caddyfile`, `.env.example`, `setup-cron.sh`, `hermes/*/config.example.yaml`, `hermes/plugins/ruri_guard/`;
  - `SPIKE.md`: read it for the pinned `HERMES_TAG`, the media prefix and host subdir plus file ownership (item 2), the allow-all key (item 3), env handling (item 8), the reader check and paid tier (item 9), Gemini in Hermes (item 13), HTTPS (item 11) and the transcript location (item 12).
- Every key the Go server reads: check with `grep -rhoE 'Getenv\("[A-Z_]+"\)' ruribot-hermes/mcp-server`. The plugin reads `RURI_*` through `os.environ`.
- `docs/hermes-setup.md` §6 (Telegram steps) and §7 (verify list) are a starting point for the README. The deviations are listed below.

### Files
- **`proxy/squid.conf`:**
  ```
  http_port 3128
  acl SSL_ports port 443
  acl CONNECT method CONNECT
  acl allowed dstdomain generativelanguage.googleapis.com api.telegram.org
  ```
  Then:
  - `http_access deny CONNECT !SSL_ports`
  - `http_access allow allowed`
  - `http_access deny all`
  - `cache deny all`
  - `access_log stdio:/dev/stdout`
  - `cache_log /dev/null`
  - `pid_filename none`
  - `coredump_dir /tmp`
- **`docker-compose.yml`:**
  - Networks: `internal: {internal: true}`, `egress: {}`, `edge: {}`.
  - `postgres` → internal.
  - `proxy` → `ubuntu/squid` (pin a tag if one is easily found), mount `./proxy/squid.conf:/etc/squid/squid.conf:ro`, networks internal + egress, `restart: unless-stopped`.
  - `hermes-customer` and `hermes-teller` → **internal only**. Add `HTTP_PROXY`/`HTTPS_PROXY` = `http://proxy:3128` and `NO_PROXY=mcp-server,postgres,localhost,127.0.0.1`. `depends_on` adds proxy. Apply SPIKE item 3 (allow-all key) and item 8 (env handling).
  - `mcp-server` → internal + edge, so Caddy reaches `:8080`, with the same proxy env. Its egress goes to the Gemini API and Telegram through `HTTPS_PROXY`.
    - The media volume becomes `./hermes/customer/<SPIKE subdir>:<HERMES_MEDIA_ROOT>:ro`.
    - Defaults for `HERMES_MEDIA_PREFIX`/`HERMES_MEDIA_ROOT` come from SPIKE. There is no `READER_AUTH` (removed in 08b).
    - If SPIKE item 2 showed a uid/permission problem, add `user: "<uid>:<gid>"` or `group_add`, with a comment.
  - `caddy` → edge.
  - `pruner` (D24) → `busybox` (pin a tag), `network_mode: none`, `restart: unless-stopped`, mounting `./hermes/customer:/data/customer` and `./hermes/teller:/data/teller`. Its command loops: delete files under each agent's transcript and log dirs (SPIKE item 12) older than 30 days (`find … -type f -mtime +29 -delete`), and files under the customer media dir (SPIKE item 2) older than 1 day (`-mtime +0`; `+29` if SPIKE item 12 says cached media must stay); print `pruner: done` with no file names; `sleep 86400`. It never touches `config.yaml`, `SOUL.md`, `skills/`, `plugins/` or `.env`. If SPIKE item 12 found a Hermes session-expiry setting, add a README setup step that sets it to 30 days in both `config.yaml` files (don't edit the templates here; they belong to prompt 14).
  - Keep the volumes, healthchecks, `HERMES_TAG`, and the rule that only Caddy publishes ports.
  - A comment block gives the fallback if Hermes ignores the proxy env: add `egress` to that Hermes service's networks.
- **`.env.example`:** every S2 compose-level key, each with a one-line comment. `HERMES_TAG` is the pinned version from SPIKE if recorded, else `stable` with a "pin it" comment. `GEMINI_API_KEY` keeps 08b's paid-tier comment (D25). The four secrets carry "openssl rand -hex 32; all different".
- **`README.md`,** for the person running the pilot on one EC2 box. Sections:
  1. **What this is.**
     - Four sentences: two Telegram bots on Hermes, the Go MCP server as the policy boundary, the Mini App where tellers decide, synthetic data only.
     - A small ASCII diagram: borrower → Customer Ruri → `/mcp/customer` → case engine ← `/mcp/teller` ← Teller Ruri ← teller; the teller decides in the Mini App over HTTPS; notifications go back through the bots.
  2. **Deviations from `docs/hermes-setup.md`:** one bullet each for D2 (Mini App decisions), D5 (server reads photos), D6 (two Hermes containers), D7/D8 (plugin stamp, media mount), D10 (Telegram notices), D11 (no SMS, no field officers), D12 (consent), D21 (Gemini `gemini-3.5-flash-lite` instead of hermes-setup §2's providers), D25 (paid-tier Gemini key, `store:false`).
  3. **Setup.**
     - BotFather:
       - Customer Ruri: `/newbot`, `/setjoingroups` → Disable, `/setprivacy` → Enable;
       - Teller Ruri: `/newbot`;
       - on the teller bot, `/newapp` with the short name = `MINIAPP_SHORT_NAME` and URL `https://<RURI_PUBLIC_HOST>/app/`.
     - Teller IDs from @userinfobot.
     - DNS: `<ip-with-dashes>.sslip.io`; open ports 80/443.
     - `cp .env.example .env` and fill it in.
     - `cp hermes/customer/config.example.yaml hermes/customer/config.yaml`, and the same for teller (put the teller ID in `approvers`).
     - `docker compose up -d --build`.
     - Each teller sends `/start` to Teller Ruri once (needed for DMs and Mini App buttons).
     - `./setup-cron.sh <teller chat id>`.
     - Create the Gemini API key in a Google Cloud project **with billing enabled** (paid tier; D25), confirm AI Studio shows the project as Paid, set a Cloud Billing budget alert, and keep request logging off for the project. Put the key in `.env` as `GEMINI_API_KEY`.
  4. **Demo runbook.** Two phones: borrower and teller.
     1. Borrower: "Hi" → privacy notice → agree (confirm the prompt) → full name "Teresa Lopez".
     2. Send the B14 photos (`loan-file-agent/app/samples/borrowers/B14/*.png`) as photos → Ruri reports the gaps.
     3. Send B14-R `01_id.png` and `03_rsbsa.png` → complete → "send it" → submitted.
     4. The teller gets "New loan file ready" → Review → the app shows the file and photos → **Ask for more** (Identity, note).
     5. The borrower gets the request → sends a photo → resubmits.
     6. The teller gets the notice again → Review → **Approve** → the borrower gets the approval notice.
     7. The teller asks Teller Ruri "show me <case>" and gets the summary plus the decision history.
  5. **Pre-demo checks** (copy-paste):
     - `! grep -n 'mcp:ruribot' hermes/*/config.yaml`;
     - `grep -n 'mode: manual' hermes/*/config.yaml`;
     - `docker compose ps` healthy;
     - `docker compose logs mcp-server | grep -i 'caller could not be verified'` is empty after a test message;
     - `docker compose logs proxy | tail` shows only allowed domains;
     - `curl -sI https://$RURI_PUBLIC_HOST/app/` → 200;
     - `NOTIFY_ENABLED=true` and `READER_MODE=live` for the live demo;
     - `docker compose logs mcp-server | grep 'purge:' | tail -1` shows a run in the last 24 h, and `docker compose ps pruner` is running;
     - the Gemini key's project shows the Paid tier in AI Studio (D25);
     - the bot usernames haven't been shared publicly;
     - synthetic documents only.
  6. **Retention and after the demo:**
     - Retention (D24): the server deletes cases with no activity for 30 days, their photos and records, audit rows older than 30 days and stale consents, at startup and daily at 01:00 Manila; the `pruner` deletes Hermes transcripts and logs after 30 days and cached photos after 1 day. A failed or stopped run extends retention, so don't promise exactly 30 days. Google keeps Gemini API requests for abuse monitoring for a limited period it doesn't state; the paid tier doesn't use them to improve its products (D25).
     - `docker compose down -v`;
     - delete `hermes/customer/*` and `hermes/teller/*` runtime data (sessions, cache; paths from SPIKE item 12), keeping the templates;
     - revoke both bot tokens in BotFather; delete or rotate the Gemini API key and all four secrets;
     - encrypted EBS.
  7. **Troubleshooting:**
     - 401 in the mcp-server log → MCP token mismatch;
     - "caller could not be verified" → stamp key mismatch, or the plugin isn't loaded;
     - "that file isn't available" → media prefix/root or mount mismatch (SPIKE item 2);
     - the Mini App says "reopen the review" → `initData` older than 1 h;
     - Mini App 503 → `TELLER_BOT_TOKEN` unset;
     - no replies → proxy fallback;
     - the reader fails → `GEMINI_API_KEY`, the project's billing, or a Gemini quota (429); a document marked "reader stopped early (spii)" or "(safety)" means Google blocked that photo, so the teller checks it by hand.

## Do not
- Touch files outside the `files` list. Don't change Go or Python code. If an env key in code disagrees with S2, report it.
- Publish any port except Caddy's 80/443. Never put real values in templates or the README.
- Create or switch branches, commit, or push.

## Done when
```bash
docker compose -f ruribot-hermes/docker-compose.yml config -q
docker compose -f ruribot-hermes/docker-compose.yml config --format json | python3 -I -c "import json,sys; s=json.load(sys.stdin)['services']; assert set(s['hermes-customer']['networks'])=={'internal'}; assert set(s['hermes-teller']['networks'])=={'internal'}; assert set(s['postgres']['networks'])=={'internal'}; pub={n for n,v in s.items() if v.get('ports')}; assert pub=={'caddy'}, pub; print('ok')"
docker run --rm -v "$PWD/ruribot-hermes/proxy/squid.conf:/etc/squid/squid.conf:ro" ubuntu/squid:latest squid -k parse -f /etc/squid/squid.conf
for k in $(grep -rhoE 'Getenv\("[A-Z_]+"\)' ruribot-hermes/mcp-server | sed -E 's/.*"([A-Z_]+)".*/\1/' | sort -u); do grep -q "$k" ruribot-hermes/.env.example ruribot-hermes/docker-compose.yml || echo "undocumented $k"; done   # only MCP_ADDR/APP_ADDR may print (defaults)
grep -c '^## ' ruribot-hermes/README.md   # 7 or more
docker compose -f ruribot-hermes/docker-compose.yml config --format json | python3 -I -c "import json,sys; p=json.load(sys.stdin)['services']['pruner']; assert p.get('network_mode')=='none' and not p.get('ports'); print('ok')"
```
