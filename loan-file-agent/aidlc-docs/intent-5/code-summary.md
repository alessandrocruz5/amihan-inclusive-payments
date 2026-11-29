# Intent 5 — Code summary

Stage 3 of 4 · 2026-11-29 Asia/Manila

| File | What changed | Why (req.) |
|---|---|---|
| `app/generate_samples.py` | `RETURNS` list → `samples/borrowers/B14-R/` (Teresa Lopez, clean file) with `"return_of": "B14"`. The 20 existing sample folders are byte-for-byte unchanged. | R2 |
| `app/caselog.py` | `compare(prev, items, flags)` → resolved / still_open / new_gaps / flags_cleared / flags_new; `summary` rows add `totals`. | R1, R4 |
| `app/crosscheck.py` | `FIELD_VISIT` source; `check_farm(..., field_visit)` and `run(..., field_visit)`. | R3 |
| `app/loanfile.py` | §4 adds `- Farm size (officer field visit): <x> ha [src: officer field visit]` from `meta`; the free-text note is never included. | R3 |
| `app/app.py` | `/check` takes `previous_case`, `field_farm_size_ha`, `field_note`, all validated before any reading (400 / 404). Timeline `recheck_compared`. Record and response carry `recheck` and `field_visit`; `received` records whether each was given. `use_samples` accepts `Bnn-R`; `/status` lists `returns`. | R1–R3 |
| `app/static/index.html` | **Field visit (optional)** inputs (cleared after each check, so they never carry over to the next borrower); **Re-check** button per Past cases row + banner + Cancel; **Changes since last visit** card; return visits in the sample select; cost/time summary line; applicant / has gaps / has flags filter; **Print** button + `@media print` showing only the loan file on white. `textContent` only. | R1–R6 |
| `app/score.py` | Timeline check allows `recheck_compared`; `intent5_checks` (9 checks). | R7 |
