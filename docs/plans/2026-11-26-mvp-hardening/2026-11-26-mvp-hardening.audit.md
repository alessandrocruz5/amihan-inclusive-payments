# Audit log · 2026-11-26-mvp-hardening

## Audit 2026-11-26: PASS-WITH-CHANGES
Auditor: Claude `/audit-plan` (Opus 5.5), **same session as the planner**. That's a bias risk, so a Codex second opinion is still recommended.
Graph built: none (no `graphify-out/`; the repo is ~600 LOC, so grep was used) · Symbols traversed: 9 (`/check`, `clean`, `read_live`, `read_one`, `evaluate`, `names_match`, `parse_date`, `MAX_BYTES`, `index.html run()`) · Missed blast-radius items: 4

The independent grep confirms the planner's main coupling:
- `/check` form fields: `app.py:237`, `check_samples.py:17-18`, `static/index.html:119-120`.
- Env keys: `app.py:32,59,61` only.
- `MAX_BYTES` is used only at `app.py:34,254-255`.
- `date.today()` is called at `app.py:269` (also `generate_samples.py:19`, which is unaffected).

The non-str crash path is real: `names_match`/`parse_date` are reached through `evaluate` (`app.py:173,176,180`), outside the per-file `try` (`app.py:139`).

| Sev | Check | Finding | Evidence | Fix |
|---|---|---|---|---|
| FIX | Breakage (ops) | The plan assumes the GitHub repo is **public**. It is **private**. Branch protection and rulesets on a private repo need a paid GitHub plan, so prompt 08 step 7 and the E2E `gh api …/protection` line will likely fail. | `gh repo view … --json visibility` → `PRIVATE main` | Correct the assumption. In 08 step 7 and the E2E line, make branch protection conditional ("if the plan allows; otherwise record it as a known gap: CI is advisory, enforced by habit"). Add a Decisions line. Don't flip visibility without the user. |
| FIX | Usability | The preview smoke test can't work as written. New Vercel projects protect preview deployments (Vercel Authentication) by default, so `check_samples.py <preview-url>` and `curl <preview>/status` get 401/redirect, and `check_samples.py` can't send a bypass header. | Vercel docs: "MCP server accessing a protected deployment" and `x-vercel-protection-bypass`. `check_samples.py:19-20` sends no custom headers. | 08 step 8: smoke-test previews with Vercel MCP `web_fetch_vercel_url` (it handles protection), using **GET** only. `/status` lists `samples` (proves `samples/` is bundled, `app.py:233`). `/` returns 200 + CSP (proves `static/`). `/docs` → 404. Run the POST `check_samples.py` against **production** only. Fix the matching E2E line. |
| FIX | Notes & constraints (DPA) | The data notice in 04 says documents "are not stored". They aren't stored **by this app**, but they are sent to and processed by Anthropic under its API data terms. A notice that overstates what happens to personal data is a DPA transparency risk (PROBLEM.md §6: "Data Privacy Act obligations apply"). | `prompts/mvp-hardening-04-ui-hardening.md` change 1 text. The same claim is in 07's README facts. | Reword in 04 and 07: "Documents are sent to Anthropic's Claude API to be read. This app does not store them. Anthropic processes them under its API data terms. The applicant name and the extracted results are kept by this app for 30 days for audit. Don't upload real borrower documents." |
| FIX | Usability | 07's Done-when expects `grep -c '^## ' CLAUDE.md` = **7**, but the specified template has **6** `##` headings (Project, Workflow, Commands, Review constraints, High-stakes paths, Hidden coupling). The prompt would fail its own check. | `prompts/mvp-hardening-07-docs-profile.md` template vs the Done-when block | Change it to `# 6`. |
| FIX | Prompt independence | 05 is underspecified for **offline mode on Vercel with no `IP_HASH_SALT`** (preview). It only defines salt `""` "off Vercel" and 503 for live. The executor has to invent a branch, and an unsalted IPv4 hash can be brute-forced back to the IP. | `prompts/mvp-hardening-05-caps-and-audit.md` §Client identity and D6 bullets | Add: "On Vercel with no `IP_HASH_SALT`: live → 503 (as D6). Offline → skip the audit row entirely (`check_id` None) and log a warning. Never hash with an empty salt on Vercel." Add a test. |
| NOTE | Breakage (missed) | `static/index.html:93` `fetch('/status').then(r => r.json())` has no error path. A 500 or non-JSON `/status` (cold-start DB error, protection page) leaves the banner hidden and the sample button state unknown, silently. | `static/index.html:93-99` | Fold into 04 change 4: guard the `/status` fetch with the same text→JSON parse, and on failure show a neutral banner. |
| NOTE | Breakage (missed) | Security headers from an `@app.middleware("http")` won't be on the 500 responses produced by the `Exception` handler. Starlette's `ServerErrorMiddleware` is outermost and re-raises after responding. | `.venv/.../starlette/middleware/errors.py:127,186` | Accept it (a JSON error body has low exposure), or set the headers inside the 500 handler too. One line in 02. |
| NOTE | Optimization | psycopg 3 server-side prepares a statement after 5 executions. Through Neon's PgBouncer (transaction mode) that is supported now, but it's a classic footgun. Per-request connections make it unlikely to trigger. | `prompts/mvp-hardening-03-neon-data-layer.md` `connect()` | Add `prepare_threshold=None` to `psycopg.connect(...)` in 03. It's free insurance. |
| NOTE | Notes & constraints | PROBLEM.md §6 wants outputs "reproducible". D3 stores model id + `policy_sha` + `prompt_sha` + extraction, but not the files. Exact re-runs are impossible, by the user's choice. | PROBLEM.md §6; plan D3 | Record it as an accepted trade-off in Decisions (no change). |
| NOTE | Business | Vercel **Hobby** is for non-commercial use. A Talino Fintech Foundry client demo may count as commercial, which means Vercel Pro (it also unlocks preview password protection and more). | Plan doesn't name a plan tier; D9 relies on Hobby facts | Decide the tier before go-live (08 step 3). |
| NOTE | Ops | Neon free plans cap branches. The integration's branch-per-preview can exhaust them. | Plan D-list / 08 step 2 | In 08, enable the integration's "delete branch when the Git branch is deleted" option, or turn preview branching off and give previews a separate small DB. |
| NOTE | Usability | 04's Done-when `F="$(mktemp -t uicheck).js"` makes an empty temp file and writes to a different `.js` path, leaving a stray file. | `prompts/mvp-hardening-04-ui-hardening.md` Done when | Use `F=$(mktemp -t uicheck-XXXXXX.js)` or the scratch dir. |
| NOTE | Usability | 02's `today_ph()` test leaves the freezing technique to the executor ("module-level clock or `app.datetime`"). | `prompts/mvp-hardening-02-app-hardening.md` Tests | Specify `def today_ph(now: datetime \| None = None)` so the test passes a fixed UTC datetime. |

