# Intent 2 — Build and test

Stage 4 of 4 · 2026-11-29 Asia/Manila · Status: **approved by Ian 2026-11-29**

## Acceptance command

`cd app && .venv/bin/python score.py` (exit 0; samples unchanged since Intent 1)

```
mode=offline  model=-  today=2026-11-29 (Asia/Manila)

names_match('Maria Teresa Santos', 'Ma. Teresa Santos') -> True  PASS
names_match('Juan Dela Cruz Jr.', 'Juan Dela Cruz') -> True  PASS
names_match('Juan M. Dela Cruz', 'DELA CRUZ, JUAN M.') -> True  PASS
names_match('Ana Bautista', 'Analyn Bautista') -> False  PASS

ID   Applicant              Result      ms  Diff
B01  Juan M. Dela Cruz      PASS       7.2  
B02  Pedro Santos Reyes     PASS       2.7  
B03  Ana Bautista           PASS       2.0  
B04  Ramon Aquino           PASS       8.7  
B05  Liza Fernandez         PASS       2.1  
B06  Carlo Mendoza          PASS       2.2  
B07  Rosa Villanueva        PASS       1.9  
B08  Mario Garcia           PASS       2.1  
B09  Elena Ramos            PASS       1.9  
B10  Jose Torres            PASS       2.3  
B11  Nena Castillo          PASS       2.0  
B12  Maria Teresa Santos    PASS       2.4  
B13  Benjamin Cruz Jr.      PASS       2.2  
B14  Teresa Lopez           PASS       2.1  
B15  Antonio Dizon          PASS       1.9  
B16  Gloria Navarro         PASS       2.0  
B17  Ricardo Pascual        PASS       1.9  
B18  Imelda Ocampo          PASS       2.0  
B19  Fernando Aguilar       PASS       1.8  
B20  Carmela Reyes          PASS       2.1  

Case endpoints:
  PASS  POST /cases/<id>/note appends officer_note
  PASS  GET /cases/..%2F..%2Fetc%2Fpasswd -> 404
  PASS  GET /cases/../etc -> 404
  PASS  GET /cases/ABC -> 422
  PASS  GET /cases/0000000000000000000000000000000 -> 422
  PASS  GET /cases/gggggggggggggggggggggggggggggggg -> 422
  PASS  GET /cases/00000000000000000000000000000000 -> 404
  PASS  POST note to unknown case -> 404
  PASS  POST note of 501 chars -> 400

Scored keys: status, unrecognised, extra, flags; flags: XC-ADDR, XC-DATE, XC-FARM
Also per borrower: loan-file hard checks 1-3, case file + timeline order, Tagalog message
20/20 correct · avg 2.7 ms per borrower
Totals: 53 ms · 0 input + 0 output tokens · cost n/a
Name cases: 4/4 PASS
Case endpoint checks: 9/9 PASS
RESULT: PASS

Report: reports/score-offline-20261129-1135.md
```

## Other checks

| Check | Result |
|---|---|
| Scorer checks catch failures: fed an uncited line, "eligible", "ratio", and a missing footer | each reported |
| Browser (headless Chrome over the DevTools protocol), all 20 borrowers: loan file shown, 32-char case id, timeline ≥ 5 rows | 20/20 |
| B14: Tagalog toggle shows the TL header and the draft note | OK |
| Officer note form: empty → "Enter the officer's name…"; valid note → new `officer_note` row | OK |
| Note text `<b>cert</b>` shows as text, no HTML element created | OK |
| JavaScript exceptions / console errors | none |
| `runs/` stays out of git | OK (`git status` does not list it) |

## Not done / limits

- No live run: tokens and cost show 0 / "n/a" offline. Live cost uses the `claude-haiku-5-5` price from the `claude-api` skill (USD 0.10 / 0.50 per million tokens).
- Possible live-mode problem, noted in `code-plan.md` and not changed: `read_live` uses `max_tokens=500`. Haiku 5.5 thinks by default, so a live read may be cut off before its JSON ends. Worth checking before Intent 3's optional live run.
- Tagalog is a draft; a native speaker must check it.
- Every scorer run adds 20 case files to `runs/` (git-ignored, not cleaned up).
