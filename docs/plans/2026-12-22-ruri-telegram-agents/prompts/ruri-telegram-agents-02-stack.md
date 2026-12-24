---
type: prompt
plan: "[[2026-12-22-ruri-telegram-agents]]"
id: "02"
unit:
status: done
model: sonnet
effort: medium
depends_on: ["01"]
parallel_group: B
files:
  create:
    - ruribot-hermes/mcp-server/Dockerfile
    - ruribot-hermes/docker-compose.yml
    - ruribot-hermes/Caddyfile
    - ruribot-hermes/.env.example
    - ruribot-hermes/.gitignore
  modify: []
  delete: []
---
# 02 · Container stack

## Task
Write the Go image, the compose stack with five services (postgres, mcp-server, hermes-customer, hermes-teller, caddy), the Caddyfile that exposes **only** the Mini App over HTTPS, the compose-level env template and the folder's `.gitignore`. No Go code changes. Prompt 03 adds the Hermes configs; prompt 15 adds the egress proxy and networks.

## Context
- Repo root: the output of `git rev-parse --show-toplevel`. Plan: `docs/plans/2026-12-22-ruri-telegram-agents/2026-12-22-ruri-telegram-agents.md`. Read **S1**, **S2** (every key and who reads it), **D6** (two Hermes containers), **D8** (read-only media mount), **D16** (Caddy, `/app/*` only) and **D17**.
- Prompt 01 built `ruribot-hermes/mcp-server` (module `ruribot`, binary `./cmd/ruribot`). It serves `/mcp/customer`, `/mcp/teller` and `/healthz` on `MCP_ADDR` (`:9000`). Prompt 12 adds the Mini App listener on `APP_ADDR` (`:8080`).
- Hermes image facts (docs): image `nousresearch/hermes-agent:<tag>`, data dir `/opt/data`, `command: gateway run`, CLI at `/opt/hermes/.venv/bin/hermes`. Never point two gateways at one data dir.

### Files

**1. `mcp-server/Dockerfile`.**
- Multi-stage. Build on `golang:1.27-alpine`, or the newest available 1.2x tag if that one doesn't exist: `CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/ruribot ./cmd/ruribot`. Copy `go.mod`/`go.sum` first and run `go mod download` for layer caching.
- Runtime: `gcr.io/distroless/static-debian12:nonroot`. `COPY --from=build /out/ruribot /ruribot`, `USER nonroot`, `EXPOSE 9000 8080`, `ENTRYPOINT ["/ruribot"]`.

**2. `docker-compose.yml`.** `name: ruribot`. Every variable is written `${VAR:-<default or empty>}`, so `docker compose config` works without a `.env`; the server fails closed at startup instead.
- **`postgres`:** `postgres:17-alpine`, `POSTGRES_USER=ruribot`, `POSTGRES_DB=ruribot`, `POSTGRES_PASSWORD=${POSTGRES_PASSWORD:-}`, volume `pgdata:/var/lib/postgresql/data`, healthcheck `pg_isready -U ruribot`. No ports.
- **`mcp-server`:** `build: ./mcp-server`, `env_file: [{path: ./.env, required: false}]`.
  - `environment`: every mcp-server key from S2:
    - `DATABASE_URL: postgres://ruribot:${POSTGRES_PASSWORD:-}@postgres:5432/ruribot?sslmode=disable`
    - `MCP_CUSTOMER_TOKEN`, `MCP_TELLER_TOKEN`
    - `RURI_STAMP_KEY_CUSTOMER`, `RURI_STAMP_KEY_TELLER`
    - `CUSTOMER_BOT_TOKEN`, `TELLER_BOT_TOKEN`, `TELLER_BOT_USERNAME`, `MINIAPP_SHORT_NAME`, `TELLER_TELEGRAM_IDS`
    - `RURI_PUBLIC_HOST`
    - `OPENCODE_API_KEY`, `READER_MODE` (default `live`), `READER_MODEL` (default `claude-haiku-5-5`), `READER_BASE_URL` (default `https://opencode.ai/inference/anthropic`), `READER_AUTH` (default `x-api-key`), `READER_FIXTURES` (default `/golden/sidecars.json`)
    - `HERMES_MEDIA_PREFIX` (default `/opt/data/cache`), `HERMES_MEDIA_ROOT` (`/media/customer`)
    - `MAX_NEW_CASES_PER_DAY` (default `30`), `NOTIFY_ENABLED` (default `false`)
  - `volumes: ["./hermes/customer/cache:/media/customer:ro"]`, with the comment `# D8: Hermes customer media cache, read-only. Path fixed by SPIKE.md item 2.`
  - `depends_on: postgres: {condition: service_healthy}`, `restart: unless-stopped`. **No ports.**
