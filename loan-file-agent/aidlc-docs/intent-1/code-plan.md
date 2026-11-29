# Intent 1 — Code plan (reverse engineering)

Stage 2 of 4 · 2026-11-29 Asia/Manila

## Current code (read)

- `app/app.py` (~230 lines): FastAPI app. `PROMPT` asks for 6 keys; `clean()` coerces them. `read_offline` looks up `samples/<stem>.json`. `norm_tokens`/`names_match` live here (Ma./Jr. bug). `problems_for` returns English strings. `evaluate` returns `items, unrecognised` where "unrecognised" mixes unused accepted docs with unknown types. Uses `date.today()` (machine time zone). `/check` takes `use_samples="1"` = flat `samples/*.png`. `/status` returns `samples`.
- `app/policy.yaml`: 6 `items` only.
- `app/generate_samples.py`: one 6-doc flat set for Juan M. Dela Cruz.
- `app/check_samples.py`: hits a running server over HTTP, one case.
- `app/static/index.html`: intake card with "Use the synthetic sample set", checklist card, message card, extraction table (File/Type/Legible/Name/Dates). `textContent` only.

## Changes

| File | Change |
|---|---|
| `app/names.py` (new) | `norm_tokens`, `names_match`, `names_equal`, `barangay_key` per §4.3. |
| `app/messages.py` (new) | `render_reason(p, "en")` with today's English wording; other languages raise (I2). |
| `app/crosscheck.py` (new) | `parse_date`, `run(docs, today, rules)` → XC-ADDR, XC-FARM, XC-DATE flags. Legible docs only, one flag per id. |
| `app/app.py` | Import the three modules; drop old name helpers. Load `items` + `cross_checks`. `PROMPT`/`clean()` → 10 keys. `today_manila()`. `read_offline(sidecar)` / `read_one(name, data, sidecar=None)`. Structured `problems_for`; rows get `problems` + English `reason`. `evaluate` → `items, unrecognised, extra`. `/check`: validate `use_samples` (`^B\d{2}$` + dir exists), pass sidecars, add `extra`, `flags`. `/status` → `borrowers`. |
| `app/policy.yaml` | Add `cross_checks` (5 rows, §4.5). |
| `app/generate_samples.py` | Rewrite: base "clean" file + per-borrower changes (§6.1) → `samples/borrowers/Bnn/` (PNG, sidecar, `expected.json`). Each image prints every field its sidecar carries. B07 blur, B15/B16 white patch with re-typed text. Bank CSVs (§6.2). Deletes old flat samples. |
| `app/score.py` (new) | Offline in-process scorer per §5.1 task 7, plus the 4 name assertions. |
| `app/check_samples.py` | Delete. |
| `app/samples/*.png|json`, `expected.json` | Delete (generator does it). |
| `app/static/index.html` | Borrower select + "Run sample borrower"; extra-copies note; Cross-check flags card; extraction table gets Address, Farm (ha), Amount (PHP), Alteration signs. |

Not touched: anything outside `loan-file-agent/`, `requirements.txt`.