**Assumptions checked:**
- Hobby allows any **single** region, so `sin1` is OK. *(Vercel docs: "Hobby plans can select any single region".)*
- Vercel overwrites `x-forwarded-for`, and `x-real-ip` is identical, so neither can be spoofed on Vercel. *(Vercel docs, request headers.)*
- Not re-verified from the docs index:
  - the 4.5 MB body limit (widely documented; the 4 MB cap is conservative, and the UI handles a non-JSON 413 anyway)
  - the Neon integration's variable names (`migrate.py` falls back to `DATABASE_URL`, so a wrong name for the unpooled URL is harmless)
  - Hobby `maxDuration` 120 (verify in 08 with `get_deployment` / the function config)

**Requirements coverage:** R1 → 01, 02, 04 · R2 → 06, 08 · R3 → 03, 05 · R4 → 06, 08 · R5 → 07, 08 · R6 → 04, 05. All are verified by E2E lines (after the preview/branch-protection fixes above).

**Unit shape:** n/a (`local` delivery).

**Bloat estimate:** planned ~17 files / ~850 LOC (about 350 of that is tests). Minimal viable ~11 files / ~450 LOC (without the CLAUDE.md profile, the hardening test file and the concurrency test). The extras trace to D4 (Commands), workflow §1 (profile) and D7 (exact caps), so this is proportionate. No new dependency other than `psycopg[binary]` (needed for R3) and the pytest/httpx dev deps (D4).

**Model cost:** fit is right. 05 on opus is justified (cost and abuse gate plus fail-closed on a public endpoint). 07 on haiku is OK (docs only, verbatim template). 03 on sonnet is acceptable because the lock and cap SQL are fully specified. No downgrades recommended.

