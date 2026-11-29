# Intent 5 — Build and test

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
B01  Juan M. Dela Cruz      PASS       7.2  
B02  Pedro Santos Reyes     PASS       7.4  
B03  Ana Bautista           PASS       3.5  
B04  Ramon Aquino           PASS       2.9  
B05  Liza Fernandez         PASS       2.9  
B06  Carlo Mendoza          PASS       2.4  
B07  Rosa Villanueva        PASS       2.3  
B08  Mario Garcia           PASS       2.7  
B09  Elena Ramos            PASS       2.2  
B10  Jose Torres            PASS       2.3  
B11  Nena Castillo          PASS       2.3  
B12  Maria Teresa Santos    PASS       2.1  
B13  Benjamin Cruz Jr.      PASS       2.2  
B14  Teresa Lopez           PASS       2.0  
B15  Antonio Dizon          PASS       2.5  
B16  Gloria Navarro         PASS       3.9  
B17  Ricardo Pascual        PASS       3.3  
B18  Imelda Ocampo          PASS       3.0  
B19  Fernando Aguilar       PASS       2.6  
B20  Carmela Reyes          PASS       2.4  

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
  PASS  re-check B14 -> B14-R: resolved identity, farmer_registration; nothing still open
  PASS  re-check timeline has recheck_compared in order
  PASS  re-check against another applicant's case -> 400
  PASS  re-check against unknown case -> 404
  PASS  field visit 3.0 ha on B01 raises XC-FARM citing the field visit
  PASS  field note kept out of the loan file; loan file hard checks pass
  PASS  field visit 1.9 ha on B01 (within 10%) raises no flag
  PASS  field farm size 'abc' -> 400
  PASS  GET /cases rows carry totals

Scored keys: status, unrecognised, extra, flags, lookup; flags: XC-ADDR, XC-ALTER, XC-BANK-ADDR, XC-DATE, XC-FARM
Also per borrower: loan-file hard checks 1-3 (incl. section 5 Bank records), case file + timeline order, Tagalog message
20/20 correct · avg 3.1 ms per borrower
Totals: 62 ms · 0 input + 0 output tokens · cost n/a
Name cases: 4/4 PASS
Case endpoint checks: 22/22 PASS
RESULT: PASS

Report: reports/score-offline-20261129-1215.md
```

## Browser test (headless Chrome)

| Check | Result |
|---|---|
| Sample select has "B14-R · Teresa Lopez (return visit of B14)" | OK |
| Run B14 → **Re-check** on its row → banner "Re-checking against Teresa Lopez's case …" → run B14-R | Changes card: "Resolved: Valid government ID; RSBSA farmer registration certificate · Still open: none · New gaps: none"; banner cleared |
| Field visit 3.0 ha + note on B01 | XC-FARM raised; Case record shows "Field visit: farm size seen 3 ha · note: …"; inputs cleared |
| Next borrower (B02) after that | no field visit, no flag (nothing carried over) |
| Summary line | "100 cases listed · average reading time … ms per case · tokens 0 in + 0 out · cost n/a (no live cases)" |
| Filter "teresa" | 100 → 20 rows (Teresa Lopez and Maria Teresa Santos: substring match) |
| "has flags" | only rows with flags (XC-ADDR, XC-FARM, XC-DATE, XC-ALTER, XC-BANK-ADDR) |
| Print media | only the loan file text visible, white background; buttons and other cards hidden |
| JavaScript exceptions / console errors | none |

## Validation of the manual test steps (Ian: "Maybe you just validate it")

All 23 steps of the manual test list, run in headless Chrome against the local demo server on port 8000: **23/23 PASS**.
- Re-check: 9 checks, including the wrong-applicant error and Cancel.
- Field visit: 7 checks, including 1.9 ha → no flag and 'abc' refused.
- Summary line: 1 check.
- Filter: 3 checks (name, has flags, has gaps).
- Print: 2 checks (only the loan file shows, on white).
- No JavaScript errors.

The first run reported 22/23. The failure was a bug in the test script (it never cleared the name filter), not in the app; with the script fixed, 23/23.

## Fixed during testing

- The field-visit inputs kept their values after a check, so the next borrower would silently get the same field visit. They're now cleared after each successful check.
- The print view kept the dark card background in dark mode. It now prints on plain white.
- Two of my browser-test assertions were wrong (a substring-match assumption, and a redeclared variable in the script). These were bugs in the test, not the app; I fixed them and re-ran.

## Not done / limits

- The cost total stays "n/a" until a live run produces costs.
- Re-check compares checklist items and flags, not individual documents.
- The local demo server on port 8000 was restarted with this code.
