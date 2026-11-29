# Intent 3 — Code plan (reverse engineering)

Stage 2 of 4 · 2026-11-29 Asia/Manila

## Current code (after Intent 2)

- `crosscheck.py`: `run()` does XC-ADDR, XC-FARM, XC-DATE; `IMPLEMENTED` lists them; `residence_keys()` already exists (reused by XC-BANK-ADDR).
- `loanfile.py`: sections 1–4 and 6; `lookup` argument accepted but ignored; flag lines cite `[rule]` + `[src]`.
- `app.py`: `lookup = None`; timeline has no `bank_lookup`; `read_live` uses `max_tokens=500` and doesn't check `stop_reason`.
- `score.py`: `SCORED_KEYS` without `lookup`; `IMPLEMENTED_FLAGS` has 3 ids; the timeline check has no `bank_lookup`.
- `data/bank_export/*.csv` were written by the Intent 1 generator (§6.2).

## Changes

| File | Change |
|---|---|
| `app/lookup.py` (new) | `load_customers()`, `load_loans()` (csv stdlib), `lookup(applicant)` with `names_equal` → not_found / found / ambiguous. |
| `app/crosscheck.py` | `check_alter(docs, rules)`, `check_bank_addr(docs, rules, lookup)` (adds `record`); `run(docs, today, rules, lookup=None)`; `IMPLEMENTED` += XC-ALTER, XC-BANK-ADDR. |
| `app/loanfile.py` | Section 5 from `lookup` (§4.10 lines); flag lines add `[record: …]` when a flag has `record`. |
| `app/app.py` | Call `lookup()` before the cross-checks; `bank_lookup` timeline event; `lookup` in the case record and response. R8: `read_live` `max_tokens=16000` (the `claude-api` skill's non-streaming default; Haiku 5.5 thinks by default and thinking counts toward `max_tokens`); a reply with `stop_reason` `max_tokens` or `refusal` becomes an unreadable doc with a clear note (`ReadError`). |
| `app/static/index.html` | Bank records card. |
| `app/score.py` | `SCORED_KEYS += lookup` (compared as `not_found` / `found:<id>` / `ambiguous`); 5 flags; timeline expects `bank_lookup`. |

Not changed: `effort` stays at the model default (`medium`). Lowering it for this simple extraction could save tokens, but that's a tuning choice to make with live measurements, not part of this change request.
