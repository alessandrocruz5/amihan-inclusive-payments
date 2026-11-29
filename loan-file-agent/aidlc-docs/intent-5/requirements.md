# Intent 5 — Requirements: re-check, field visit, cost summary, case filter, print

Stage 1 of 4 · Written 2026-11-29 Asia/Manila · Status: **approved by Ian 2026-11-29 ("Continue")**

Source of truth: PLAN.md §5.5, **newly added in this stage** (plus a §3 prompt row). Approving this gate approves that addition. Ian asked for all five features in one pass: "If these features are straight forward, you could develop them in one shot".

## Requirements

| # | Requirement | §5.5 task |
|---|---|---|
| R1 | **Re-check**: `/check` + optional `previous_case`; response/record `recheck` (resolved, still_open, new_gaps, flags_cleared, flags_new); timeline `recheck_compared`; wrong applicant → 400, unknown → 404. UI: **Re-check** button on each Past cases row sets the target and fills the name; a banner shows it until cleared; result card **Changes since last visit**. | 1 |
| R2 | **Return-visit sample** `B14-R` (Teresa Lopez, everything fixed), selectable in the UI; not counted in the 20. | 2 |
| R3 | **Field visit**: optional officer farm size (ha) and note on the intake form; farm size feeds XC-FARM as `officer field visit` and appears in loan file §4 with `[src: officer field visit]`; note stays in the case record and UI only. | 3 |
| R4 | **Cost and time summary** line on Past cases (count, avg ms per case, tokens, cost or "n/a"). | 4 |
| R5 | **Past cases filter**: applicant text, "has gaps", "has flags". | 5 |
| R6 | **Print** button: print shows only the loan file. | 6 |
| R7 | `score.py` checks for R1–R4 (see §5.5 task 7). | 7 |

## Acceptance checks

1. Offline `score.py` → **20/20 PASS** plus the new checks.
2. Browser: B14 → Re-check → B14-R shows identity and RSBSA resolved; B01 with field farm size 3.0 raises XC-FARM citing the field visit; the filter narrows the list; print preview shows only the loan file.

## Decisions where the plan is silent

- **The officer's free-text field note is never put into the loan file.** It could contain words like "recommend", which the loan file must never state. It's kept in the case record and shown in the UI.
- **Re-check compares checklist items and flags, not documents.** That's what "came back once" means to the officer.
- **The return-visit sample is a 21st folder (`B14-R`) outside the 20.** Every existing score stays as it is.

No open questions.
