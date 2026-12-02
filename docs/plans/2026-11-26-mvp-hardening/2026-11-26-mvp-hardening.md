---
type: plan
kind: feature
status: in-progress
repo: amihan-inclusive-payments
delivery: local
base:
sprint:
epic:
created: 2026-11-26
risk: medium
prompts: 8
graph_built: none
tags: [plan]
---
# MVP hardening: Vercel + Neon + GitHub, operated through MCPs

## Request
> mvp hardening. we will be connecting MCPs to this and deploy a live URL. we will be using github, neon db, vercel

| # | Requirement |
|---|---|
| R1 | Harden the prototype (`ruri-bot/prototype/`) so it is safe and robust on a public URL. That covers input coercion, upload and time limits, error handling, security headers, no public API docs, and an offline test suite. |
| R2 | Deploy it to a live URL on **Vercel**. |
| R3 | Use **Neon Postgres** for an audit log of each check (no files) and to enforce cost caps. |
| R4 | Use **GitHub** as the deploy source: Vercel Git integration (preview per PR, production on `main`) plus a CI workflow that gates PRs. |
| R5 | "Connect MCPs": run setup and operations (Neon project, migration, Vercel project, env vars, deploy, branch protection) through the GitHub, Neon and Vercel MCP servers or CLIs. The app itself gets **no** MCP code. |
| R6 | Public live access, no login. Abuse and cost are bounded per mode (D2, D19, D23). **Live:** a global daily cap and a per-client hourly cap, counted in Neon, failing closed (D6). **Offline on Vercel** (production today, D18): no model spend; the per-client hourly cap when Neon and the salt are available; and a Vercel Firewall rate-limit rule on `POST /check` that holds even when they aren't. |

## Context used
- `ruri-bot/PROBLEM.md` §5–6: the outputs must be auditable (sourced, reproducible). Borrower data is sensitive personal information under the DPA. Human-in-the-loop is mandatory. Thin IT and low connectivity is the main constraint (light pages, resumable uploads).
- `ruri-bot/PROBLEM.md` §8 Q5: whether borrower data may go to a cloud model is **still open**. This is the basis for keeping "synthetic data only".
- `ruri-bot/prototype/README.md`: run modes `live`, `offline` and `none`. "Not in the prototype: auth, storage, resumable uploads…"
- `ruri-bot/chat.md` (build session): the model only reads documents and `policy.yaml` decides what is required. Haiku was chosen for cost. The production stack was explicitly not chosen yet.
- Code: `ruri-bot/prototype/app.py:31-35`: policy loaded at import. `MAX_BYTES=10MB` per file and 12 files, which exceeds Vercel's 4.5 MB request-body limit.
- Code: `app.py:101-108` `read_live`: Anthropic client has no timeout or retry settings.
- Code: `app.py:119-129` `clean`: `bool("false")` is `True`. A non-string `name_on_document` or date passes through, and `names_match`/`parse_date` then raise outside the per-file `try` (`app.py:269`). That is a 500 for the whole check.
- Code: `app.py:236-272` `/check`: `async def` doing blocking thread-pool work on the event loop. Uses `date.today()`, which is UTC on Vercel, not PH time.
- Code: `app.py:55` `FastAPI(...)` exposes `/docs` and `/openapi.json` publicly.
- Code: `static/index.html:115-131` `run()`: calls `r.json()` on every response, so a non-JSON 413/500/504 from Vercel shows "Unexpected token…".
- Code: `check_samples.py:17-18`: builds the `/check` multipart by hand. It's coupled to the form fields.
- Repo: no `.gitignore`. `__pycache__/app.cpython-315.pyc` and `ruri-bot/.DS_Store` are tracked. Local `.venv` is Python 3.15 and requirements are unpinned.
- Vercel docs (search via the Vercel MCP): FastAPI zero-config detects `app.py` → `app`. `.python-version` sets the runtime. `vercel.json` `functions["app.py"].maxDuration` and `excludeFiles`. `public/` is served by the CDN. The Neon Marketplace integration injects `DATABASE_URL` per environment.
- Tools on this machine: `uv`, `gh` (authenticated) and `psql` are present. The `vercel` and `neonctl` CLIs are not installed. The Vercel MCP is connected in Claude. The Neon and GitHub MCPs are **not** connected yet.
- No graph (`graphify-out/` absent). The repo is ~600 lines, so grep was enough.

## Options
The one real design choice is how uploads get past Vercel's 4.5 MB request body limit.

