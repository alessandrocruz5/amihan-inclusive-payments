# Intent 4 — Build and test

Stage 4 of 4 · 2026-11-29 Asia/Manila · Status: **approved by Ian 2026-11-29 ("Continue")**

## Acceptance command

`cd app && .venv/bin/python score.py` (exit 0)

```
mode=offline  model=-  today=2026-11-29 (Asia/Manila)

names_match('Maria Teresa Santos', 'Ma. Teresa Santos') -> True  PASS
names_match('Juan Dela Cruz Jr.', 'Juan Dela Cruz') -> True  PASS
names_match('Juan M. Dela Cruz', 'DELA CRUZ, JUAN M.') -> True  PASS
names_match('Ana Bautista', 'Analyn Bautista') -> False  PASS

ID   Applicant              Result      ms  Diff
B01  Juan M. Dela Cruz      PASS       9.2  
B02  Pedro Santos Reyes     PASS       9.7  
B03  Ana Bautista           PASS       2.9  
B04  Ramon Aquino           PASS       2.3  
B05  Liza Fernandez         PASS       2.6  
B06  Carlo Mendoza          PASS       2.7  
B07  Rosa Villanueva        PASS       2.8  
B08  Mario Garcia           PASS       2.5  
B09  Elena Ramos            PASS       2.6  
B10  Jose Torres            PASS       2.4  
B11  Nena Castillo          PASS       2.3  
B12  Maria Teresa Santos    PASS       2.7  
B13  Benjamin Cruz Jr.      PASS       2.4  
B14  Teresa Lopez           PASS       2.5  
B15  Antonio Dizon          PASS       2.5  
B16  Gloria Navarro         PASS       2.7  
B17  Ricardo Pascual        PASS       2.5  
B18  Imelda Ocampo          PASS       2.2  
B19  Fernando Aguilar       PASS       2.6  
B20  Carmela Reyes          PASS       2.6  

Case endpoints:
  PASS  GET /cases lists all 20 cases from this run
  PASS  GET /cases/<id>/loan-file.md matches the loan file (20/20)
  PASS  GET /cases/ABC/loan-file.md -> 422
  PASS  GET /cases/00000000000000000000000000000000/loan-file.md -> 404
  PASS  POST /cases/<id>/note appends officer_note
  PASS  GET /cases/..%2F..%2Fetc%2Fpasswd -> 404
  PASS  GET /cases/../etc -> 404
  PASS  GET /cases/ABC -> 422
  PASS  GET /cases/0000000000000000000000000000000 -> 422
  PASS  GET /cases/gggggggggggggggggggggggggggggggg -> 422
  PASS  GET /cases/00000000000000000000000000000000 -> 404
  PASS  POST note to unknown case -> 404
  PASS  POST note of 501 chars -> 400

Scored keys: status, unrecognised, extra, flags, lookup; flags: XC-ADDR, XC-ALTER, XC-BANK-ADDR, XC-DATE, XC-FARM
Also per borrower: loan-file hard checks 1-3 (incl. section 5 Bank records), case file + timeline order, Tagalog message
20/20 correct · avg 3.2 ms per borrower
Totals: 65 ms · 0 input + 0 output tokens · cost n/a
Name cases: 4/4 PASS
Case endpoint checks: 13/13 PASS
RESULT: PASS

Report: reports/score-offline-20261129-1158.md
```

## Browser test (headless Chrome)

Ran B18 then B14, then opened B18 again from **Past cases**:

| Check | Result |
|---|---|
| Past cases lists newest first (100 rows, capped) | OK |
| Reopened case is the B18 case, not the later B14 one | OK |
| Same checklist summary, flags, loan file, bank records and timeline length as the original run | all 5 identical |
| Label "Opened from case record 2026-11-29 11:58:07 (Asia/Manila)" | shown |
| Officer note on the reopened case → new timeline row; Past cases shows 1 note for it | OK |
| **Download .md** link fetches exactly the loan file shown | OK |
| JavaScript exceptions / console errors | none |

## Not done / limits

- The list is capped at the newest 100 case records. `runs/` grows by 20 with every scorer run and is never cleaned up.
- No live run (unchanged).
