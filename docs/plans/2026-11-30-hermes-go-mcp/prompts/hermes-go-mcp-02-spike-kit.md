---
type: prompt
plan: "[[2026-11-30-hermes-go-mcp]]"
id: 02
unit:
status: todo
model: sonnet
effort: medium
depends_on: [01]
parallel_group: B
files:
  create:
    - ruribot-hermes/mcp-server/Dockerfile
    - ruribot-hermes/docker-compose.yml
    - ruribot-hermes/hermes-data/config.example.yaml
    - ruribot-hermes/hermes-data/.env.example
    - ruribot-hermes/.env.example
    - ruribot-hermes/SPIKE.md
    - ruribot-hermes/.gitignore
  modify: []
  delete: []
---
# 02 · Hermes spike kit

## Task
Write the container image, a compose stack (hermes + mcp-server + postgres), the Hermes config template with the two-server trust split, the env templates, and `SPIKE.md`, a manual go/no-go checklist the user runs on Telegram against prompt 01's stub server (gate G1). No Go code changes.

## Context
- Repo root `/home/apa/Code/amihan-inclusive-payments`. Plan: `docs/plans/2026-11-30-hermes-go-mcp/2026-11-30-hermes-go-mcp.md`. Read **S1**, **S2**, **S3**, and Decisions **D15–D17**.
- Prompt 01 built `ruribot-hermes/mcp-server` (module `ruribot`, binary `./cmd/ruribot`). It listens on `MCP_ADDR` (`:9000`), serves `/mcp/case`, `/mcp/outbound` and `/healthz`, and needs `MCP_TOKEN` (≥32 chars).
- Hermes facts (from the docs, 2026-11-30):
  - Image `nousresearch/hermes-agent:<tag>` (`stable`, or a pinned `X.Y.Z`). Data dir at `/opt/data` (mount `./hermes-data:/opt/data`), started with `command: gateway run`. CLI at `/opt/hermes/.venv/bin/hermes`.
  - `.env` lives at `/opt/data/.env`.
  - MCP config: top-level `mcp_servers.<name>.{url, headers, trust, timeout, connect_timeout}`. `trust: full|untrusted` (unknown → untrusted). `${VAR}` expands. Tools are exposed as `mcp__<server>__<tool>`.
  - Approvals: `approvals.{mode: manual|smart|off, timeout, cron_mode: deny|approve, approvers: [ids]}`. `command_allowlist` is top level.
  - Toolsets: `agent.disabled_toolsets: [...]` with names `memory, web, search, terminal, browser, code_execution, file, delegation, cronjob, session_search`.
  - Skills: `skills.write_approval: true`.
  - Vision: `agent.image_input_mode: native|auto|text`.
  - Model: `model: {provider: opencode-zen, default: claude-sonnet-5-5}`, or `{provider: opencode-go, default: kimi-k3}`. Keys `OPENCODE_ZEN_API_KEY` / `OPENCODE_GO_API_KEY`.
  - Telegram: `TELEGRAM_BOT_TOKEN`, `TELEGRAM_ALLOWED_USERS` (comma-separated numeric IDs), `TELEGRAM_HOME_CHANNEL`. Extra keys go under `platforms.telegram.extra` (top-level `telegram.extra` is silently dropped).

### Files