| Option | Cost | Time | Risk | Maintenance | Compliance |
|---|---|---|---|---|---|
| A. Client-side downscale to 1568 px JPEG + 4 MB total cap, one `/check` request | none | S | Large PDFs rejected with a clear message | Low | Files never stored |
| B. One request per document (`/read`), results kept in Neon, then `/evaluate` | none | M | More endpoints and state; resumable | Medium | Extractions stored mid-flow |
| C. Vercel Blob client uploads, server fetches | Blob storage | M | Larger surface | Medium | **Stores documents at rest**, which contradicts D3 |

**Recommendation:** A. The server already downscales to 1568 px (`app.py:35`), so doing it in the browser changes nothing about reading quality. It also cuts upload size on weak connections, which is the PROBLEM.md constraint. B is the right move when "resumable uploads" becomes a feature; it's deferred. **Chosen:** A (CTO call; one sensible option for hardening. `/audit-plan` may challenge).

## Decisions
- **D1 MCP scope = ops only.** GitHub, Neon and Vercel MCPs (or `gh`/CLI fallbacks) provision and operate. The app exposes no MCP server. *(user, 2026-11-26)*
- **D2 Access = public, no login, caps ready.** *(user, 2026-11-26)* **CTO pushback, recorded:** a public URL invites real borrower uploads. In live mode those go to a cloud model while PROBLEM.md §8 Q5 is unresolved, and names land in Neon. Hence D18: production runs offline until Q5 is approved. The guards below are built now and protect live mode once it's enabled:
  - A required "synthetic test documents only" acknowledgement (UI checkbox, plus a server check that `synthetic_ack=1` is present) and a visible data notice. **This is an acknowledgement, not enforcement.** Any caller can send `synthetic_ack=1` with real files. Only D18 keeps real data away from the cloud model.
  - A global cap `DAILY_DOC_CAP` (default 300 documents per rolling 24 h) and a per-client cap `IP_HOURLY_DOC_CAP` (default 36 per rolling hour), counted in Neon. The daily cap applies in live mode only. The per-client cap applies in live mode **and in every mode on Vercel** (D19).
  - An **Anthropic workspace spend limit** set in the Anthropic Console. It's the hard backstop if the app's cap has a bug. Set it when live mode is enabled (D18).
  - **Preview deployments get no `ANTHROPIC_API_KEY`.** They run `DEMO_OFFLINE=1`, so per-PR public URLs can't spend.
