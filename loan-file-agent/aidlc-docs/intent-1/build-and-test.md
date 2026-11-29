# Intent 1 — Build and test

Stage 4 of 4 · 2026-11-29 Asia/Manila · Status: **approved by Ian 2026-11-29 ("Continue")**

## Acceptance command

`cd app && .venv/bin/python generate_samples.py && .venv/bin/python score.py` (exit 0)

```
Wrote 20 borrowers to samples/borrowers and bank export to data/bank_export (today = 2026-11-29 Asia/Manila)
mode=offline  model=-  today=2026-11-29 (Asia/Manila)

names_match('Maria Teresa Santos', 'Ma. Teresa Santos') -> True  PASS
names_match('Juan Dela Cruz Jr.', 'Juan Dela Cruz') -> True  PASS
names_match('Juan M. Dela Cruz', 'DELA CRUZ, JUAN M.') -> True  PASS
names_match('Ana Bautista', 'Analyn Bautista') -> False  PASS

ID   Applicant              Result      ms  Diff
B01  Juan M. Dela Cruz      PASS       6.1  
B02  Pedro Santos Reyes     PASS       1.9  
B03  Ana Bautista           PASS       1.7  
B04  Ramon Aquino           PASS       1.4  
B05  Liza Fernandez         PASS       2.1  
B06  Carlo Mendoza          PASS       1.5  
B07  Rosa Villanueva        PASS       1.5  
B08  Mario Garcia           PASS       6.9  
B09  Elena Ramos            PASS       1.6  
B10  Jose Torres            PASS       1.6  
B11  Nena Castillo          PASS       1.3  
B12  Maria Teresa Santos    PASS       1.4  
B13  Benjamin Cruz Jr.      PASS       1.5  
B14  Teresa Lopez           PASS       1.4  
B15  Antonio Dizon          PASS       1.4  
B16  Gloria Navarro         PASS       1.5  
B17  Ricardo Pascual        PASS       1.4  
B18  Imelda Ocampo          PASS       1.5  
B19  Fernando Aguilar       PASS       1.5  
B20  Carmela Reyes          PASS       1.6  

Scored keys: status, unrecognised, extra, flags; flags: XC-ADDR, XC-DATE, XC-FARM
20/20 correct · avg 2.0 ms per borrower
Name cases: 4/4 PASS
RESULT: PASS

Report: reports/score-offline-20261129-1126.md
```

## Other checks

| Check | Result |
|---|---|
| `/check` with `use_samples` = `1`, `../B01`, `B99`, `B1` | 400 for each |
| Flag messages: B08 XC-ADDR (`04_barangay_clearance.png: malinis` vs `san isidro`), B09 XC-FARM (3.5 vs 1.8 ha), B10 XC-DATE (`05_income.png` issue date in the future) | as §6.1 |
| B20 `extra = [01_id.png]`; B14 `unrecognised = [07_unrelated_photo.png]`; B07 reason `illegible (image too blurred to read)` | as §6.1 |
| Uvicorn (`DEMO_OFFLINE=1`): `/status` lists 20 borrowers; `/check` returns 200 for B01–B20 over HTTP | OK |
| UI JavaScript parses (`node --check`); no `innerHTML` in `index.html` | OK |
| Images B07, B15, B16, B19 checked by eye (blur, patches, every printed field) | OK |

## Browser test (headless Chrome, driven over the DevTools protocol; Claude in Chrome was not connected)

Server: `DEMO_OFFLINE=1 uvicorn app:app`. For each of the 20 options in the borrower select, the script clicked "Run sample borrower" and read the page.

| Check | Result |
|---|---|
| Select lists 20 borrowers; choosing one fills the applicant name | OK (B01–B20) |
| Summary line, flags card, "Not matched" and "Extra copies" notes match §6.1 | OK: B08/B09/B10 show their flag with label + clause + message; B05/B14 show `07_unrelated_photo.png`; B20 shows `Extra copies not used: 01_id.png`; others "None raised." |
| Extraction table has 9 columns (4 new) | OK |
| JavaScript exceptions or console errors | none |
| Fix made during the test | with 9 columns the extraction table squeezed Name/Dates into narrow strips; it now scrolls sideways (`.scroll` wrapper, `min-width:1000px`). HTML/CSS only, scorer unaffected. |

## Not done / limits

- Mobile layout: long file names in the checklist's Detail column run past the card edge at 390 px wide. This was already true before Intent 1; left as is.
- No live run (`--live` costs money; optional in Intent 3).
- `expected.json` already holds XC-ALTER (B15, B16), XC-BANK-ADDR (B18) and `lookup`; Intent 1 scoring filters them out as §5.1 says.
