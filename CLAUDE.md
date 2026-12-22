# amihan-inclusive-payments

## Project
Prototype → MVP of a loan-file gap-list agent for rural-bank agri loans (Talino Fintech Foundry branding).
App: `ruri-bot/prototype/` (FastAPI + one HTML page). Problem: `ruri-bot/PROBLEM.md`.
No Jira key.

## Workflow
Delivery: local
Plans: docs/plans

## Commands
Run from `ruri-bot/prototype`:
- `.venv/bin/python -m pytest -q`
- `.venv/bin/python -m compileall -q -x '\.venv' .`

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

## High-stakes paths
- ruri-bot/prototype/app.py
- ruri-bot/prototype/db.py
- ruri-bot/prototype/db/**
- ruri-bot/prototype/migrate.py
- ruri-bot/prototype/vercel.json

## Hidden coupling
- `/check` form fields ↔ `static/index.html` `run()` ↔ `check_samples.py` ↔ `tests/`.
- `DOC_TYPES` in `app.py` ↔ `accepts:` lists in `policy.yaml` ↔ `samples/*.json` sidecars.
- `samples/expected.json` ↔ `generate_samples.py` (dates relative to generation day).
- Env var names: `app.py`, `db.py`, `migrate.py` ↔ `.env.example` ↔ README ↔ Vercel project env ↔ CI.
- `db/*.sql` columns ↔ SQL strings in `db.py`.
- Vercel bundle must include `static/`, `samples/`, `policy.yaml` (`vercel.json` `excludeFiles`).
- `vercel.json` `crons[].path` ↔ the `/cron/purge` route in `app.py` (retention depends on it).
- Data notice text in `static/index.html` (picked by `/status` `mode`) ↔ README data handling ↔ plan D14/D18.