**1. `mcp-server/Dockerfile`.**
- Multi-stage. Build on `golang:1.27-alpine` (fall back to the newest available 1.2x tag if that tag doesn't exist): `CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/ruribot ./cmd/ruribot`.
- Runtime `gcr.io/distroless/static-debian12:nonroot` (it has CA certs). `COPY --from=build /out/ruribot /ruribot`, `USER nonroot`, `EXPOSE 9000 8080`, `ENTRYPOINT ["/ruribot"]`.
- Use a cache-friendly order: `go.mod`/`go.sum` first, then `go mod download`, then the source.

**2. `docker-compose.yml`.** `name: ruribot`.
- `postgres`: `postgres:17-alpine`, env `POSTGRES_USER=ruribot`, `POSTGRES_DB=ruribot`, `POSTGRES_PASSWORD=${POSTGRES_PASSWORD:-}`, volume `pgdata:/var/lib/postgresql/data`, healthcheck `pg_isready -U ruribot`. No ports published.
- `mcp-server`: `build: ./mcp-server`.
  - `env_file: [{path: ./.env, required: false}]`.
  - `environment`: `MCP_TOKEN: ${MCP_TOKEN:-}` and `DATABASE_URL: postgres://ruribot:${POSTGRES_PASSWORD:-}@postgres:5432/ruribot?sslmode=disable`. Prompt 01's binary ignores `DATABASE_URL` for now; 06 starts using it.
  - `depends_on: postgres (service_healthy)`, `restart: unless-stopped`. **No ports published** (D15; prompt 11 adds the teller port).
- `hermes`: `image: nousresearch/hermes-agent:${HERMES_TAG:-stable}`, `command: gateway run`, `volumes: [./hermes-data:/opt/data]`, `environment: {MCP_TOKEN: ${MCP_TOKEN:-}}`, `depends_on: [mcp-server]`, `restart: unless-stopped`. No ports.
- `volumes: {pgdata: {}}`. Default network only; prompt 11 adds the proxy and networks.

**3. `hermes-data/config.example.yaml`.** Commented. A header comment says: copy to `config.yaml` (git-ignored, D17), replace the approver IDs, never add `mcp:ruribot-*` to `command_allowlist`.
```yaml
model:
  provider: opencode-zen          # OpenCode Zen (pay as you go). Free models return 403 in Hermes.
  default: claude-sonnet-5-5
  # provider: opencode-go         # OpenCode Go ($10/mo), 0-day retention
  # default: kimi-k3
agent:
  image_input_mode: native        # D3: the main model reads document photos
  disabled_toolsets: [memory, web, search, terminal, browser, code_execution, file, delegation, cronjob, session_search]  # D16
approvals:
  mode: manual
  timeout: 300
  cron_mode: deny
  approvers: ["REPLACE_FIELD_OFFICER_TELEGRAM_ID", "REPLACE_LOAN_OFFICER_TELEGRAM_ID"]
skills:
  write_approval: true
mcp_servers:
  ruribot-case:
    url: "http://mcp-server:9000/mcp/case"
    headers: { Authorization: "Bearer ${MCP_TOKEN}" }
    trust: full
    timeout: 60
  ruribot-outbound:
    url: "http://mcp-server:9000/mcp/outbound"
    headers: { Authorization: "Bearer ${MCP_TOKEN}" }
    trust: untrusted
    timeout: 60
platforms:
  telegram:
    extra: {}                     # verify keys against the pinned Hermes version (SPIKE.md)
```

**4. `hermes-data/.env.example`.** Names only, with one comment per line:
- `OPENCODE_ZEN_API_KEY=`, `# OPENCODE_GO_API_KEY=`
- `TELEGRAM_BOT_TOKEN=`
- `TELEGRAM_ALLOWED_USERS=`
- `TELEGRAM_HOME_CHANNEL=`

**5. `ruribot-hermes/.env.example`.** Compose-level, names only. `MCP_TOKEN=` (comment: `openssl rand -hex 32`), `POSTGRES_PASSWORD=`, `HERMES_TAG=stable`.

**6. `.gitignore`** (`ruribot-hermes/`):
```
.env
hermes-data/*
!hermes-data/config.example.yaml
!hermes-data/.env.example
!hermes-data/SOUL.md
!hermes-data/skills/
hermes-data/skills/*
!hermes-data/skills/loan-file-assembly/
```

**7. `SPIKE.md`.** A checklist the user runs, with a `Result:` blank under each item and a "Pinned Hermes version / digest:" line at the top.
- **Setup:**
  - hermes-setup §6 steps 1–4: BotFather token, IDs from @userinfobot, group privacy off, then remove and re-add the bot.
  - Copy both `.env.example` files and `config.example.yaml`, fill them in, `docker compose up -d --build`.
  - `docker compose exec hermes /opt/hermes/.venv/bin/hermes tools` to see the active toolsets.
- **Items.** Each item: what to do, what pass looks like.
  1. **GO/NO-GO:** ask the bot "get case LF-2611-0001". The `get_case` stub answers with **no** prompt (trust full + readOnlyHint).
  2. **GO/NO-GO:** ask "send an SMS for LF-2611-0001". Hermes prompts before `queue_borrower_sms` (trust untrusted). Record what it looks like: buttons or typed yes/no, and the Allow Once / Session / Always choices.
  3. A non-approver group member can't answer the prompt (`approvals.approvers`).
  4. No answer for 300 s means the call doesn't run.
  5. `/yolo` from a non-admin. Record what happens, and whether `platforms.telegram.extra.user_allowed_commands` can block it.
  6. `hermes tools` shows `memory, web, terminal, browser, code_execution, file` off.
  7. Send a photo of `loan-file-agent/app/samples/borrowers/B14/01_id.png` and ask "what fields are printed?". The model reads the name, dates and address (D3).
  8. Exact tool names as the agent sees them (`mcp__ruribot_case__get_case` or `mcp_…`).
  9. Whether `${MCP_TOKEN}` expanded: the server log shows no 401s.
  10. `hermes cron create "in 2m" "Call get_case for LF-2611-0001 and post the result" --name spike --timezone Asia/Manila`, delivered to the group. Record the deliver flag syntax that works. Then a cron job that tries `queue_borrower_sms` is denied headlessly.
  11. Session transcript location under `/opt/data/sessions` (§7 retention).
  12. The `platforms.telegram.extra` keys valid for the pinned version.
  13. Optional: Twilio to a PH number (§7).
- **Outcome:** if 1 or 2 fails, write "NO-GO" and stop the build before prompt 07.

## Do not
- Touch files outside the `files` list, or any Go source.
- Commit real tokens, IDs or a filled `config.yaml`/`.env`.
- Create or switch branches, commit, or push.

## Done when
```bash
docker compose -f ruribot-hermes/docker-compose.yml config -q
docker build -q ruribot-hermes/mcp-server >/dev/null
cd ruribot-hermes && git check-ignore -q .env hermes-data/config.yaml hermes-data/sessions/x && ! git check-ignore -q hermes-data/config.example.yaml
python3 -I -c "import yaml,sys; yaml.safe_load(open('ruribot-hermes/hermes-data/config.example.yaml'))" 2>/dev/null || ruby -ryaml -e 'YAML.load_file("ruribot-hermes/hermes-data/config.example.yaml")'
```
- `SPIKE.md` items 1 and 2 are marked GO/NO-GO, and every item has a `Result:` line.
