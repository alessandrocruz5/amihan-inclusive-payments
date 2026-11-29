# AI-DLC audit log

Append-only. Times are Asia/Manila. Newest entries at the bottom.

## 2026-11-29 · Intent 0 · Setup and planning
- Read the road map PDF and the RuriBot code; matched the doc against the code.
- Decided (Ian): build idea A (loan file assembly), prototype only, no database, quick cycle; Ian's work goes in `loan-file-agent/`, `ruri-bot/` stays untouched.
- Decided (Ian): follow AI-DLC without installing the `aidlc` CLI; everything shared lives in the repository as markdown in `aidlc-docs/`.
- Done: copied `ruri-bot/prototype/` to `loan-file-agent/app/`, created the Python 3.12 venv, verified the original 6-document sample passes offline.
- Found: name matching gives false mismatches for "Ma." vs "Maria" and for "Jr." suffixes (fixed in Intent 1).
- Wrote PLAN.md, CLAUDE.md, README.md.

## 2026-11-29 11:10 · Intent 1 · Stage 1 (requirements)
- Asked (Ian): "Run AI-DLC Intent 1 (dataset, scorer, cross-checks) as described in PLAN.md §3, building exactly what §4 and §5.1 specify. PLAN.md is the source of truth. Stop at each gate."
- Read PLAN.md, CLAUDE.md, `app/app.py`, `policy.yaml`, `generate_samples.py`, `check_samples.py`, `static/index.html`.
- Wrote `intent-1/requirements.md` (R1–R13, 5 acceptance checks, 3 gap-filling decisions).
- Questions to Ian: Q1 commit generated samples (recommended: yes, with GENERATED_ON stamp + scorer warning) or git-ignore them; Q2 add new extraction-table columns in Intent 1 (recommended) or Intent 2.
- Gate: waiting for Ian's approval of requirements.

## 2026-11-29 · Intent 1 · Gate 1 (requirements)
- Ian asked: "what table?" Answer: the "What the reader extracted from each file" table in `static/index.html` (File · Type · Legible · Name · Dates).
- Ian on Q2: "do 1, keep development cycle as quick as possible for the prototype." → new extraction columns are added in Intent 1.
- Ian on Q1 and the gate: "Approve, commit samples (Recommended)" → samples and bank CSVs committed with the feature; no GENERATED_ON stamp or warning.
- Approved by Ian: `intent-1/requirements.md`. Moving to Stage 2 (code plan).

## 2026-11-29 11:27 · Intent 1 · Stages 2–4
- Stage 2: wrote `intent-1/code-plan.md`.
- Stage 3: implemented R1–R13; wrote `intent-1/code-summary.md`.
- Stage 4: `generate_samples.py && score.py` → 20/20 PASS, name cases 4/4, exit 0; report `app/reports/score-offline-20261129-1126.md`. Wrote `intent-1/build-and-test.md`.
- Gate: waiting for Ian's approval of build and test.
- Ian: "Build and test if possible". Ran the UI in headless Chrome over the DevTools protocol (Claude in Chrome not connected): all 20 borrowers render with the expected summary, flags, unrecognised and extra notes; no JS errors. Fixed: extraction table now scrolls sideways (9 columns were cramped). Updated `build-and-test.md`. Gate: still waiting for Ian's approval.

## 2026-11-29 11:33 · Intent 1 · Gate 2 (build and test) and Intent 2 · Gate 1 (requirements)
- Ian: "Continue" (twice); asked to confirm, Ian chose "Approve both (Recommended)".
- Approved by Ian: Intent 1 build and test (not committed; commit when the feature is done).
- Wrote `intent-2/requirements.md` (R1–R10, 3 acceptance checks, 5 decisions where PLAN.md is silent; no open questions). Approved by Ian. Moving to Stage 2 (code plan).

## 2026-11-29 11:36 · Intent 2 · Stages 2–4
- Read the `claude-haiku-5-5` price from the `claude-api` skill: USD 0.10 in / 0.50 out per million tokens (table cached 2026-11-03).
- Stage 2: wrote `intent-2/code-plan.md` (notes a possible live-mode `max_tokens=500` truncation; not changed).
- Stage 3: implemented R1–R10; wrote `intent-2/code-summary.md`.
- Stage 4: `score.py` → 20/20 PASS, name cases 4/4, case endpoint checks 9/9, exit 0; report `app/reports/score-offline-20261129-1135.md`. Browser test in headless Chrome: 20/20 borrowers, Tagalog toggle, officer note, no JS errors. Wrote `intent-2/build-and-test.md`.
- Gate: waiting for Ian's approval of build and test.

## 2026-11-29 11:38 · Intent 2 · Gate 2 (build and test)
- Ian: "Continue"; asked to confirm, Ian chose "Approve; Continue = approve (Recommended)".
- Approved by Ian: Intent 2 build and test (not committed).
- Standing rule (Ian): from now on a bare "Continue" at a pending gate counts as approval.
- Change request (Ian, "Fix in Intent 3 (Recommended)"): in Intent 3, fix the possible live-read truncation (`read_live` `max_tokens=500` with Haiku 5.5 thinking on by default), checking the right setting in the `claude-api` docs. Outside PLAN.md.

