# Intent 4 — Requirements: case list, loan file download

Stage 1 of 4 · Written 2026-11-29 Asia/Manila · Status: **approved by Ian 2026-11-29 ("Continue")**

Source of truth: PLAN.md §5.4, **newly added in this stage** (plus a row in the §3 prompt table). Approving this gate approves that PLAN.md addition too.

## Intent (restated)

Give the officer a list of past cases they can reopen, and let them download a case's cited loan file. Both read the case records already in `runs/`: no database, no new dependency, and nothing that approves, declines or scores.

## Alignment

- Road map Part 7: "one [page] for the officer queue"; Day 5: "a simple screen to open each file … and keep a record of every step".
- PROBLEM.md §3: committee and audit need files that are consistent and examinable afterwards.
- PLAN.md D3 (JSON files, no database) and D6 (no approve/decline) unchanged. The road map's Day 5 approve/decline stays out.

## Requirements

| # | Requirement | §5.4 task |
|---|---|---|
| R1 | `caselog.list_cases(limit=100)`: summaries newest first (`case_id, created_at, applicant, mode, counts, flags, lookup_status, notes`); bad files in `runs/` skipped. | 1 |
| R2 | `GET /cases` → `{"cases": [...]}`. | 2 |
| R3 | Case records store `messages` and `counts`; `GET /cases/{id}` fills them in for older records. | 3 |
| R4 | `GET /cases/{id}/loan-file.md`: stored markdown, `text/markdown; charset=utf-8`, attachment named `loan-file-<id8>.md` (no applicant name). Bad id → 422, unknown → 404. | 4 |
| R5 | UI: **Past cases** card (refreshed after each check and note) with **Open**; an opened case renders in the existing cards from the stored record with an "Opened from case record …" label; officer notes work on it; loan file card gets **Download .md**. `textContent` only. | 5 |
| R6 | `score.py`: `/cases` lists every case id from the run; download returns the same markdown with the attachment header; bad ids → 404/422. | 6 |

## Acceptance checks

1. Offline `score.py` → **20/20 PASS** plus the new endpoint checks.
2. Browser (headless Chrome): open a case from Past cases → same checklist, flags, loan file and timeline as the original run; add a note to it; Download .md link points at the right case.

## Decisions where the spec is silent

- The list holds at most 100 cases (newest first). `runs/` grows with every scorer run, so the cap keeps the page light on weak connections.
- An opened case's "What the reader extracted" table is filled from the stored documents, so it looks the same as the original run.

No open questions.
