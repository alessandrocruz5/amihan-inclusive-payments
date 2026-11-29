# Intent 1 — Requirements: dataset, scorer, cross-checks

Stage 1 of 4 (AI-DLC proof-of-concept path, PLAN.md §3) · Written 2026-11-29 11:10 Asia/Manila · Status: **approved by Ian 2026-11-29**

Source of truth: PLAN.md §0, §1, §4, §5.1, §6. Nothing here adds scope beyond those sections.

## Intent (restated)

Make the gap-list prototype trustworthy enough to build the loan file on: fix the name false alarms, read more fields from each document, separate "extra copies" from "unrecognised" files, add three deterministic cross-checks, and replace the single 6-document sample with 20 synthetic borrowers scored in-process by `score.py` (offline 20/20).

## Requirements

| # | Requirement | Source |
|---|---|---|
| R1 | New `app/names.py`: `norm_tokens` (NFKD→ascii→lower→split; aliases `ma→maria, sto→santo, sta→santa`; drop `jr, sr, ii, iii, iv`), `names_match`, `names_equal`, `barangay_key`. `app.py` uses it; old name helpers removed from `app.py`. Does not import `app`. | §4.3, §4.1 |
| R2 | `PROMPT` and `clean()` extended to exactly the 10 keys of §4.2 (adds `address`, `farm_size_ha`, `amount_php`, `alteration_signs`) with the stated coercions. Prompt includes "Report only what is visible. Do not judge authenticity." | §4.2 |
| R3 | `today` = `datetime.now(ZoneInfo("Asia/Manila")).date()` in app, generator and scorer. | §4.4 |
| R4 | `problems_for` returns structured problems `{"code", ...params}` (`illegible(note)`, `name_unreadable`, `name_mismatch(name)`, `expired(date)`, `issue_unreadable`, `too_old(date, days)`). Each item row gets `problems`; `reason` stays the English string built by `messages.render_reason(p, "en")` joined with `; ` (same wording as today). | §4.4, §5.1 task 3 |
| R5 | New minimal `app/messages.py` with `render_reason(p, "en")` only (TL in Intent 2). | §5.1 task 3 |
| R6 | `evaluate` returns `items, unrecognised, extra`: unrecognised = doc type accepted by no item (incl. `other`); extra = accepted type but not the file chosen for any item. | §4.4 |
| R7 | New `app/crosscheck.py`: XC-ADDR, XC-FARM, XC-DATE exactly as §4.5 (legible docs only; one flag per id listing all files; flag shape `{id, clause, label, message, files}`). Flags never change statuses. Does not import `app`. | §4.5 |
| R8 | `policy.yaml` gets top-level `cross_checks` with all 5 rows (XC-ADDR … XC-BANK-ADDR); app loads it alongside `items`. XC-ALTER and XC-BANK-ADDR rules are **not** implemented (Intent 3). | §4.5, §5.1 task 4 |
| R9 | `generate_samples.py` rewritten: 20 borrowers B01–B20 per §6.1 into `samples/borrowers/Bnn/` (PNG + JSON sidecar per doc + `expected.json` with all 6 statuses, unrecognised, extra, flags, lookup). Images print every field the sidecar claims. B07 ID `GaussianBlur(6)`; B15/B16 white patch with re-typed text in different font size and colour. Writes `data/bank_export/customers.csv` and `loans.csv` exactly per §6.2. Old flat `samples/*.png|json|expected.json` removed. | §5.1 task 5, §6 |
| R10 | `/check`: `use_samples` must match `^B\d{2}$` and an existing borrower dir, else 400 (`"1"` no longer works). Sample mode reads each file's sidecar next to its source; offline uploads keep "no sidecar" behaviour. Response adds `extra` and `flags`. | §4.12, §4.4 |
| R11 | `/status` returns `{"mode","model","borrowers":[{"id","applicant"}]}`. | §4.12 |
| R12 | UI: borrower `<select>` + "Run sample borrower" button (fills name, posts `use_samples=<id>`); Cross-check flags card after Checklist. `textContent` only; keep look and mobile layout. | §4.11, §5.1 task 6 |
| R13 | `app/score.py` replaces `check_samples.py` (deleted). Offline by default: set `DEMO_OFFLINE=1` and drop `ANTHROPIC_API_KEY` **before** importing `app`; in-process `TestClient`. `--live [--only B01,B15]` prints a cost warning first. Compares `SCORED_KEYS = status, unrecognised, extra, flags`; flags filtered to `IMPLEMENTED_FLAGS = XC-ADDR, XC-FARM, XC-DATE`, compared as sorted id lists. Prints per-borrower PASS/FAIL table with diffs, `N/20 correct`, avg ms; writes `reports/score-<mode>-<YYYYmmdd-HHMM>.md`. Exit 1 unless offline 20/20. | §5.1 task 7 |

Guardrails held throughout: no decision/score/approve wording, fictional data only, no new pip deps, nothing edited outside `loan-file-agent/`, model only reads.

## Acceptance checks

1. `.venv/bin/python generate_samples.py && .venv/bin/python score.py` → **20/20 PASS** (offline), output pasted into `build-and-test.md`.
2. The four §4.3 name cases hold (`Maria/Ma.` True, `Jr.` True, `DELA CRUZ, JUAN M.` True, `Ana/Analyn` False) — asserted in `score.py` before the borrower table.
3. `DEMO_OFFLINE=1 .venv/bin/uvicorn app:app --port 8000` serves the UI; each of B01–B20 runs from the select.
4. `/check` with `use_samples=1` or `../B01` → 400.
5. Expected results that matter only in later intents (B15/B16 `XC-ALTER`, B18 `XC-BANK-ADDR`, `lookup`) are written to `expected.json` now but filtered out of Intent 1 scoring, as §5.1 says.

## Decisions taken from the plan where it is silent (tell me if any is wrong)

- B14's expired ID uses B02's dates (issued today−5y, expired today−400d).
- Addresses printed per doc: ID, clearance, application and RSBSA show the residence; the tax declaration shows the property address; the e-wallet statement shows none.
- The reader output of `07_unrelated_photo.png` is `doc_type: other`; `08_second_id.png` is a valid `other_gov_id` with the applicant's name.

## Questions (PLAN.md does not answer these)

**Q1. Committing generated samples.** Sidecar dates are fixed at generation time, so committed samples go stale (e.g. B01's clearance, issued today−45d, becomes "too old" ~135 days later and the score fails until someone regenerates). Options:
- (a, recommended) Commit `samples/borrowers/` and `data/bank_export/` so the demo works right after cloning; the generator also writes `samples/borrowers/GENERATED_ON` and `score.py` prints a warning (not a failure) when that date is not today in Manila, telling the person to rerun `generate_samples.py`.
- (b) Git-ignore `samples/borrowers/`; everyone must run the generator first.

**Q2. Extraction table columns.** §4.11 lists new columns (address, farm size, amount, alteration signs) in "What the reader extracted", but §5.1 task 6 only names the select and the cross-check card. Add the columns now in Intent 1 (recommended — the fields arrive in this intent and it is a few lines), or leave them for Intent 2?

## Answers (Ian, 2026-11-29)

- Q1: "Approve, commit samples" — samples and bank CSVs are committed with the feature; no GENERATED_ON stamp or scorer warning. If they go stale, rerun `generate_samples.py`.
- Q2: "do 1, keep development cycle as quick as possible for the prototype." — add the address, farm size, amount and alteration signs columns to "What the reader extracted" in Intent 1 (R12).