## 2026-11-29 11:39 · Intent 3 · Stage 1 (requirements)
- Wrote `intent-3/requirements.md` (R1–R8 incl. Ian's change request, 3 acceptance checks, 4 decisions where PLAN.md is silent).
- Question to Ian: Q1 run the optional live scoring (`score.py --live`, needs ANTHROPIC_API_KEY, < USD 1) at the end of Intent 3? Default skip.
- Gate: waiting for Ian's approval of requirements.
- Ian: "Continue" → requirements approved (standing rule). Q1 not answered → default applies: live run skipped. Moving to Stage 2 (code plan).

## 2026-11-29 11:41 · Intent 3 · Stages 2–4
- Read `claude-api` skill (python README, Haiku 5.5 migration notes): non-streaming `max_tokens` default 16000; Haiku 5.5 thinks by default. Applied to `read_live` (change request).
- Stage 2: wrote `intent-3/code-plan.md`. Stage 3: implemented R1–R8; wrote `intent-3/code-summary.md`.
- Fixed during testing: XC-BANK-ADDR message reworded ("address differs from bank record …") so the line can't be misread as a match; token usage kept on cut-off live reads.
- Stage 4: `score.py` → 20/20 PASS with lookup and all 5 flags, name cases 4/4, case endpoint checks 9/9, exit 0; report `app/reports/score-offline-20261129-1140.md`. Browser test 20/20, no JS errors. Wrote `intent-3/build-and-test.md`.
- Gate: waiting for Ian's approval of build and test.

## 2026-11-29 11:43 · Intent 3 · Gate 2 (build and test)
- Ian: "Continue" → build and test approved (standing rule). All three intents done; not committed (commit when Ian asks).

## 2026-11-29 11:50 · After Intent 3 · Question (no code change)
- Ian: "Although, shouldn't the Agent be MCP?" Answer: not for this prototype. PLAN.md D3/D5/D6/D8 and the no-new-dependency rule; MCP fits later for bank records and officer tools.
- Ian: "Got it, does that still align with the docs? Check other folders". Read `ruri-bot/PROBLEM.md`, `docs/plans/2026-11-26-mvp-hardening` and the road map PDF (text pulled with macOS PDFKit).
- Finding: PROBLEM.md and the MVP-hardening plan agree (the MVP plan's D1 says "MCP scope = ops only; the app exposes no MCP server"). The road map's Part 7 asks for more than PLAN.md builds: "A fully working agentic AI" on "Amihan agentic tools", an agent loop with borrower chat (Day 4), and a recorded officer decision (Day 5). PLAN.md D5/D6/D8 left these out on purpose. The road map does not mention MCP. Waiting on Ian's decision.
- Ian: "Keep this for now, it can always be refactored. Continue" → current scope kept (PLAN.md §0 unchanged); an agent loop / MCP can be added later as a refactor. Feature complete; committing locally (not pushed).

## 2026-11-29 · Polish and demo prep (outside the intents)
- Ian: "I think we can continue working on this feature branch" → chose "Polish and demo prep"; then "Let's implement the low hanging ones first".
- Done: branch tracks `origin/feature/loan-file-agent-intent-1`; long file names wrap in table cells on phones; dark mode: button text and links readable; `DEMO.md` (10-minute script for PLAN.md §7, results checked against the samples), linked from README. `score.py` still 20/20 PASS. UI-only changes.

## 2026-11-29 · Intent 4 · Stage 1 (requirements)
- Ian: "What about features" → listed candidates; "Still aligned with the docs?" → checked against road map, PROBLEM.md, PLAN.md (all five non-§0 features aligned; Intent 4 needs a PLAN.md §5.4 first).
- Ian: "Implement the low hanging ones" → Intent 4 = case list + loan file download (re-check and field notes are medium; cost table needs the live run).
- Added PLAN.md §5.4 and a §3 prompt row (Intent 4). Wrote `intent-4/requirements.md` (R1–R6, 2 acceptance checks, no open questions).
- Gate: waiting for Ian's approval of requirements and the PLAN.md addition.
- Ian: "Continue" → Intent 4 requirements and PLAN.md §5.4 approved (standing rule).

## 2026-11-29 11:59 · Intent 4 · Stages 2–4
- Stage 2: `intent-4/code-plan.md`. Stage 3: implemented R1–R6; `intent-4/code-summary.md`.
- Stage 4: `score.py` → 20/20 PASS, case endpoint checks 13/13 (4 new), exit 0; report `app/reports/score-offline-20261129-1158.md`. Browser test: reopened case identical to the original run, note added, download matches. Wrote `intent-4/build-and-test.md`.
- Gate: waiting for Ian's approval of build and test.
- Ian: "Continue" → Intent 4 build and test approved (standing rule). Committed locally.

## 2026-11-29 · Intent 5 · Stage 1 (requirements)
- Ian: "What features can we push still" → listed; "If these features are straight forward, you could develop them in one shot" → all five non-§0 features bundled as Intent 5.
- Added PLAN.md §5.5 and a §3 prompt row. Wrote `intent-5/requirements.md` (R1–R7; field-visit free text kept out of the loan file).
- Gate: waiting for Ian's approval of requirements and the PLAN.md addition.
- Ian: "Continue" → Intent 5 requirements and PLAN.md §5.5 approved (standing rule).

## 2026-11-29 12:16 · Intent 5 · Stages 2–4
- Stage 2: `intent-5/code-plan.md`. Stage 3: implemented R1–R7; `intent-5/code-summary.md`.
- Fixed during testing: field-visit inputs carried over to the next check (now cleared); print view dark background (now white).
- Stage 4: `score.py` → 20/20 PASS, case endpoint checks 22/22 (9 new), exit 0; report `app/reports/score-offline-20261129-1215.md`. Browser test: re-check, field visit, filter, summary, print all OK, no JS errors. Wrote `intent-5/build-and-test.md`.
- Gate: waiting for Ian's approval of build and test.
- Ian: "The ones I tested worked but I don't know how to test some." → gave step-by-step test list. Ian: "Maybe you just validate it" → ran all 23 steps in headless Chrome against the port-8000 server: 23/23 PASS (one test-script bug fixed; no app change). Added to `intent-5/build-and-test.md`. Gate still open.
- Ian: "Continue" → Intent 5 build and test approved (standing rule). Committed locally.
