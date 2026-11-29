# Intent 1 — Code summary

Stage 3 of 4 · 2026-11-29 Asia/Manila

| File | What changed | Why (req.) |
|---|---|---|
| `app/names.py` (new) | `norm_tokens` with aliases (ma/sto/sta) and suffix drop (jr/sr/ii/iii/iv); `names_match`; `names_equal`; `barangay_key`. | R1 |
| `app/messages.py` (new) | `render_reason(p, "en")` with the original English wording; other languages raise until Intent 2. | R4, R5 |
| `app/crosscheck.py` (new) | `parse_date`, `residence_keys`, XC-ADDR / XC-FARM / XC-DATE, `run(docs, today, rules)`. Legible docs only; one flag per id listing all files. Imports `names` only. | R7 |
| `app/app.py` | Uses the three new modules (old name helpers removed). Loads `items` + `cross_checks`. Prompt and `clean()` cover the 10-key schema; `to_number` strips PHP/₱/commas/ha. `today_manila()`. `read_offline(sidecar)` / `read_one(..., sidecar)`. Structured `problems_for`; rows carry `problems` + English `reason`. `evaluate` returns `items, unrecognised, extra`. `/check` validates `use_samples` (`^B\d{2}$` + existing dir), returns `extra` and `flags`. `/status` returns `borrowers`. | R2–R4, R6, R10, R11 |
| `app/policy.yaml` | `cross_checks` with all 5 rows (XC-ALTER, XC-BANK-ADDR rules come in Intent 3). | R8 |
| `app/generate_samples.py` | Rewritten. A base "clean" file plus one change function per borrower (B01–B20). Each image prints every field in its sidecar; B07 ID blurred (`GaussianBlur(6)`, sidecar `legible:false`); B15 white patch re-typing the cash-in amount, B16 pasted photo and re-typed name (bigger, blue). Writes `expected.json` per borrower and the bank CSVs (§6.2). Deletes the old flat samples. | R9 |
| `app/score.py` (new) | Offline in-process scorer (`TestClient`); `--live`/`--only`; name assertions; PASS/FAIL table with diffs; report to `reports/`. Exit 1 unless offline 20/20. | R13, acceptance 2 |
| `app/check_samples.py` | Deleted. | R13 |
| `app/samples/*` (flat set) | Deleted; replaced by `samples/borrowers/B01..B20/` (committed with the feature, Q1). | R9 |
| `app/data/bank_export/` (new) | `customers.csv`, `loans.csv`. | R9 |
| `app/static/index.html` | Borrower `<select>` + "Run sample borrower"; "Extra copies not used" note; Cross-check flags card; extraction table gets Address, Farm (ha), Amount (PHP), Alteration signs (Q2). `textContent`/`createTextNode` only. | R12 |
