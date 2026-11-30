---
type: prompt
plan: "[[2026-11-26-mvp-hardening]]"
id: 08
unit:
status: todo
model: sonnet
effort: medium
depends_on: [07]
parallel_group: H
files:
  create: []
  modify: []
  delete: []
---
# 08 · Go live via MCPs (interactive ops)

> **Run this in the main session, not as a subagent.** Every step creates or changes cloud resources, sets
> secrets or changes repo settings. Confirm each one with the user before running it. Never print secret
> values (API keys, connection strings, the salt).

## Task
Provision Neon and Vercel, wire GitHub, set the env vars and apply the migration. Then smoke-test preview and
production and check the daily purge cron. Report the live URL and the evidence for each check.

**Production goes live in offline mode (plan D18).** Cloud processing of borrower data is unapproved
(PROBLEM.md §8 Q5), and the `synthetic_ack` checkbox can't stop real uploads. So production gets **no**
`ANTHROPIC_API_KEY` and no `LIVE_PROCESSING_APPROVED`. Don't run "Enable live mode later" unless the user shows
that Q5 is approved and asks for it.

## Context
- Repo: `/Users/alessandrocruz/Code/talino-fintech-foundry/amihan-inclusive-payments`, GitHub
  `alessandrocruz5/amihan-inclusive-payments`, branch `main`. App dir / Vercel Root Directory:
  `ruri-bot/prototype`. `vercel.json` there sets `sin1` and `maxDuration` 120.
- Delivery is `local`: prompts 01–07 leave changes uncommitted. **The user commits and pushes** (or asks
  Claude to). Vercel deploys from GitHub, so nothing goes live until the code is on GitHub.
- MCPs: the **Vercel MCP** is connected in Claude (`mcp__claude_ai_Vercel__*`: `create_git_project`,
  `create_project_env`, `list_deployments`, `get_deployment`, `get_runtime_errors`, `get_runtime_logs`,
  `get_firewall_config`, `update_firewall_config`, `request_rollback`, `web_fetch_vercel_url`). Both log tools need `projectId` and `teamId`; get them from
  `create_git_project`'s result or `list_projects`/`list_teams`, and never guess them.
  - `get_runtime_errors(projectId, teamId, since)` returns **pre-aggregated error clusters**: error name, count,
    affected routes, a sample message, first/last seen. The max window is 7 days.
  - `get_runtime_logs(projectId, teamId, environment, level, query, since, group_by)` returns individual log
    records. Hobby keeps only **1 hour** of runtime logs, so check soon after the event you're verifying. The **Neon MCP** is not connected yet. Offer
  `claude mcp add --transport http neon https://mcp.neon.tech/mcp` (OAuth in an interactive session), or
  install Neon through the Vercel Marketplace in the dashboard. The **GitHub MCP** is optional; `gh` is
  installed and authenticated.
- Env vars (names in `.env.example`):

