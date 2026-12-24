# amihan-inclusive-payments

## Project
Prototype → MVP of a loan-file gap-list agent for rural-bank agri loans (Talino Fintech Foundry branding).
App: `ruri-bot/prototype/` (FastAPI + one HTML page). Problem: `ruri-bot/PROBLEM.md`.
No Jira key.

`ruribot-hermes/` is the Telegram build: Customer Ruri (borrowers) and Teller Ruri (tellers) on Hermes Agent, with a Go MCP server, Postgres and a Telegram Mini App for teller decisions. `loan-file-agent/` is the Python reference implementation. `hermes-ruribot/` is an earlier Hermes deployment, not part of this build.

## Workflow
Delivery: local
Plans: docs/plans

## Commands
Run from `ruri-bot/prototype`:
- `.venv/bin/python -m pytest -q`
- `.venv/bin/python -m compileall -q -x '\.venv' .`

Run from the repo root, for `ruribot-hermes/`:
```bash
(cd ruribot-hermes/mcp-server && test -z "$(gofmt -l .)")
(cd ruribot-hermes/mcp-server && go vet ./...)
docker run -d --rm --name ruribot-pg-test -e POSTGRES_PASSWORD=test -p 55432:5432 postgres:17-alpine 2>/dev/null || true
(cd ruribot-hermes/mcp-server && TEST_DATABASE_URL='postgres://postgres:test@localhost:55432/postgres?sslmode=disable' go test ./...)
test ! -f ruribot-hermes/hermes/plugins/ruri_guard/test_ruri_guard.py || python3 -I -m unittest discover -s ruribot-hermes/hermes/plugins/ruri_guard -p 'test_*.py'
test ! -f ruribot-hermes/docker-compose.yml || docker compose -f ruribot-hermes/docker-compose.yml config -q
test ! -d loan-file-agent/app/.venv || (cd loan-file-agent/app && before=$(git ls-files -o --exclude-standard reports/); .venv/bin/python score.py; rc=$?; git ls-files -o --exclude-standard reports/ | grep -vxF -e "$before" | xargs rm -f --; exit $rc)   # RESULT: PASS (20/20)
```

## Review constraints
- The model only reads documents; `policy.yaml` + plain code decide what is required. No approve/decline output.
- Synthetic data only until cloud processing of borrower data is approved (PROBLEM.md §8 Q5). Production runs
  offline; on Vercel, live mode needs `LIVE_PROCESSING_APPROVED=1`. Never weaken that gate or treat `synthetic_ack` as enforcement.
- Audit rows older than 30 days are deleted by the daily `/cron/purge` plus the purge on each check (normally
  within 32 days). Keep both. Never state 32 days as a guarantee: a failed run extends retention (plan D24).
- The Vercel Firewall rate-limit rule on `POST /check` is the only bound when Neon or the salt is unavailable
  (plan D23). Don't remove it or rename `/check` without updating it.
- Never store uploaded documents. Never log applicant names, IPs, document content, keys or connection strings.
- Caps and fail-closed checks on `/check` must run before any model call.
- `ruribot-hermes/`: Synthetic documents only (PROBLEM.md §8 Q5). No agent tool approves, declines or decides; tellers decide only in the Mini App (plan D2).
- `ruribot-hermes/`: Borrower data is deleted after 30 days without case activity: `store.Purge` (startup and daily) for Postgres, and the compose `pruner` for Hermes sessions, logs and media cache (ruri-telegram-agents plan D24). Keep both. A failed run extends retention, so never state 30 days as a guarantee.

## High-stakes paths
- ruri-bot/prototype/app.py
- ruri-bot/prototype/db.py
- ruri-bot/prototype/db/**
- ruri-bot/prototype/migrate.py
- ruri-bot/prototype/vercel.json
- ruribot-hermes/mcp-server/internal/store/**
- ruribot-hermes/mcp-server/internal/callerid/**
- ruribot-hermes/mcp-server/internal/mcpserver/audit.go
- ruribot-hermes/mcp-server/internal/mcpserver/customer_tools.go
- ruribot-hermes/mcp-server/internal/mcpserver/media.go
- ruribot-hermes/mcp-server/internal/miniapp/**
- ruribot-hermes/mcp-server/internal/rules/loanfile.go
- ruribot-hermes/hermes/plugins/ruri_guard/**
- ruribot-hermes/hermes/*/config.example.yaml
- ruribot-hermes/hermes/*/SOUL.md

## Hidden coupling
- `/check` form fields ↔ `static/index.html` `run()` ↔ `check_samples.py` ↔ `tests/`.
- `DOC_TYPES` in `app.py` ↔ `accepts:` lists in `policy.yaml` ↔ `samples/*.json` sidecars.
- `samples/expected.json` ↔ `generate_samples.py` (dates relative to generation day).
- Env var names: `app.py`, `db.py`, `migrate.py` ↔ `.env.example` ↔ README ↔ Vercel project env ↔ CI.
- `db/*.sql` columns ↔ SQL strings in `db.py`.
- Vercel bundle must include `static/`, `samples/`, `policy.yaml` (`vercel.json` `excludeFiles`).
- `vercel.json` `crons[].path` ↔ the `/cron/purge` route in `app.py` (retention depends on it).
- Data notice text in `static/index.html` (picked by `/status` `mode`) ↔ README data handling ↔ plan D14/D18.
- `ruribot-hermes/`: MCP tool names and JSON fields (ruri-telegram-agents plan S3/S4) ↔ `hermes/*/SOUL.md`, `hermes/teller/skills/loan-review/SKILL.md`, `setup-cron.sh`, `cmd/smoke`.
- `ruribot-hermes/`: the caller stamp format (plan S5) ↔ `hermes/plugins/ruri_guard/__init__.py` and `internal/callerid`, kept in step by shared test vectors.
- `ruribot-hermes/`: env keys (plan S2) ↔ `ruribot-hermes/.env.example`, `docker-compose.yml`, `hermes/*/config.example.yaml`, Go `os.Getenv`, plugin `os.environ`.
- `ruribot-hermes/`: `internal/policy/agri.yaml` and `internal/core/seed/*.csv` are byte copies of `loan-file-agent/app/policy.yaml` and `data/bank_export/*.csv`; `testdata/golden/prompt.txt` = the Python `PROMPT`.
- `ruribot-hermes/`: `HERMES_MEDIA_PREFIX`/`ROOT` ↔ the Hermes cache layout recorded in `ruribot-hermes/SPIKE.md` ↔ the compose mount.
- `ruribot-hermes/`: `loan-file-agent/` and `ruri-bot/` are read-only references.
- `ruribot-hermes/`: the compose `pruner` paths ↔ the Hermes data layout recorded in `ruribot-hermes/SPIKE.md` items 2 and 12; `store.RetentionDays` ↔ the pruner's `-mtime` ↔ the privacy notice (S7) ↔ the README.