Status: applied 2026-11-26: 12 applied (5 FIX + 7 NOTE), 0 disputed; D16 recorded as a decision

## Audit · mvp-hardening · 2026-11-30 · Codex (GPT-6) · BLOCK
Status: applied 2026-11-30 (Claude): 3 applied, 1 partly disputed.
- **BLOCK → plan D18.** Production runs offline (`DEMO_OFFLINE=1`, no key). On Vercel, live mode is
  server-gated on `LIVE_PROCESSING_APPROVED=1` (05). `synthetic_ack` is reclassified as an acknowledgement
  (D2). The notice is mode-aware (04). There is an "Enable live mode later" path (08).
- **FIX → D3.** A daily Vercel Cron `GET /cron/purge` (05, 06) runs alongside the per-check purge, so the
  disclosed maximum is 32 days (04, 07). 08 verifies the cron.
- **FIX → 08 (premise disputed).** `get_runtime_errors` is a real Vercel MCP tool. It returns error clusters,
  and the Vercel MCP's own guidance says to start production error checks with it. The real gap was that 08's
  tool list omitted it and gave no pass/fail reading. Both are added, with `get_runtime_logs` as the
  confirming step.

Graph built: none (no `graphify-out/graph.json`) · Symbols traversed: 9 (`/check`, `read_live`, `read_one`, `evaluate`, `clean`, `names_match`, `parse_date`, `check_samples`, UI `run()`) · Missed blast-radius items: 2

Independent recomputation used source grep because this repository has no graph. `/check` still accepts applicant and arbitrary uploaded files at `ruri-bot/prototype/app.py:236-256`; the browser checkbox is client controlled and its value is only a form field (`prompts/mvp-hardening-04-ui-hardening.md:45-52`, `prompts/mvp-hardening-05-caps-and-audit.md:66-69`). The planned audit row includes applicant and extracted data (`2026-11-26-mvp-hardening.md:65`), and the plan's non-graph coupling around the form, env vars and schema is otherwise accounted for. Two operational/privacy paths are missing from the stated mitigations: synthetic data is not enforceable by the checkbox, and the 30-day purge is only triggered by incoming checks.

| Sev | Check | Finding | Evidence | Fix |
|---|---|---|---|---|
| BLOCK | Notes & constraints / Requirements coverage | The plan says borrower data processing through a cloud model is unapproved and the public app must remain synthetic-only, but the public live `/check` accepts arbitrary uploaded files and `synthetic_ack=1` is a user assertion that any caller can submit. It does not keep real borrower data from reaching Anthropic or being written to Neon. This does not meet the stated data constraint for a public endpoint. | `2026-11-26-mvp-hardening.md:32,60-65,145`; `prompts/mvp-hardening-05-caps-and-audit.md:66-79`; existing `ruri-bot/prototype/app.py:236-256` | Keep public deployment in offline/demo mode and prevent live processing until cloud processing is approved, or obtain an explicit decision that public live processing may accept real data and revise the synthetic-only constraint and notice accordingly. A checkbox alone is not a mitigation. |
| FIX | Notes & constraints / Requirements coverage | “Rows are deleted after 30 days” overstates the specified retention behavior: purge runs opportunistically when another check arrives. An idle deployment can retain rows past 30 days indefinitely. | `2026-11-26-mvp-hardening.md:65`; `prompts/mvp-hardening-05-caps-and-audit.md:70-71`; `prompts/mvp-hardening-07-docs-profile.md:35-38` | Add a scheduled purge with a verifiable cadence, or state clearly that deletion occurs only on a subsequent check and define the maximum retention the system can actually guarantee. Keep the README and UI notice consistent. |
| FIX | Usability | The go-live checklist calls `get_runtime_errors`, but the same prompt's connected Vercel MCP tool list names `get_runtime_logs`; the executor has no defined tool for this step. | `prompts/mvp-hardening-08-go-live.md:32-34,80` | Use the available `get_runtime_logs` tool and state how to inspect it for runtime errors, or identify the correct supported tool. |

**Bloat estimate:** planned ~17 files / ~850 LOC; minimal viable ~11 files / ~450 LOC. The scope is proportionate to the hardening and deployment requirements; no new bloat finding.
**Model cost:** fit is reasonable. 05's `opus` is justified by public endpoint abuse and privacy risk; the other models match the specified implementation or documentation work.

