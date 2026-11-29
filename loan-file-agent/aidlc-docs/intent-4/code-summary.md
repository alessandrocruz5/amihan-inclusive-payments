# Intent 4 — Code summary

Stage 3 of 4 · 2026-11-29 Asia/Manila

| File | What changed | Why (req.) |
|---|---|---|
| `app/caselog.py` | `counts_of`, `summary`, `list_cases(limit=100)`: newest first by file name (Manila creation time); unreadable or malformed files skipped. | R1 |
| `app/app.py` | Case records now store `counts` and `messages`. `load_case()` fills both in for older records. New `GET /cases` and `GET /cases/{id}/loan-file.md` (`text/markdown; charset=utf-8`, attachment `loan-file-<id8>.md`, same id validation: 422 / 404). | R2–R4 |
| `app/static/index.html` | **Past cases** card under the intake form (date, applicant, gaps, flags, bank, notes, **Open**), refreshed on load, after each check and after each note. `openCase()` renders the stored record in the existing cards with "Opened from case record … (Asia/Manila)". **Download .md** link on the loan file card. `renderBank` copes with records that have no lookup. `textContent` only. | R5 |
| `app/score.py` | `endpoint_checks` now also checks that `/cases` lists all 20 case ids from the run, that each download matches the loan file with the right headers, and that bad ids on the download are refused. | R6 |
| `PLAN.md` | §5.4 and the §3 prompt row (approved at gate 1). | — |
