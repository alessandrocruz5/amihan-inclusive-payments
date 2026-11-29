# Intent 4 — Code plan (reverse engineering)

Stage 2 of 4 · 2026-11-29 Asia/Manila

## Current code

- `caselog.py`: `start`, `event`, `save`, `load` (validated id), `add_note`. No listing.
- `app.py`: `/check` saves the record (no `messages`/`counts` in it); `GET /cases/{id}` returns the raw record; `POST /cases/{id}/note` returns the timeline. `CaseId` path pattern gives 422 for bad ids.
- `index.html`: `render(j)` draws every card from a `/check` response; `caseId` is a global used by the note form.
- `score.py`: `endpoint_checks(client, case_id)` runs once.

## Changes

| File | Change |
|---|---|
| `app/caselog.py` | `summary(rec)`, `list_cases(limit=100)` (newest first by file name; bad JSON skipped). |
| `app/app.py` | Store `messages` and `counts` in the record; `GET /cases`; `GET /cases/{id}` fills `messages`/`counts` for older records; `GET /cases/{id}/loan-file.md` (attachment). Route order: `/cases` and `/cases/{id}/loan-file.md` declared with the same `CaseId` validation. |
| `app/static/index.html` | Past cases card + `loadCases()` (on start, after a check, after a note); `openCase(id)` → builds a `/check`-shaped object from the record and calls `render()`; "Opened from case record" label; Download .md link. |
| `app/score.py` | Collect case ids; extra checks in `endpoint_checks`. |