### Prompt for Claude
Run: `/apply-review mvp-hardening`

Or, without claude-config, paste:
~~~text
Repo: /Users/alessandrocruz/Code/talino-fintech-foundry/amihan-inclusive-payments
Plan: docs/plans/2026-11-26-mvp-hardening/2026-11-26-mvp-hardening.md

Apply only these BLOCK and FIX findings after checking their evidence:
- `2026-11-26-mvp-hardening.md:32,60-65,145` and `prompts/mvp-hardening-05-caps-and-audit.md:66-79`: the public live endpoint accepts arbitrary files; the form's synthetic_ack is caller-controlled and cannot enforce synthetic-only data. Keep live processing disabled until cloud processing is approved, or obtain an explicit decision and revise the constraint and notice to reflect that real data may be processed. Do not treat the checkbox as enforcement.
- `2026-11-26-mvp-hardening.md:65` and `prompts/mvp-hardening-05-caps-and-audit.md:70-71`, `prompts/mvp-hardening-07-docs-profile.md:35-38`: retention purge only runs on a subsequent check, so records can persist past 30 days during idle periods. Add scheduled deletion with a stated cadence or accurately disclose the opportunistic behavior and maximum retention; keep UI and README consistent.
- `prompts/mvp-hardening-08-go-live.md:32-34,80`: replace the undefined `get_runtime_errors` call with a supported Vercel MCP tool and explain how to inspect its output for errors.

Files to touch: the plan and prompts named above, plus any directly affected notice text in the plan's declared docs/UI files. Do not edit code, create/switch branches, commit or push. Preserve earlier audit sections. Done when the plan's privacy mode, retention behavior and go-live tool references agree across the plan and prompts.
~~~

## Audit 2026-11-30 (re-audit after the Codex fixes): PASS-WITH-CHANGES
Auditor: Claude `/audit-plan` (Opus 5.5), fresh session.
Status: applied 2026-11-30: 11 applied (3 FIX + 8 NOTE), 0 disputed. FIX 2 took the recommended option (D19). Recorded as D19–D22.

Graph built: none (no `graphify-out/`; grep was used) · Symbols traversed: 12 (`/check`, `/status`, `/cron/purge`, `mode`, `read_offline`, `read_one`, `clean`, `evaluate`, `reserve_check`, `purge`, `check_samples`, UI `run()`/status fetch) · Missed blast-radius items: 5

What the independent grep confirms: the D18 fixes hold together. The live gate comes before any read, DB call or ack check (05 step 2). The notice depends on the mode (04 change 1). The cron path is the same in 05 and 06. `crons` really is documented as legacy-but-supported (Vercel docs, Build Output API config: "Cron Jobs are a legacy feature and will be migrated to Schedules"). Offline mode never calls a model (`app.py:137`: `read_live` runs only when `mode()=="live"`).