- **`hermes-customer`:** `image: nousresearch/hermes-agent:${HERMES_TAG:-stable}`, `command: gateway run`, `restart: unless-stopped`, `depends_on: [mcp-server]`. No ports.
  - Volumes: `./hermes/customer:/opt/data` and `./hermes/plugins/ruri_guard:/opt/data/plugins/ruri_guard:ro`.
  - `environment`:
    - `TELEGRAM_BOT_TOKEN: ${CUSTOMER_BOT_TOKEN:-}`
    - `GATEWAY_ALLOW_ALL_USERS: "true"`, with the comment `# D3 public bot; SPIKE.md item 3 confirms the key`
    - `OPENCODE_ZEN_API_KEY: ${OPENCODE_API_KEY:-}`
    - `MCP_CUSTOMER_TOKEN`
    - `RURI_AGENT: customer`
    - `RURI_STAMP_KEY: ${RURI_STAMP_KEY_CUSTOMER:-}`
    - `RURI_MEDIA_PREFIX: ${HERMES_MEDIA_PREFIX:-/opt/data/cache}`
    - `RURI_RATE_PER_HOUR: ${RURI_RATE_PER_HOUR:-40}`
- **`hermes-teller`:** the same image, command and restart, with no ports.
  - Volumes: `./hermes/teller:/opt/data` and the same plugin mount.
  - `environment`:
    - `TELEGRAM_BOT_TOKEN: ${TELLER_BOT_TOKEN:-}`
    - `TELEGRAM_ALLOWED_USERS: ${TELLER_TELEGRAM_IDS:-}`
    - `TELEGRAM_HOME_CHANNEL: ${TELLER_HOME_CHANNEL:-}`
    - `OPENCODE_ZEN_API_KEY: ${OPENCODE_API_KEY:-}`
    - `MCP_TELLER_TOKEN`
    - `RURI_AGENT: teller`
    - `RURI_STAMP_KEY: ${RURI_STAMP_KEY_TELLER:-}`
- **`caddy`:** `caddy:2-alpine`, `ports: ["80:80", "443:443"]` (the only published ports), `environment: {RURI_PUBLIC_HOST: ${RURI_PUBLIC_HOST:-localhost}}`, volumes `./Caddyfile:/etc/caddy/Caddyfile:ro`, `caddy_data:/data` and `caddy_config:/config`, `depends_on: [mcp-server]`, `restart: unless-stopped`.
- `volumes: {pgdata: {}, caddy_data: {}, caddy_config: {}}`. Default network only for now; prompt 15 adds the networks.

**3. `Caddyfile`.**
```
{$RURI_PUBLIC_HOST} {
	redir /app /app/
	handle /app/* {
		reverse_proxy mcp-server:8080
	}
	handle {
		respond 404
	}
}
```
Add a comment: only the Mini App is public; the MCP listener `:9000` is never proxied (D16).

**4. `.env.example`.** Names only, grouped, with one comment per key, copied from S2: Postgres, MCP tokens, stamp keys, bots, Mini App, OpenCode/reader, media, caps/notify, Hermes tag.
- Comments for the 4 secrets: `openssl rand -hex 32`; all 4 must differ.
- `NOTIFY_ENABLED=false`, `READER_MODE=live`, `HERMES_TAG=stable`, `RURI_RATE_PER_HOUR=40`, `MAX_NEW_CASES_PER_DAY=30`.

**5. `.gitignore`** (`ruribot-hermes/`):
```
.env
hermes/customer/*
!hermes/customer/config.example.yaml
!hermes/customer/SOUL.md
hermes/teller/*
!hermes/teller/config.example.yaml
!hermes/teller/SOUL.md
!hermes/teller/skills/
hermes/teller/skills/*
!hermes/teller/skills/loan-review/
hermes/plugins/**/__pycache__/
```

## Do not
- Touch files outside the `files` list, or any Go source.
- Publish ports 9000, 8080 or 5432, or any Hermes port, to the host. Caddy's 80/443 are the only ones.
- Put real tokens, IDs or hostnames in any template.
- Create or switch branches, commit, or push.

## Done when
```bash
docker compose -f ruribot-hermes/docker-compose.yml config -q
docker build -q ruribot-hermes/mcp-server >/dev/null
docker compose -f ruribot-hermes/docker-compose.yml config --format json | python3 -I -c "import json,sys; s=json.load(sys.stdin)['services']; pub={n:[p.get('published') for p in v.get('ports',[])] for n,v in s.items() if v.get('ports')}; assert pub=={'caddy':['80','443']}, pub; print('ok')"
docker run --rm -v "$PWD/ruribot-hermes/Caddyfile:/etc/caddy/Caddyfile:ro" -e RURI_PUBLIC_HOST=example.test caddy:2-alpine caddy validate --config /etc/caddy/Caddyfile --adapter caddyfile
(cd ruribot-hermes && for p in .env hermes/customer/config.yaml hermes/customer/cache/x hermes/teller/sessions/x; do git check-ignore -q "$p" || exit 1; done; for p in hermes/customer/config.example.yaml hermes/teller/skills/loan-review/SKILL.md; do ! git check-ignore -q "$p" || exit 1; done)
```
