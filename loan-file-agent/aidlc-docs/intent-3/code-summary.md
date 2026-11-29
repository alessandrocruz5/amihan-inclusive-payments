# Intent 3 — Code summary

Stage 3 of 4 · 2026-11-29 Asia/Manila

| File | What changed | Why (req.) |
|---|---|---|
| `app/lookup.py` (new) | Reads the two bank CSVs with `csv`; `lookup(applicant)` by `names_equal` only → `not_found` / `found` (customer, address, loans, counts by status) / `ambiguous` (candidate ids, never picks one). | R1 |
| `app/loanfile.py` | `section_bank(lookup)` → section 5 with the exact §4.10 lines (written-off count only when > 0; "Past loans: 0" when none). Flag lines add `[record: …]` when a flag carries `record`. | R2 |
| `app/crosscheck.py` | `check_alter` (XC-ALTER, one flag listing every file with signs, "— inspect the original"); `check_bank_addr` (XC-BANK-ADDR, message "address differs from bank record …", carries `record`); `run(..., lookup)`; `IMPLEMENTED` has all 5. | R3, R4 |
| `app/app.py` | Bank lookup before the cross-checks; timeline `cross_checks` (document checks) then `bank_lookup` (status, customer id, candidates, whether XC-BANK-ADDR was raised); `lookup` in the case record and response. **R8:** `read_live` `max_tokens=16000` (the `claude-api` skill's non-streaming default); `stop_reason` `max_tokens` / `refusal` → `ReadError` → document marked unreadable with "reader stopped early (…); check this document by hand", with the tokens the call used still counted. | R5, R8 |
| `app/static/index.html` | Bank records card (summary line + loans table, or not-found / ambiguous line). Flags note mentions the bank record and that the alteration flag is a hint, not proof. | R6 |
| `app/score.py` | `SCORED_KEYS += lookup`; 5 flags; timeline expects `bank_lookup`. | R7 |