| Sev | Check | Finding | Evidence | Fix |
|---|---|---|---|---|
| FIX | Prompt independence / Breakage (missed) | 05 never says what **offline mode on Vercel** does when the DB call **errors**. It only covers live on Vercel (503) and off Vercel (log and continue). That branch now covers **production** (D18). The likely trigger is the first preview: 08 creates the Vercel project and its Neon preview branch (step 3) before the migration runs on `main` (step 5). That branch has no `checks` table, so `reserve_check` raises. The executor has to invent the behaviour, and an unhandled error becomes a 500 on every check. | `prompts/mvp-hardening-05-caps-and-audit.md` §D6 bullets ("Offline mode on Vercel (previews): audit if a DB is configured, never cap, never 503 for a missing DB"). No error case. `prompts/mvp-hardening-08-go-live.md` steps 3→5 order | 05: "Offline on Vercel, DB error from `connect`/`purge`/`reserve_check`: `log.warning("audit skipped: %s", type(e).__name__)`, continue with `check_id` None." Add a test. 08: move the migration (step 5) to right after Neon (step 2), before `create_git_project`. Or, if a preview branch already exists, redeploy the preview after migrating. 08 step 9's "a `checks` row exists" already catches a production audit that is silently skipped. |
| FIX | Requirements coverage (R6) / Optimization | With production offline (D18), **no cap applies in production**. Caps are live-only (D2), and the SQL counts only `mode='live'`. R6 says abuse is bounded by the caps, but a public, unauthenticated `/check` now writes a `checks` row (applicant, filenames, jsonb result) and runs a `DELETE` on **every** request, with no limit. A scripted flood fills Neon free storage and keeps the compute awake. Once the DB errors, the first finding applies. | `2026-11-26-mvp-hardening.md` D2 ("Both apply in live mode only") and D18. `prompts/mvp-hardening-03-neon-data-layer.md` `reserve_check` steps 2–3 (`WHERE mode='live'`). `prompts/mvp-hardening-05-caps-and-audit.md` step 4 (`client_cap=<cap> if live else None`) | Minimal: apply the **per-client** cap in every mode on Vercel. 03: the client-cap query drops `mode='live'` (counts all rows for that client). The daily cap stays live-only, so offline traffic can't use up a future live budget. 05: pass `client_cap` whenever there's a connection on Vercel. 03's test "offline rows don't count toward caps" becomes "…toward the daily cap", plus one offline client-cap 429 test. Record it as D19. Alternative: accept the risk in Decisions, with a Vercel Firewall rate-limit rule as the backstop (today it's a non-goal). |
| FIX | Usability / Breakage (missed) | D6, D15 and D18 (fail closed, no unsalted hash, live gate) all depend on `VERCEL_ENV` being present **at runtime**. Vercel exposes system env vars only when the project's "Automatically expose System Environment Variables" setting is on. With it off, the app thinks it's running locally: the live gate is off, and salt `""` is used. 08 never checks this. | Vercel docs, System Environment Variables: `VERCEL=1` "Use this indicator to confirm that system environment variables have been exposed". 05 `on_vercel = bool(os.environ.get("VERCEL_ENV"))` | 08 step 3 (after `create_git_project`): confirm the setting is on (`get_project` or the dashboard → Settings → Environment Variables). Add a Done-when line. No code change. |
| NOTE | Breakage (missed) | `/cron/purge` uses `hmac.compare_digest` on `str`. A header with any non-ASCII character raises `TypeError`, so an unauthenticated caller gets a JSON 500 instead of 401. That's log noise, and it shows up as a `/cron/purge` error cluster that fails 08's `get_runtime_errors` reading. | `python3 -c "import hmac;hmac.compare_digest('Bearer é','Bearer x')"` → `TypeError: comparing strings with non-ASCII characters is not supported`. 05 §`/cron/purge` step 2 | 05: compare `.encode()` bytes (`hmac.compare_digest(h.encode(), f"Bearer {s}".encode())`). Add a test with a non-ASCII bearer → 401. |
| NOTE | Notes & constraints (DPA, missed) | The audit row's `result.documents` keys and `unrecognised` hold the **uploaded filenames**. Phone and scanner names often contain the borrower's name or ID number. The offline notice says only "the applicant name and the results". | `app.py:256,263-267` (filename → `docs` key). 05 D3 `result` = `{"items","unrecognised","counts","documents"}` | Add "and file names" to the notices (04 change 1, both texts) and to the README facts (07). Or store `documents` keyed by index. The disclosure is the smaller diff. |
| NOTE | Prompt independence | 01's autouse fixture clears `ANTHROPIC_API_KEY`, `DEMO_OFFLINE`, `VERCEL_ENV`, `DATABASE_URL` and `IP_HASH_SALT` only. 05 adds `LIVE_PROCESSING_APPROVED`, `CRON_SECRET`, `DAILY_DOC_CAP` and `IP_HOURLY_DOC_CAP`, but can't edit `conftest.py` (not in its `files`). A developer shell or CI env with one of them set flips the tests. | `prompts/mvp-hardening-01-test-baseline.md` step 7; 05 frontmatter `files` | Add `tests/conftest.py` to 05's `files` and extend the delenv list. Or tell 05's tests to `monkeypatch.delenv(..., raising=False)` explicitly. |
| NOTE | Usability | CI runs `python migrate.py` **before** pytest. So in `test_db.py`, the module fixture's *first* `migrate()` returns `[]` too. If the executor asserts `== ["001_checks"]` on the first run, the test passes locally on a fresh DB and fails in CI. | `prompts/mvp-hardening-06-deploy-ci.md` steps (migrate, then pytest). 03 §test_db "run … twice (the second run returns [])" | 03: "assert only that the second call returns `[]`; the first may be `[]` if the DB is already migrated." |
| NOTE | Notes & constraints | "At most 32 days" assumes every daily run succeeds. A purge that errors (Neon cold start past `connect_timeout=5`, or the DB over quota) only gets another try 24 h later, and Hobby keeps logs for 1 h, so nobody sees it. | D3; 05 `/cron/purge` step 4 ("A DB error propagates") | Accept, or have 07's README ops section say: "if the purge has failed, run `/cron/purge` manually (Cron Jobs → Run)". No code change. |
| NOTE | Usability | The `.env.example` text in 06 says `IP_HASH_SALT` is "required on Vercel in live mode". Under D15 it's required for **any** audit row on Vercel. Without it, offline production silently writes no audit. | `prompts/mvp-hardening-06-deploy-ci.md` §.env.example; 05 D15 | Reword: "required on Vercel: live → 503 without it; offline → no audit row." |
| NOTE | Prompt independence | 04's landmarks are about 2 lines stale after commit f007dbd (brand header). The `/status` fetch is at `:95` (not `:93`), `run()` at `:115` (not `:113`) and `render` at `:138` (not `:136`). | `grep -n` on `static/index.html` → 95, 107, 115, 138 | Update the line numbers in 04 and in the plan's Context and Blast radius tables. |
| NOTE | Prompt independence | 05's test "`evaluate` raising after reserve → 500 JSON" needs `TestClient(app.app, raise_server_exceptions=False)`. 05 doesn't say so (02 does), and the shared `client` fixture re-raises. | 02 Tests, last bullet; 05 Tests | Add the same sentence to 05. |

