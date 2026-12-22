---
type: prompt
plan: "[[2026-11-30-hermes-go-mcp]]"
id: 11
unit:
status: todo
model: sonnet
effort: medium
depends_on: [09, 10]
parallel_group: I
files:
  create:
    - ruribot-hermes/proxy/squid.conf
    - ruribot-hermes/README.md
  modify:
    - ruribot-hermes/docker-compose.yml
    - ruribot-hermes/.env.example
    - ruribot-hermes/hermes-data/.env.example
  delete: []
---
# 11 · Full stack: proxy, networks, README

## Task
Finish the deployable stack:
- add the squid egress allowlist and Docker networks so that Hermes can reach only OpenCode, Telegram and Twilio;
- publish the teller port to `127.0.0.1` only;
- complete the env templates;
- write the README: setup, demo runbook, pre-demo checks, after-demo cleanup, and deviations from `docs/hermes-setup.md`.

## Context
- Repo root `/home/apa/Code/amihan-inclusive-payments`. Plan: `docs/plans/2026-11-30-hermes-go-mcp/2026-11-30-hermes-go-mcp.md`. Read **S1**, **S2**, **D3, D4, D10–D17**, and the Assumption about internal networks and published ports.
- Current files: `ruribot-hermes/docker-compose.yml` (prompt 02: postgres, mcp-server, hermes on the default network), `.env.example` ×2, `SPIKE.md` (read it for the pinned `HERMES_TAG` and the proxy result, if recorded), `setup-cron.sh`, `hermes-data/config.example.yaml`.
- The mcp-server reads these env keys (S2): `MCP_TOKEN`, `MCP_ADDR`, `DATABASE_URL`, `TELLER_ADDR`, `TELLER_USER`, `TELLER_PASSWORD`, `SMS_SEND_ENABLED`, `TWILIO_ACCOUNT_SID`, `TWILIO_AUTH_TOKEN`, `TWILIO_FROM_NUMBER`. Check this against `grep -rn 'Getenv' ruribot-hermes/mcp-server` and fix any mismatch in the templates, not in Go.
- `docs/hermes-setup.md` §1 (architecture), §6 (setup steps), §7 (verify list).

### Files
- **`proxy/squid.conf`:**
  ```
  http_port 3128
  acl SSL_ports port 443
  acl CONNECT method CONNECT
  acl allowed dstdomain .opencode.ai api.telegram.org api.twilio.com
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
  - Networks: `internal: {internal: true}`, `egress: {}`, `teller: {}`.
  - `postgres` → internal.
  - `proxy` → image `ubuntu/squid:latest` (pin a tag if one is easily found), mount `./proxy/squid.conf:/etc/squid/squid.conf:ro`, networks internal + egress, `restart: unless-stopped`.
  - `hermes` → internal only. Env `HTTP_PROXY`, `HTTPS_PROXY`, `TELEGRAM_PROXY` = `http://proxy:3128` and `NO_PROXY=mcp-server,postgres,localhost,127.0.0.1`, plus `MCP_TOKEN`. `depends_on` mcp-server and proxy.
  - `mcp-server` → internal + teller. `ports: ["127.0.0.1:8080:8080"]`. Env adds the proxy vars plus `TELLER_USER`, `TELLER_PASSWORD`, `SMS_SEND_ENABLED` (default `false`) and the 3 `TWILIO_*`, all `${VAR:-}` from `./.env`.
  - Keep the postgres healthcheck and volume, and `HERMES_TAG`.
  - A comment block states the fallback if Hermes ignores the proxy env (SPIKE.md): add `egress` to hermes's networks.