- **D3 Neon stores an audit log, not files.** One `checks` row per check: applicant, per-document extraction, gap result, mode, model, `policy_sha`, `prompt_sha`, salted client hash, doc count, status, timestamp. *(user, 2026-11-26)* **Retention** *(audit 2026-11-30)*: rows older than 30 days are deleted by a **daily Vercel Cron** (`GET /cron/purge` at `0 18 * * *` UTC, 02:00 PH, authenticated with `CRON_SECRET`). Each check still purges too, as a fallback. Worst case: a daily cadence plus Hobby's within-the-hour firing gives about 31 days 1 h. **Disclosed: "normally within 32 days"**, which leaves a margin for one late run. It is conditional on the runs succeeding (D24), so it's never stated as a guarantee. Vercel runs crons on production only. Preview DB branches are deleted with their Git branch (08 step 2). 08 checks that the cron runs.
- **D4 Commands** = pytest (offline, TestClient; DB tests skip without `TEST_DATABASE_URL`) + compileall. The same steps run in GitHub Actions with a Postgres service. *(user, 2026-11-26)*
- **D5 Delivery = `local`.** There's no Jira key or TASKS.md, so no units. Prompts run in order on the current branch. Vercel/GitHub PR previews still work whenever the user pushes.
- **D6 Fail closed on Vercel.** When `VERCEL_ENV` is set and mode is `live`, a missing `DATABASE_URL`/`IP_HASH_SALT` or a DB connection failure returns 503. Caps can't be enforced without the DB. Locally (no `VERCEL_ENV`) the app runs without the DB, as today.
- **D7 Exact caps under concurrency.** The usage count and the row insert run in one transaction behind `pg_advisory_xact_lock`, so concurrent requests can't overshoot.
- **D8 Runtime = Python 3.12** via `.python-version`. Pinned `requirements.txt`. Local `.venv` rebuilt on 3.12 with `uv` so local matches Vercel and CI.
- **D9 Region = Vercel `sin1` + Neon `aws-ap-southeast-1` (Singapore)**, the closest to PH users. Keeping both in one region avoids a cross-ocean DB round trip.
- **D10 Time budget.** Anthropic client `timeout=25s, max_retries=1`. Thread pool 6 workers (12 docs = 2 waves). `maxDuration=120` s.
- **D11 Use the PH date for rules.** `date.today()` → today in UTC+8 (fixed offset; PH has no DST, and it needs no tzdata).
- **D12 Branch protection is best-effort** *(audit)*. The repo is private, and a free GitHub plan can't enforce required checks on private repos. If 08 step 7 is refused, CI is advisory until the plan is upgraded or the repo goes public. That's the user's call; don't flip visibility silently.
- **D13 Previews are protected** *(audit)*. Vercel Authentication guards preview deployments by default. Smoke-test previews with GET requests through Vercel MCP `web_fetch_vercel_url`: `/status` lists `samples` (proves `samples/` is bundled) and `/` returns 200 + CSP (proves `static/`). The POST `check_samples.py` runs against production only.
- **D14 Accurate data notice** *(audit, DPA transparency)*. The page and README say documents are sent to Anthropic's Claude API and processed under its API data terms; **this app** does not store them. Never "not stored" unqualified.
- **D15 No unsalted IP hashes on Vercel** *(audit)*. Missing `IP_HASH_SALT` on Vercel: live → 503 (D6); offline → skip the audit row and log a warning.
- **D16 Accepted trade-off** *(audit)*: with no files stored (D3), a check isn't byte-for-byte reproducible (PROBLEM.md §6). The model id, `policy_sha`, `prompt_sha` and extractions are kept.
- **D17 Vercel plan tier** *(audit)*: Hobby is non-commercial only. Confirm Hobby vs Pro with the user before 08 creates the project.
- **D18 Production runs offline until cloud processing is approved** *(audit 2026-11-30, BLOCK)*. Production is configured like a preview: `DEMO_OFFLINE=1`, no `ANTHROPIC_API_KEY`. Offline mode answers from the `samples/*.json` sidecars. Any other uploaded file comes back unreadable (`read_offline`), so nothing goes to a cloud model. The applicant name typed in the form and the uploaded file names still land in the audit row, and the notice says so. **Server enforcement:** on Vercel, live mode also needs `LIVE_PROCESSING_APPROVED=1`. Without it, `/check` returns 503 before any read or DB call, so a key added to Production by mistake can't turn live mode on. **Enabling live mode** (08 "Enable live mode later") needs:
  - PROBLEM.md §8 Q5 answered "yes"
  - the approver and the date in this plan's Log
  - the notice, README and CLAUDE.md constraint updated so they no longer say "synthetic only"

  After that the user sets the key and the flag, and the spend limit, caps and cap proof (08) apply. Until then: offline in production, with no exceptions.
- **D19 Offline production is capped per client** *(re-audit 2026-11-30)*. With production offline (D18), a live-only cap left the public `/check` free to write audit rows without limit. `IP_HOURLY_DOC_CAP` (default 36 docs per rolling hour) therefore applies in every mode on Vercel, and `reserve_check` counts that client's rows in every mode. The daily cap stays live-only, so offline traffic can't use up a future live budget. Off Vercel in offline mode no cap applies (local dev is unchanged).
- **D20 Offline on Vercel degrades, it doesn't fail** *(re-audit 2026-11-30)*. A DB error in offline mode on Vercel (for example a Neon preview branch made before the migration) logs `audit skipped: <ErrorType>` and returns the check with `check_id` None. Live mode still fails closed (D6). 08 runs the migration before the Vercel project exists (step 2b), and 08 step 9's row check catches a production audit that is silently skipped.
- **D21 Vercel detection is verified** *(re-audit 2026-11-30)*. D6, D15 and D18 key off `VERCEL_ENV`. Vercel only sets it when "Automatically expose System Environment Variables" is on, so 08 step 3 confirms that setting.
- **D22 Accepted:** the 32-day figure assumes each daily purge succeeds. A failed run isn't retried until the next day. The README tells the operator to re-run it from the dashboard. D24 makes the disclosure say so.
- **D23 R6 narrowed; a platform limiter backs offline production** *(Codex audit 2026-11-30, BLOCK)*. R6 promised a daily and a per-client cap, but offline production has no daily cap (D2/D19). It also has no cap at all when Neon errors (D20) or the salt is missing (D15). The fix Codex proposed first was rejected:
  - Refusing in the app (a 429 or a 503) still costs a Vercel invocation, so app-level limits can't bound invocation cost.
  - A global offline daily cap would let one caller close the demo for everyone.
  - Failing closed on a Neon outage would reverse D20.

  Instead, R6 states what each mode enforces. 08 adds a **Vercel Firewall rate-limit rule** on `POST /check`: keyed by client IP, a fixed 60 s window, 10 requests, and the 429 action. It acts before the function runs, so it holds during Neon or salt outages and in every mode. Offline mode never calls a model, so the remaining exposure is Vercel invocations and Neon storage. The rule bounds invocations per IP. The client cap bounds rows per IP while the DB is up, and no rows are written while it's down. If the account's plan tier doesn't offer rate-limit rules, 08 records "Firewall rate limit unavailable on <tier>" in the Log. R6 then rests on the client cap, and the user decides whether to upgrade before sharing the URL.