**Assumptions checked:**
- `VERCEL_ENV` is available at build time and at runtime, but only when system env vars are exposed (see the third FIX). *(Vercel docs.)*
- `crons` in `vercel.json` is still supported. The docs call it legacy, as the plan says.
- Vercel sends `Authorization: Bearer <CRON_SECRET>` to cron paths. The docs' pattern matches 05's (`!cronSecret` → refuse).
- Not verified: when the Neon integration creates a preview branch (at the first preview build is the usual behaviour). The first FIX mitigates either way.

**Requirements coverage:** R1 → 01, 02, 04 · R2 → 06, 08 · R3 → 03, 05, 08 (row check) · R4 → 06, 08 · R5 → 07, 08 · R6 → 05 (live only). **R6 has no production coverage while D18 holds** (the second FIX).

**Unit shape:** n/a (`local` delivery).

**Bloat estimate:** planned ~18 files / ~950 LOC (the cron route and its tests added ~100). Minimal viable ~12 / ~500. Still proportionate. These fixes add ~25 LOC (one except branch, one SQL predicate, `.encode()`, three tests) and no files or dependencies.

**Model cost:** fit is still right. 05 `opus` is justified (gates plus the new offline DB-error branch). 03 `sonnet` is fine with the one-predicate SQL change spelled out. 07 `haiku` is fine. 08 runs in the main session.

## Audit · mvp-hardening · 2026-11-30 · Codex (GPT-6) · BLOCK
Status: applied 2026-11-30: 2 applied, 0 disputed
- **BLOCK 1 → D23.** The evidence held. Codex's first fix (an offline daily cap, plus failing closed when the limiter is down) was rejected:
  - App-side 429s and 503s still cost Vercel invocations.
  - A global offline cap is a DoS lever against the demo.
  - It reverses D20.

  The alternative was applied instead: R6 narrowed per mode, plus a Vercel Firewall rate-limit rule on `POST /check` (08 step 4b, with a proof in step 9 and a Log fallback if the tier lacks it). The outage tests already exist in 05.
- **BLOCK 2 → D24.** Conditional wording, "normally within 32 days; a failed run extends retention until a later run succeeds", in 04, 05, 06 and 07, with a Done-when grep that rejects "at most 32". No alerting was added (that would be new scope).

Graph built: none (no `graphify-out/graph.json`; targeted grep used) · Symbols traversed: 14 (`/check`, `mode`, `read_offline`, `read_all`, `evaluate`, `reserve_check`, `purge`, `finish_check`, `client_ip`, `client_hash`, `/cron/purge`, `VERCEL_ENV`, `IP_HASH_SALT`, `DAILY_DOC_CAP`) · Missed blast-radius items: 0

The prior audit findings are reflected in the current prompts. I found two remaining conflicts between the plan's stated guarantees and its deliberately accepted degraded paths:

