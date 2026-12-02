# RuriBot: agri loan gap-list prototype (deployed MVP)

Upload a farmer's documents, get one list of what is missing or wrong, cited to the checklist.
The model only reads documents. `policy.yaml` and plain code decide what is required.
Deployed on Vercel with a Neon Postgres audit log (see Deploy below).

**Synthetic data only.** Whether borrower data may go to a cloud model is still an open question
(PROBLEM.md section 8). Clause IDs in `policy.yaml` are placeholders.

## Data handling

- **Production runs offline** until cloud processing of borrower data is approved (PROBLEM.md section 8 Q5).
  Offline mode sends no files to any AI model. Only the sample set gives results; other files come back unreadable.
- **Live mode** (local dev with a key; on Vercel only after approval and with `LIVE_PROCESSING_APPROVED=1`):
  documents are sent to Anthropic's Claude API and processed under its API data terms.
- In both modes this app does not store the uploaded files. Each check writes one `checks` row: applicant,
  uploaded file names, extractions, gap result, mode, model, `policy_sha`, `prompt_sha`, a salted client hash
  and the document count.
- **Retention:** a daily Vercel Cron (`/cron/purge`, 18:00 UTC) deletes rows older than 30 days, and each check
  also purges. Rows are normally deleted within 32 days. If a run fails, rows stay until a later run succeeds.
  Nothing alerts on a failed run. Operator: if a run has failed, trigger it from the Vercel dashboard
  (Settings → Cron Jobs → Run). Cron runs are not retried.
- The page asks you to tick "synthetic documents". This is an acknowledgement, not enforcement. The real
  control is that production runs offline.

## Run

```bash
cd ruri-bot/prototype
uv venv --python 3.12 .venv && uv pip install --python .venv/bin/python -r requirements-dev.txt
.venv/bin/python generate_samples.py          # (re)creates samples/ with relative dates

# Live: documents are read by Claude
export ANTHROPIC_API_KEY=...                   # your key
.venv/bin/uvicorn app:app --port 8000

# Offline demo: no key, answers come from samples/*.json sidecars (sample set only)
DEMO_OFFLINE=1 .venv/bin/uvicorn app:app --port 8000
```

Open http://127.0.0.1:8000 and press **Use the synthetic sample set**.

Check the result against the expected gaps (server running). With no argument it targets
`http://127.0.0.1:8000`; pass a URL to check a deployment:

```bash
.venv/bin/python check_samples.py
.venv/bin/python check_samples.py https://<domain>
```

`CASE_MODEL` overrides the reading model (default `claude-haiku-5-5`).
Environment variable names are listed in `.env.example`. It holds names only, no values.

## Sample set

Applicant `Juan M. Dela Cruz`; six synthetic documents with these planted gaps:
expired driver's licence (problem), barangay clearance for a different person (problem),
no loan application form (missing), one unrelated photo (unmatched).

## Tests

```bash
.venv/bin/python -m pytest -q
```

The suite runs offline with FastAPI's TestClient. DB tests skip unless `TEST_DATABASE_URL` is set. Point it at a
throwaway Postgres, never production. CI runs `.github/workflows/ci.yml` on every PR and on `main`.
If the GitHub plan can't enforce required checks on this private repo, CI is advisory.

## Deploy (Vercel + Neon)

- **Vercel:** FastAPI preset, Root Directory `ruri-bot/prototype`, region `sin1`, `maxDuration` 120 s.
  Every PR gets a preview in offline mode with no Anthropic key. `main` is production.
  Previews sit behind Vercel Authentication.
- **Neon:** Postgres in `aws-ap-southeast-1`, added through the Vercel Marketplace integration. It provides
  `DATABASE_URL` (pooled) and `DATABASE_URL_UNPOOLED`.
- **Schema:** SQL files in `db/*.sql`, applied in order. Run them before the first deploy with
  `DATABASE_URL_UNPOOLED=... .venv/bin/python migrate.py`.
- **Runtime:** Python 3.12 (`.python-version`). Dependencies are pinned in `requirements.txt`.
- **Environment:** set the variables listed in `.env.example` in the Vercel project. Production needs
  `DEMO_OFFLINE=1` and no `ANTHROPIC_API_KEY`. Vercel must expose system environment variables, because
  `VERCEL_ENV` is what turns the production guards on.

### Enabling live mode (later)

Only after PROBLEM.md section 8 Q5 is approved, and the approval is recorded in the plan Log. Then:

1. In Production, set `ANTHROPIC_API_KEY` and `LIVE_PROCESSING_APPROVED=1`, and unset `DEMO_OFFLINE`.
2. Set a spend limit in the Anthropic Console. It is the backstop if the app's caps have a bug.
3. Update the data-handling text in this README and the data notice on the page, so neither says "synthetic only" without qualification.

On Vercel, live mode without `LIVE_PROCESSING_APPROVED=1` returns 503.

## Cost and abuse controls

- **Limits per check:** 12 files and 4 MB total. The page shrinks photos to 1568 px before upload.
- `DAILY_DOC_CAP` (default 300 documents per rolling 24 h) applies in live mode only.
- `IP_HOURLY_DOC_CAP` (default 36 documents per rolling hour per client) applies in live mode and in every mode
  on Vercel, so the offline production URL can't flood the audit log. Going over either cap returns HTTP 429.
- **Fail closed:** on Vercel, live mode without the database or `IP_HASH_SALT` returns 503. Offline mode on
  Vercel skips the audit row and logs a warning if the database fails.
- **Firewall rate limit:** a Vercel Firewall rule on `POST /check` allows 10 requests per 60 s per IP and returns
  429 beyond that. It holds in every mode, including when Neon or the salt is unavailable. This bounds
  invocations, which the app's own caps cannot do. If the plan tier doesn't offer rate-limit rules, the rule is
  not in place and the per-client cap is the only bound.
- Offline mode makes no model calls. Live mode's backstop is the Anthropic Console workspace spend limit.

## Operations and rollback

- **Vercel MCP:** project, env vars, deployments, logs and rollback. **Neon MCP:** branches and SQL.
  **GitHub MCP or `gh`:** PRs and branch protection.
- **Rollback:** use Vercel's instant rollback to a previous deployment.
- **Stop spend** (once live mode is enabled): remove `ANTHROPIC_API_KEY` and `LIVE_PROCESSING_APPROVED`
  from Production, set `DEMO_OFFLINE=1`, and redeploy.

## Not in the prototype

Cash flow, wallet-statement analysis, cross-document checks, LOS data, login (public, capped),
document storage (only the audit log is kept), borrower messaging, resumable uploads, Filipino-language output.