- **D24 Retention is disclosed as conditional** *(Codex audit 2026-11-30, BLOCK)*. Nothing watches the cron after go-live (Hobby keeps logs for 1 h, and there's no alert), so "at most 32 days" isn't guaranteed. The notice (04), the README and the CLAUDE.md constraint (07) say instead: a daily job deletes rows after 30 days, normally within 32; if a run fails, rows stay until a later run succeeds. No alerting is added, since a second scheduler (GitHub Actions) would be new scope.

**Assumptions:** (for `/audit-plan` to challenge)
- Vercel rejects request bodies above **4.5 MB** before the app runs, so the app caps the total at **4,000,000 bytes** to leave room for multipart overhead.
- `VERCEL_ENV` is present at runtime on every Vercel deployment, provided system env vars are exposed (D21; Vercel docs: available at both build and runtime).
- On Vercel, `x-real-ip` is set by the platform and can't be spoofed by the client. Fallback order: `x-real-ip` → first `x-forwarded-for` → `request.client.host`.
- The Vercel FastAPI preset bundles `static/` and `samples/` into the function by default (`/` reads `static/index.html` and `use_samples` reads `samples/*.png`). Verified by the preview smoke test in prompt 08.
- Vercel Hobby allows one function region (`"regions": ["sin1"]`) and `maxDuration` 120 under Fluid compute.
- The Neon Marketplace integration exposes `DATABASE_URL` (pooled) and `DATABASE_URL_UNPOOLED`. The app uses the pooled one; `migrate.py` prefers the unpooled one.
- `psycopg[binary]` 3.x has wheels for CPython 3.12 (it does for macOS arm64 and manylinux).
- Rebuilding `ruri-bot/prototype/.venv` (untracked) on 3.12 is acceptable. The user's current 3.15 venv is replaced.
- The GitHub repo is **private** (`gh repo view` → PRIVATE, checked 2026-11-26). Nothing secret is committed; `.env.example` holds names only.

**Non-goals:** auth or login; an MCP server inside the app; storing documents (Blob); resumable or per-document uploads (Option B); cash-flow, cross-checks, LOS data (PROBLEM.md v2); moving the app out of `ruri-bot/prototype/`; a custom domain; Filipino-language output; WAF rules beyond the one `POST /check` rate limit (D23); purge alerting (D24); changing `policy.yaml` or the extraction prompt text.

## Change list
Paths are relative to the repo root. `P/` = `ruri-bot/prototype/`.

| File | Action | Why | Req | Prompt |
|---|---|---|---|---|
| `.gitignore` | C | Stop tracking venv, pyc, .DS_Store, .env*, .vercel | R1, R4 | 01 |
| `P/__pycache__/app.cpython-315.pyc`, `ruri-bot/.DS_Store` | D (untrack) | Build junk in git | R4 | 01 |
| `P/.python-version` | C | Pin the Vercel and CI runtime to 3.12 | R2, D8 | 01 |
| `P/requirements.txt` | M | Pin exact versions (01); add `psycopg[binary]` (03) | R1, R3 | 01, 03 |
| `P/requirements-dev.txt` | C | pytest and the TestClient dependency | R1, D4 | 01 |
| `P/tests/conftest.py`, `P/tests/test_app.py` | C | Offline baseline: sample set, errors, name matching | R1, D4 | 01 |
| `P/app.py` | M | Coercion, PH date, timeouts, upload cap, headers, no docs, JSON 500, hashes, threadpool | R1 | 02 |
| `P/tests/test_hardening.py` | C | Tests for each hardening change | R1 | 02 |
| `P/db/001_checks.sql` | C | `checks` table + indexes | R3 | 03 |
| `P/db.py` | C | Connect, `reserve_check` (lock + caps + insert; the client cap counts all modes, D19), `finish_check`, `purge` | R3, R6 | 03 |
| `P/migrate.py` | C | Applies `db/*.sql` in order, records them in `schema_migrations` | R3, R5 | 03 |
| `P/tests/test_db.py` | C | DB tests (skip without `TEST_DATABASE_URL`) | R3 | 03 |
| `P/static/index.html` | M | Ack checkbox + notice, client downscale, size precheck, non-JSON errors, reference id | R1, R6 | 04 |
| `P/app.py` | M | Wire ack, live gate, caps, audit and fail-closed into `/check`; return `check_id`; add `GET /cron/purge` | R3, R6, D3, D6, D18 | 05 |
| `P/check_samples.py` | M | Send `synthetic_ack=1` | R6 | 05 |
| `P/tests/test_app.py` | M | Send `synthetic_ack=1` in existing tests | R6 | 05 |
| `P/tests/test_caps.py` | C | Ack, live gate (503), caps (429, including the offline client cap), fail-closed (503), offline DB-error degrade, audit row, cron purge auth | R3, R6, D3, D18, D19, D20 | 05 |
| `P/tests/conftest.py` | M | Clear `LIVE_PROCESSING_APPROVED`, `CRON_SECRET` and the cap env vars in the autouse fixture | R6 | 05 |
| `P/vercel.json` | C | `sin1`, `maxDuration` 120, exclude `tests/**` from the bundle, daily `crons` purge | R2, D3, D9, D10 | 06 |
| `.github/workflows/ci.yml` | C | PR/main CI: Python 3.12, Postgres service, migrate, pytest | R4 | 06 |
| `P/.env.example` | C | Env var names (no values) | R2, R5 | 06 |
| `P/README.md` | M | Deploy, env vars, caps, data handling, ops runbook | R2, R5 | 07 |
| `CLAUDE.md` | C | Project profile: Commands, High-stakes paths, Hidden coupling | D4 (workflow §1) | 07 |
| — (cloud resources, no repo files) | — | Neon project, migration, Vercel project + env, Firewall rate-limit rule on `POST /check` (D23), Anthropic limit, branch protection, smoke test | R2–R6 | 08 |

## Blast radius
**Risk:** medium. The codebase is tiny and greenfield, with no existing data. The real exposure is operational: a public, unauthenticated endpoint that spends money and receives personal data (D2).

| Affected | Kind | Via | Breaks? | Mitigation |
|---|---|---|---|---|
| `check_samples.py` | Non-graph (HTTP form contract) | `/check` fields | **Yes** once `synthetic_ack` is required (05) | 05 adds the field |
| `static/index.html` `run()` | Direct (HTTP contract) | `/check` fields and status codes | **Yes** for ack/429/413 | 04 runs **before** 05 and sends `synthetic_ack=1` (ignored until 05) |
| `tests/test_app.py` (from 01) | Direct | `/check` | Yes when ack is required | 05 updates it |
| `/check` response JSON | HTTP contract | Additive `check_id`, `policy_sha`, `prompt_sha` | No: additive. UI and check_samples ignore unknown keys | — |
| Uploads > 4 MB total | Behaviour | `MAX_TOTAL_BYTES` (02) | Rejects large uncompressed photo sets between 02 and 04 (local only) | 04's client downscale; clear 413 message |
| `samples/expected.json` | Non-graph | Rules + PH date | No. Statuses don't depend on a ±1-day date shift. Sidecar booleans are real `true`/`false` | 01 baseline test pins it |
| `clean()` stricter coercion | Direct (`read_one`, `evaluate`) | Model output | No for valid output. Malformed values become `None`/`False` instead of crashing | 02 tests |
| `generate_samples.py` | — | Unchanged | No | — |
| `.venv` (untracked) | Local env | Rebuilt on 3.12 | README commands unchanged (`.venv/bin/...`) | 01 |
| Env keys | Non-graph | `ANTHROPIC_API_KEY`, `DEMO_OFFLINE`, `CASE_MODEL`, new `DATABASE_URL`, `DATABASE_URL_UNPOOLED`, `IP_HASH_SALT`, `DAILY_DOC_CAP`, `IP_HOURLY_DOC_CAP`, `LIVE_PROCESSING_APPROVED`, `CRON_SECRET`, platform `VERCEL_ENV` | Must match across `app.py`, `db.py`, `.env.example`, README, Vercel env, CI | 06/07 list them; 08 sets them |
| `vercel.json` `crons[].path` ↔ `/cron/purge` route | Non-graph (audit 2026-11-30) | Path string | A renamed route means the cron 404s and retention silently exceeds 32 days | 05 test pins the route; 08 checks the cron ran in the runtime logs |
| Data notice (UI, README) ↔ mode | Non-graph (audit 2026-11-30) | `/status` `mode` picks the notice text | A notice that doesn't match the mode misstates data handling (DPA) | 04 picks the text from `/status`; D18 enablement updates both |
| DB table `checks`, `schema_migrations` | Non-graph | `db.py` SQL ↔ `db/001_checks.sql` | New, so nothing else reads them | 03 tests run against the real schema |
| Vercel bundle | Platform | `vercel.json` `excludeFiles` | Excluding `static/` or `samples/` would break `/` and the sample button | 06 excludes only `tests/**`; 08 smoke-tests both |
| `static/index.html:95` `/status` fetch | Direct (missed; audit) | unguarded `r.json()` | A non-JSON/500 `/status` hides the banner silently | 04 change 6 guards it |
| 500 responses | Platform (missed; audit) | Starlette `ServerErrorMiddleware` is outside the http middleware | Security headers missing on 500s | 02 sets them in the 500 handler too |
| GitHub branch protection | Ops (missed; audit) | Repo is private | Required checks may be unavailable | D12 |
| Preview smoke test | Ops (missed; audit) | Vercel Authentication on previews | `check_samples.py <preview>` would 401 | D13 |
| Offline-on-Vercel DB error | Behaviour (missed; re-audit) | Neon preview branch made before the migration; DB down | Unspecified, so it would likely be a 500 on every check | D20: log and continue; 08 step 2b migrates first |
| Offline production with no cap | Abuse (missed; re-audit) | Caps were live-only and production is offline | Unlimited audit-row writes | D19: the client cap applies in every mode on Vercel |
| `VERCEL_ENV` exposure | Platform (missed; re-audit) | The project's system-env setting | Guards silently off | D21: 08 step 3 checks it |
| `/cron/purge` bearer compare | Direct (missed; re-audit) | `hmac.compare_digest` on non-ASCII `str` raises `TypeError` | A junk header gets a 500, not a 401 | 05 compares bytes, with a test |
| Uploaded file names in `result` | Data (missed; re-audit) | `docs` keys are filenames (`app.py:256,263-267`) | PII stored but not disclosed | 04/07 notices name file names |
| Offline production during a Neon or salt outage | Abuse (Codex audit 2026-11-30) | D20/D15 skip `reserve_check`, so no cap applies | Uncapped invocations (no rows are written) | D23: the Firewall rate-limit rule on `POST /check` (08 step 4b) |
| Retention disclosure ↔ cron success | Data (Codex audit 2026-11-30) | A failed daily purge isn't retried or alerted | A hard "at most 32 days" would be untrue after a failure | D24: conditional wording in 04 and 07 |

**Known risks in the touched area:**
- PROBLEM.md §6/§8 Q5: cloud-model processing of borrower data is **unapproved**. The `synthetic_ack` checkbox can't enforce synthetic-only data, so production runs **offline** and live mode is server-gated until approval (D18).
- Extraction accuracy on real photos is untested (chat.md: "the live Claude call… untested"). The first live run is the real test.
- `policy.yaml` clause IDs are placeholders and must not be presented as real policy. The UI note stays.

## Prompts
| # | Title | Unit | Model | Effort | Depends | Group | Files |
|---|---|---|---|---|---|---|---|
| 01 | Test baseline, pinning, repo hygiene | — | sonnet | medium | — | A | `.gitignore`, `P/.python-version`, `P/requirements*.txt`, `P/tests/conftest.py`, `P/tests/test_app.py`; untrack 2 files |
| 02 | App hardening (no DB) | — | sonnet | high | 01 | B | `P/app.py`, `P/tests/test_hardening.py` |
| 03 | Neon data layer + migration | — | sonnet | high | 01 | C | `P/db/001_checks.sql`, `P/db.py`, `P/migrate.py`, `P/tests/test_db.py`, `P/requirements.txt` |
| 04 | UI hardening | — | sonnet | medium | 02 | D | `P/static/index.html`, `P/tests/test_hardening.py` |
| 05 | Wire ack, caps, audit, fail-closed into `/check` | — | **opus** | high | 02, 03, 04 | E | `P/app.py`, `P/check_samples.py`, `P/tests/test_app.py`, `P/tests/test_caps.py`, `P/tests/conftest.py` |
| 06 | Vercel config + GitHub CI | — | sonnet | medium | 05 | F | `P/vercel.json`, `.github/workflows/ci.yml`, `P/.env.example` |
| 07 | Docs + project profile | — | haiku | low | 06 | G | `P/README.md`, `CLAUDE.md` |
| 08 | Go live via MCPs (interactive ops) | — | sonnet | medium | 07 | H | none (cloud resources) |

Every prompt runs sequentially: they share `app.py`, `requirements.txt`, the tests and the venv. 02 and 03 have disjoint files but share the venv and test run, so they stay in separate groups.

- **05 → opus:** it's the cost and abuse gate and the fail-closed logic on a public, unauthenticated endpoint that receives personal data. A wrong branch spends money or logs PII without the guards.
- **08 is interactive:** run it in the main session, not as a subagent. Every outward action (creating cloud resources, setting secrets, branch protection) needs the user's confirmation.

## End-to-end verification
```bash
cd ruri-bot/prototype
# ## Commands (D4)
.venv/bin/python -m pytest -q
.venv/bin/python -m compileall -q -x '\.venv' .

# R1: offline sample set end to end through a real server
DEMO_OFFLINE=1 .venv/bin/uvicorn app:app --port 8000 &  SERVER=$!; sleep 2
.venv/bin/python check_samples.py                 # PASS
curl -s -o /dev/null -w '%{http_code}\n' localhost:8000/docs           # 404
curl -sI localhost:8000/ | grep -i -e content-security-policy -e x-content-type-options
kill $SERVER

# R3/R6: DB-backed tests against a throwaway Postgres (local, or a Neon dev branch)
TEST_DATABASE_URL="$TEST_DATABASE_URL" .venv/bin/python -m pytest -q tests/test_db.py tests/test_caps.py   # none skipped

# R4: CI green on the PR, and required on main
gh run list --workflow ci.yml --limit 1
gh api repos/alessandrocruz5/amihan-inclusive-payments/branches/main/protection --jq '.required_status_checks.contexts'   # only if the GitHub plan allows protection on private repos (D12)

# R2/R5: live URL (after 08). Production is offline until D18 approval
.venv/bin/python check_samples.py https://<prod-domain>            # PASS, mode=offline
curl -s https://<prod-domain>/status                              # mode offline, policy_sha present
curl -s -o /dev/null -w '%{http_code}\n' https://<prod-domain>/docs   # 404
curl -s -o /dev/null -w '%{http_code}\n' https://<prod-domain>/cron/purge   # 401 (no CRON_SECRET bearer)
# R6/D23: Vercel MCP get_firewall_config → a rate-limit rule on POST /check (or the Log records it unavailable on this tier)
# D3: the daily purge ran: Vercel MCP get_runtime_logs, production, query "purge deleted", since 24h → ≥1 entry
# errors: Vercel MCP get_runtime_errors, since 24h → no clusters (or only expected 4xx)
# preview is protected (D13): Vercel MCP web_fetch_vercel_url <preview>/status → mode offline, six samples listed
```

## Rollback
- **App:** Vercel instant rollback to the previous production deployment (Vercel MCP `request_rollback`). Or `git revert` the commits and push.
- **Stop spending immediately** (only relevant once D18 has enabled live mode): remove `ANTHROPIC_API_KEY` and `LIVE_PROCESSING_APPROVED` from Production and set `DEMO_OFFLINE=1`, then redeploy. The app falls back to offline mode. The Anthropic Console spend limit is the backstop.
- **DB:** `DROP TABLE checks; DROP TABLE schema_migrations;` Nothing else uses them. Or delete the Neon project.
- **Repo hygiene (01):** revert `.gitignore` and re-add the untracked files if ever needed.

## Log
- 2026-11-26: planned
- 2026-11-26: paths updated for the `sandro-proposal/` → `ruri-bot/` rename (commit 00b9aa1)
- 2026-11-26: audited (PASS-WITH-CHANGES), 12 fixes applied (5 FIX + 7 NOTE); 1 NOTE recorded as a decision (D16)
- 2026-11-30: Codex audit (BLOCK) applied:
  - BLOCK → D18: production offline plus a server live gate. The checkbox is reclassified as an acknowledgement.
  - FIX → D3: daily cron purge, 32-day disclosed maximum.
  - FIX → 08: `get_runtime_errors` added to the tool list, with how to read it. The tool exists, so the "undefined" claim is disputed; the missing listing was real.
  - Touched 04 (notice), 05, 06 (cron + env), 07 and 08.
- 2026-11-30: re-audited (Claude `/audit-plan`, PASS-WITH-CHANGES), 11 fixes applied (3 FIX + 8 NOTE):
  - D19 offline client cap (03 SQL, 05).
  - D20 offline DB-error degrade (05), with the migration moved before the Vercel project (08 step 2b).
  - D21 system-env check (08).
  - Byte-wise bearer compare (05), file names disclosed (04, 07), conftest env list (05), migrate assertion (03), `IP_HASH_SALT` wording (06), 04 landmarks, `raise_server_exceptions` (05).
  - D22 accepted (retention assumes the cron succeeds; the README gives the manual re-run).
- 2026-11-30: applied Codex audit (2 applied, 0 disputed). Both BLOCKs were accepted:
  - BLOCK 1 → D23 via Codex's alternative fix: R6 narrowed per mode, plus a Firewall rate-limit rule on `POST /check` (08 step 4b, with a proof in step 9). Codex's first fix was rejected with reasons (see D23).
  - BLOCK 2 → D24: conditional "normally within 32 days" wording in 04 (both notices and the test), 05, 06 and 07 (README, CLAUDE.md, Done-when grep).
  - Status stays `audited`.
- 2026-11-30: build started; rollback point f007dbd (main, local delivery)
- 2026-11-30: 01 done (sonnet, 0 retries): Python 3.12 venv, 6 runtime deps pinned, .gitignore, 2 junk files untracked, 11 offline tests pass; app.py untouched
- 2026-11-30: 02 done (sonnet, 0 retries): app.py hardened (strict clean, PH date, 25s/1-retry timeout, 4 MB total cap with 413, docs hidden, security headers incl. on 500s, JSON 500 handler, policy/prompt SHAs, run_in_threadpool); 11 new tests, 22 pass; check_samples PASS. Existing app title kept (plan landmark had a shortened one).
- 2026-11-30: 03 done (sonnet, 0 retries, run in-session): db.py (reserve_check under pg_advisory_xact_lock, finish_check, purge), db/001_checks.sql, migrate.py, tests/test_db.py, psycopg[binary]==3.3.9 pinned. 22 pass + 6 DB tests pass against a throwaway local Postgres 18 (5 repeat runs, concurrency test stable); migrate prints applied, then up to date; exit 2 without a URL. app.py untouched by 03; throwaway DBs dropped.
- 2026-11-30: 04 done (sonnet, 0 retries, run in-session): index.html has ack checkbox + mode-dependent notice (D14/D24 wording), shrink() to 1568px/JPEG .85, 4 MB precheck, text→JSON.parse error mapping (413/429/504), guarded /status, Reference id; sample button ticks ack; synthetic_ack=1 always sent. 1 new test; 23 pass (1 DB skip), node --check OK. Manual browser check (5 MB JPEG, offline server) not run.
- 2026-11-30: 05 done (opus, 0 retries, run in-session): /check has the D18 live gate, a required ack (400), D6/D15/D19/D20 audit and caps through db.py in the thread pool, 429s with Retry-After, finish_check done/failed, and check_id. GET /cron/purge uses a byte-wise bearer compare. 29 new tests; 59 pass with none skipped against a throwaway Postgres 18. check_samples PASS; a curl without the ack returns 400. Two deviations, pending user OK: (1) tests/test_hardening.py (from 02, not in 05's files) needed synthetic_ack on 4 POSTs; (2) the app logger is set to INFO, with a stream handler when root has none, because without it `log.info("purge deleted …")` is dropped (lastResort only emits WARNING+) and 08's runtime-log check would find nothing. Verified the line prints under uvicorn. UI browser check not run: unticked, the page blocks client-side before any request (04 behaviour); the server 400 was verified by curl.
- 2026-11-30: 06 done (sonnet, 0 retries, run in-session): vercel.json (sin1, maxDuration 120, daily purge cron), .github/workflows/ci.yml (postgres:16 service, migrate, pytest with TEST_DATABASE_URL, compileall), .env.example (11 names, no values, every env var the code reads is listed). Done-when green: 52 pass, 2 DB tests skipped without TEST_DATABASE_URL. CI itself is proven by the first PR run in 08.
- 2026-11-30: 07 done (haiku, 0 retries, run in-session): ruri-bot/prototype/README.md rewritten (data handling per D14/D18/D24, uv bootstrap, check_samples URL arg, Tests, Deploy, Enabling live mode, Cost and abuse controls, Operations and rollback); repo-root CLAUDE.md created with the 6 profile headings. Done-when green: 6 headings; no unconditional retention wording; "within 32 days" present; pytest 52 pass, 2 DB skipped. Facts checked against app.py, check_samples.py, .env.example and vercel.json.