**Assumption checked:** Vercel's [request-header documentation](https://vercel.com/docs/headers/request-headers) says it overwrites `X-Forwarded-For` to prevent IP spoofing and that `x-real-ip` is identical to it. The plan's client-IP source is supported for a deployment directly on Vercel.

| Sev | Check | Finding | Evidence | Fix |
|---|---|---|---|---|
| BLOCK | Requirements coverage (R6) | R6 promises public abuse and cost bounds from a global daily cap and per-client hourly cap, but the production configuration is offline and D2/D19 disable the daily cap in offline mode. In addition, D20/05 lets offline Vercel `/check` continue without any DB row or cap when Neon is absent or errors, and D15 does the same when the salt is missing. Those requests still consume Vercel invocations and can flood the public endpoint without either promised limit. | `2026-11-26-mvp-hardening.md:28,62,80-89`; `prompts/mvp-hardening-05-caps-and-audit.md:69-79,86-92` | Make the promised bounds hold for production offline traffic too: enforce an offline/global daily budget as well as the per-client budget, and fail closed on production when the limiter cannot be enforced (previews may keep a separately specified bootstrap exception). Alternatively, explicitly narrow R6 and add a platform-level fallback limiter that remains effective during Neon or salt outages. Add tests for the offline daily cap and unavailable-limiter production behavior. |
| BLOCK | Notes & constraints / data retention | The notice and README are instructed to claim rows are kept “at most 32 days,” while D22 acknowledges that this is true only if every scheduled purge succeeds. A failed or repeatedly failing cron has no retry/alert loop; the one-time go-live log check does not monitor later runs, and repeated failures leave rows older than 32 days. The published maximum is therefore not guaranteed. | `2026-11-26-mvp-hardening.md:65,89`; `prompts/mvp-hardening-07-docs-profile.md:44-47`; `prompts/mvp-hardening-08-go-live.md:107-116` | Either add a dependable recurring failure alert/retry and a recovery procedure that enforces the maximum, or change the UI/README/plan to describe 32 days as conditional and state that failed purges can extend retention until detected and rerun. Do not call it an unconditional maximum without an enforcement path. |

**Bloat estimate:** planned ~19 files / ~1,000 LOC; minimal viable ~18 files / ~900 LOC. Most scope is required by R1–R6 and the deployment setup; no unrelated feature or dependency bloat found.
**Model cost:** fit is reasonable. 05 on `opus` is justified by the public endpoint's privacy and cost gates. 07 on `haiku` is documentation from specified facts; the remaining prompts reasonably use `sonnet`.

### Prompt for Claude
Run: `/apply-review mvp-hardening`

Or, without claude-config, paste:
~~~text
Repo: /Users/alessandrocruz/Code/talino-fintech-foundry/amihan-inclusive-payments
Plan: docs/plans/2026-11-26-mvp-hardening/2026-11-26-mvp-hardening.md

Apply the BLOCK findings after checking their evidence:
- `2026-11-26-mvp-hardening.md:28,62,80-89` and `prompts/mvp-hardening-05-caps-and-audit.md:69-79,86-92`: R6 promises a global daily and per-client hourly bound, but the production offline path has no daily cap and continues uncapped if Neon or `IP_HASH_SALT` is unavailable. Enforce daily and client limits for production offline traffic, and fail closed when production cannot enforce them; alternatively revise R6 and add a platform-level fallback limiter that survives these outages. Add tests for offline daily-cap and production limiter-outage behavior.
- `2026-11-26-mvp-hardening.md:65,89`, `prompts/mvp-hardening-07-docs-profile.md:44-47`, and `prompts/mvp-hardening-08-go-live.md:107-116`: “at most 32 days” is conditional on every cron purge succeeding, but no recurring alert/retry ensures failures are caught. Add dependable failure detection and recovery, or describe the 32-day period as conditional and disclose that failed purges can extend retention until detected and rerun. Keep UI, README and plan consistent.

Files it may touch: the plan, prompts 05, 07 and 08, and the directly affected UI notice in prompt 04; add/update tests in the files those prompts declare. Do not edit unrelated code or notes. Never create or switch branches, commit or push unless this is build-unit's pr fix loop.
Done when: production offline checks are bounded even when the limiter DB is unavailable, the corresponding tests cover both caps and outage behavior, and every retention notice states a claim the purge/alert path enforces.
~~~
