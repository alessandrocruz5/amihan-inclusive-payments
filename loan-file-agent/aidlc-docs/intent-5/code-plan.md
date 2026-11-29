# Intent 5 — Code plan (reverse engineering)

Stage 2 of 4 · 2026-11-29 Asia/Manila

| File | Current | Change |
|---|---|---|
| `generate_samples.py` | `BORROWERS` → `samples/borrowers/Bnn/` | + `RETURNS` → `B14-R/` (clean file for Teresa Lopez), `expected.json` with `return_of`. |
| `app.py` | `use_samples` `^B\d{2}$`; `/check` form: applicant, use_samples, files; `/status` borrowers | `^B\d{2}(-R)?$`; form + `previous_case`, `field_farm_size_ha`, `field_note` (validated up front); `recheck_compared` step; record/response `recheck`, `field_visit`; `/status` `returns`. |
| `caselog.py` | `summary`, `list_cases` | `summary` + `totals`; `compare(prev, items, flags)`. |
| `crosscheck.py` | `check_farm(docs, rules)` | + officer field-visit farm size as source `officer field visit`. |
| `loanfile.py` | §4 evidence from docs | + field-visit farm size line (from `meta`). |
| `static/index.html` | Past cases, open, download | Field visit inputs; Re-check button + banner; Changes card; summary line; filter; Print + print CSS; return-visit options; field-visit line in Case record. |
| `score.py` | 20 borrowers + endpoint checks | Timeline check allows `recheck_compared`; Intent 5 checks (re-check, field visit, totals). |