- **`.env.example` (compose level):** add `TELLER_USER=`, `TELLER_PASSWORD=`, `SMS_SEND_ENABLED=false`, `TWILIO_ACCOUNT_SID=`, `TWILIO_AUTH_TOKEN=`, `TWILIO_FROM_NUMBER=`, each with a one-line comment. `HERMES_TAG` is the pinned version from SPIKE.md if recorded, else `stable` with a comment to pin it.
- **`hermes-data/.env.example`:** check it lists exactly the Hermes keys from S2; add a comment that the proxy vars come from compose.
- **`README.md`** for the person running the demo on one EC2 box. Sections:
  1. **What this is.** Three sentences, plus the hermes-setup §1 diagram adapted to what's built (no Messenger, no inbound SMS).
  2. **Deviations from `docs/hermes-setup.md`:** one bullet each for D3, D4, D10, D11, D12, D14, D16, D17.
  3. **Setup:**
     - the §6 Telegram steps;
     - copy the 3 templates (`.env`, `hermes-data/.env`, `hermes-data/config.yaml`);
     - `openssl rand -hex 32` for `MCP_TOKEN`;
     - fill in the approver IDs;
     - `docker compose up -d --build`;
     - `./setup-cron.sh <chat id>`;
     - for the teller: `ssh -L 8080:127.0.0.1:8080 <user>@<host>`, then open `http://localhost:8080/teller/`.
  4. **Demo runbook (agri):**
     - "new file Teresa Lopez, agri";
     - send the B14 photos (`loan-file-agent/app/samples/borrowers/B14/*.png`) as Telegram photos;
     - the agent replies with the checklist and flags;
     - add a team phone in the teller screen;
     - say "yes, send it" → Allow once → the teller shows SMS `queued`;
     - send B14-R `01_id.png` and `03_rsbsa.png` → "resolved: identity, farmer_registration";
     - "draft the packet" → the teller shows the packet;
     - optional: microenterprise M01 (if prompt 12 shipped).
  5. **Pre-demo checks** (copy-paste commands):
     - `! grep -n 'mcp:ruribot' hermes-data/config.yaml`;
     - `grep -n 'mode: manual' hermes-data/config.yaml`;
     - approvers filled in;
     - `SMS_SEND_ENABLED` is `false` unless SPIKE.md item 13 passed;
     - `docker compose ps` healthy;
     - `docker compose logs proxy | tail` shows only allowed domains;
     - synthetic data only.
  6. **After the demo:** `docker compose down`; delete `hermes-data/sessions` and the copied `config.yaml`/`.env`; rotate the bot token and `MCP_TOKEN`; encrypted EBS (§7).
  7. **Troubleshooting:** 401 in mcp-server logs → `MCP_TOKEN` mismatch / `${MCP_TOKEN}` not expanded; no Telegram replies → proxy fallback; teller 503 → `TELLER_*` unset.

## Do not
- Touch files outside the `files` list. Don't change Go code; if an env key in Go disagrees with S2, report it.
- Publish the MCP port (9000), the Hermes API port or Postgres to the host. Don't bind the teller to `0.0.0.0`.
- Put real values in any template.
- Create or switch branches, commit, or push.

## Done when
```bash
docker compose -f ruribot-hermes/docker-compose.yml config -q
docker compose -f ruribot-hermes/docker-compose.yml config | grep -E 'published|host_ip' | grep -v '127.0.0.1' | grep -q . && echo "PUBLIC PORT" || true   # prints nothing
docker compose -f ruribot-hermes/docker-compose.yml config --format json | python3 -I -c "import json,sys; c=json.load(sys.stdin)['services']; assert set(c['hermes']['networks'])=={'internal'}, c['hermes']['networks']; assert c['mcp-server']['ports'][0]['host_ip']=='127.0.0.1'; print('ok')"
docker run --rm -v "$PWD/ruribot-hermes/proxy/squid.conf:/etc/squid/squid.conf:ro" ubuntu/squid:latest squid -k parse -f /etc/squid/squid.conf
for k in $(grep -rhoE 'Getenv\("[A-Z_]+"\)' ruribot-hermes/mcp-server | sed -E 's/.*"([A-Z_]+)".*/\1/' | sort -u); do grep -q "$k" ruribot-hermes/.env.example ruribot-hermes/docker-compose.yml || echo "undocumented $k"; done   # only MCP_ADDR/TELLER_ADDR may print (defaults)
```
- Optional, if Docker can run the full stack here: `docker compose up -d --build` → `docker compose ps` shows all four services up, and `curl -su "$TELLER_USER:$TELLER_PASSWORD" localhost:8080/teller/api/cases` returns JSON.