| Var | Production | Preview |
|---|---|---|
| `ANTHROPIC_API_KEY` | **not set** until D18 approval (then the user pastes it into Vercel; never through chat) | **not set** |
| `LIVE_PROCESSING_APPROVED` | **not set** until D18 approval (then `1`) | **not set** |
| `DEMO_OFFLINE` | `1` (removed only at D18 approval) | `1` |
| `IP_HASH_SALT` | random 32 bytes | random 32 bytes (different) |
| `CRON_SECRET` | random 32 bytes (Vercel sends it as `Authorization: Bearer …` to the cron) | unset (crons don't run on previews) |
| `DAILY_DOC_CAP` / `IP_HOURLY_DOC_CAP` | 300 / 36 (or the user's numbers). The daily cap is inert while offline; the per-client cap applies in every mode on Vercel (D19) | unset (defaults apply: client cap 36) |
| `DATABASE_URL`, `DATABASE_URL_UNPOOLED` | from the Neon integration | from the Neon integration (preview branches) |

### Steps (confirm each)
1. **Code on GitHub:** the user commits 01–07 on a branch and opens a PR (or pushes to `main` if they choose).
   Check that CI runs: `gh run list --workflow ci.yml --limit 1`.
2. **Neon:** create the project in **`aws-ap-southeast-1`**, through the Vercel Marketplace (Neon
   integration, connected to Production + Preview with preview branching) or the Neon MCP. Enable the
   integration's option to delete a preview branch when its Git branch is deleted (Neon free plans cap branches).
   **2b. Migration, before step 3.** Apply `db/001_checks.sql` to the Neon **main** branch now, before any Vercel
   deployment exists. Preview branches are created from main per preview deployment, so a branch made before the
   migration has no `checks` table (05 then skips the audit and logs `audit skipped`). Either the user runs
   `DATABASE_URL_UNPOOLED=<from Neon> .venv/bin/python migrate.py` in a shell (the URL never enters chat), or
   use the Neon MCP `run_sql` with the file's contents and then
   `INSERT INTO schema_migrations(version) VALUES ('001_checks')` (create `schema_migrations` first, as `migrate.py` does).
3. **Vercel project:** First confirm the plan tier with the user: Hobby is non-commercial only, and a client demo may need
   Pro (D17). Then `create_git_project` from the GitHub repo. Framework FastAPI, Root Directory
   `ruri-bot/prototype`. Connect the Neon resource if it wasn't done in step 2.
   **System env vars:** confirm that Settings → Environment Variables → "Automatically expose System Environment
   Variables" is **on** (`get_project`, or the dashboard). D6, D15 and D18 detect Vercel through `VERCEL_ENV`; with
   the setting off, the app behaves as if it were local and those guards are off. If it's off, stop and ask the user.
4. **Env vars:** set them per the table with `create_project_env`. Generate the salts and `CRON_SECRET` locally
   (`python3 -c "import secrets;print(secrets.token_urlsafe(32))"`) and pass them straight to the tool without
   echoing them in chat. Don't set `ANTHROPIC_API_KEY` or `LIVE_PROCESSING_APPROVED` anywhere (D18).
   **4b. Firewall rate limit (D23).** This is the only bound on offline production while Neon or the salt is
   unavailable (D20/D15 skip the caps), and the only limit that acts before the function runs. Read
   `get_firewall_config(projectId, configVersion: "active", teamId)` first, then add one custom rule with
   `update_firewall_config`:
   `{action: "rules.insert", id: null, value: {name: "check rate limit", active: true,
   conditionGroup: [{conditions: [{type: "path", op: "eq", value: "/check"}, {type: "method", op: "eq", value: "POST"}]}],
   action: {mitigate: {action: "rate_limit", rateLimit: {algo: "fixed_window", window: 60, limit: 10, keys: ["ip"], action: "rate_limit"}}}}}`.
   Re-read the active config: the rule is listed and active. If the call is refused because the plan tier lacks
   rate-limit rules, don't retry and don't upgrade. Add the plan Log line "Firewall rate limit unavailable on
   <tier>; R6 offline rests on the client cap (D23)" and ask the user whether to share the URL before upgrading.
5. **Migration check:** the migration ran in step 2b. If a preview deployment's Neon branch was created before it,
   apply the migration to that branch too (or delete the branch and redeploy the preview).
6. **Anthropic spend limit:** deferred to "Enable live mode later". There's no key in production, so there's
   nothing to spend.
7. **Branch protection:** `gh api -X PUT repos/alessandrocruz5/amihan-inclusive-payments/branches/main/protection`
   requiring status check `test`. Use the minimal JSON body:
   `required_status_checks{strict:false,contexts:["test"]}`, `enforce_admins:false`,
   `required_pull_request_reviews:null`, `restrictions:null`. The repo is **private**: on a free GitHub plan this returns 403/404.
   If it does, add the plan Log line "CI advisory, not enforced (D12)". Don't change repo visibility or the GitHub plan
   without the user.
8. **Smoke test the preview** (D13). Previews are behind Vercel Authentication, so use Vercel MCP
   `web_fetch_vercel_url` with **GET** only: `/status` → `mode: offline` and the six `samples` listed (proves
   `samples/` is bundled). `/` → 200 with the CSP header (proves `static/`). `/docs` → 404. Don't run
   `check_samples.py` against the preview; it can't pass the protection.
9. **Production:** after merge, `list_deployments` → READY. `/status` → `mode: offline` with `policy_sha`. If it
   says `live`, stop: a key is set, so remove it (D18).
   - `check_samples.py <prod-url>` → PASS with `mode=offline` (spends nothing).
   - Check that one `checks` row exists (Neon MCP `SELECT status, doc_count, mode FROM checks ORDER BY created_at
     DESC LIMIT 1` → `done`, 6, `offline`). Never select `applicant` into chat.
   - **Runtime errors:** call `get_runtime_errors` with the project's `projectId`/`teamId` and `since: "1h"`. Pass if
     it returns no clusters, or only clusters with routes and timestamps you can explain (for example a 401 on
     `/cron/purge` from your own unauthenticated check). Any other cluster, especially one on `/check` or `/` or one
     whose last-seen time falls inside the smoke test, is a failure. Report its name, count, route and sample
     message.
   - Then confirm with `get_runtime_logs` (`environment: "production"`, `level: ["error","fatal"]`, `since: "1h"`)
     → zero records. Run both within an hour of the smoke test (Hobby log retention).
   - **Rate-limit proof (D23), after the checks above** (it blocks your IP for up to 60 s):
     `for i in $(seq 1 12); do curl -s -o /dev/null -w '%{http_code} ' -X POST <prod-url>/check; done` → the early
     ones are 4xx from the app (no applicant, refused before any DB call), and at least the last two are **429**
     (the smoke test's own POST may share the window). Skip
     this if step 4b recorded the rule as unavailable.
10. **Retention cron (D3):** the project's crons should list `/cron/purge` at `0 18 * * *`. Check `get_project`, or
    the dashboard's Settings → Cron Jobs.
    - `curl -s -o /dev/null -w '%{http_code}' <prod-url>/cron/purge` → **401** (the route is live and refuses
      unauthenticated calls).
    - Trigger one authenticated run: either the dashboard's Cron Jobs "Run" button, or wait for 18:00 UTC. Within the
      hour after it, `get_runtime_logs` (`environment: "production"`, `query: "purge deleted"`, `since: "1h"`)
      shows one `purge deleted N rows` record, and `get_runtime_errors` shows no cluster on `/cron/purge` other
      than your own 401.
    - If it isn't verified in this session, add the plan Log line "cron purge unverified; check runtime logs after
      the next 18:00 UTC run".

### Enable live mode later (only after D18 approval; not part of this go-live)
Prerequisites:
- the user confirms PROBLEM.md §8 Q5 is approved
- the plan Log records who approved it and when
- the notice text (04), README (07) and the CLAUDE.md constraint are updated so they no longer say "synthetic only"

Then, confirming each step:
- **a. Anthropic spend limit:** the user sets a monthly workspace spend limit in the Anthropic Console for the key's
  workspace (manual; there's no MCP).
- **b. Production env:** the user adds `ANTHROPIC_API_KEY` in the dashboard (Production only). Set
  `LIVE_PROCESSING_APPROVED=1` (Production only), remove `DEMO_OFFLINE`, then redeploy.
- **c. Smoke test:** `/status` → `mode: live`. `check_samples.py <prod-url>` → PASS `mode=live` (spends 6 documents).
  The newest `checks` row has `mode = live`. `get_runtime_errors` is checked as in step 9.
- **d. Cap proof (cheap):** temporarily set Production `IP_HOURLY_DOC_CAP=1` and redeploy. A sample-set check
  → 429. Then restore it and redeploy.

## Do not
- Print or paste any secret. Put the Anthropic key on Preview or Development.
- Set `ANTHROPIC_API_KEY` or `LIVE_PROCESSING_APPROVED` on Production before D18 approval, even "just to test".
- Change repo files, except that the user may ask you to commit 01–07.
- Create or switch branches yourself. The user does it, or explicitly asks you to.
- Retry a failed cloud write blindly. Check its state first.

## Done when
- The production URL serves the page with the "Demo mode" notice. `check_samples.py <prod-url>` prints PASS in
  `mode=offline`. `/docs` → 404. The CSP header is present.
- The preview reports `mode: offline` and lists the six samples (via `web_fetch_vercel_url`).
- `gh run list --workflow ci.yml --limit 1` → success. Branch protection requires `test` (or its refusal is reported).
- A `checks` row exists for the production smoke test. `get_runtime_errors` (since 1h) shows no unexplained cluster.
- `/cron/purge` → 401 without auth, and the cron's `purge deleted` log line is seen, or the plan Log records it as
  unverified.
- "Automatically expose System Environment Variables" is on (step 3).
- The `POST /check` Firewall rate-limit rule is active and the 12-request proof ends in 429s (step 4b, step 9), or the
  plan Log records it as unavailable on this tier.
- Production has no `ANTHROPIC_API_KEY` and no `LIVE_PROCESSING_APPROVED`. The spend limit and cap proof are pending
  until D18 approval.
