# Intent 3 — Build and test

Stage 4 of 4 · 2026-11-29 Asia/Manila · Status: **approved by Ian 2026-11-29 ("Continue")**

## Acceptance command

`cd app && .venv/bin/python score.py` (exit 0; samples unchanged since Intent 1)

```
mode=offline  model=-  today=2026-11-29 (Asia/Manila)

names_match('Maria Teresa Santos', 'Ma. Teresa Santos') -> True  PASS
names_match('Juan Dela Cruz Jr.', 'Juan Dela Cruz') -> True  PASS
names_match('Juan M. Dela Cruz', 'DELA CRUZ, JUAN M.') -> True  PASS
names_match('Ana Bautista', 'Analyn Bautista') -> False  PASS

ID   Applicant              Result      ms  Diff
B01  Juan M. Dela Cruz      PASS       8.2  
B02  Pedro Santos Reyes     PASS       3.3  
B03  Ana Bautista           PASS       2.6  
B04  Ramon Aquino           PASS       9.3  
B05  Liza Fernandez         PASS       2.7  
B06  Carlo Mendoza          PASS       2.3  
B07  Rosa Villanueva        PASS       2.3  
B08  Mario Garcia           PASS       2.2  
B09  Elena Ramos            PASS       2.2  
B10  Jose Torres            PASS       2.8  
B11  Nena Castillo          PASS       2.7  
B12  Maria Teresa Santos    PASS       2.4  
B13  Benjamin Cruz Jr.      PASS       2.3  
B14  Teresa Lopez           PASS       2.3  
B15  Antonio Dizon          PASS       2.3  
B16  Gloria Navarro         PASS       2.9  
B17  Ricardo Pascual        PASS       2.8  
B18  Imelda Ocampo          PASS       2.7  
B19  Fernando Aguilar       PASS       2.6  
B20  Carmela Reyes          PASS       2.3  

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

Scored keys: status, unrecognised, extra, flags, lookup; flags: XC-ADDR, XC-ALTER, XC-BANK-ADDR, XC-DATE, XC-FARM
Also per borrower: loan-file hard checks 1-3 (incl. section 5 Bank records), case file + timeline order, Tagalog message
20/20 correct · avg 3.2 ms per borrower
Totals: 63 ms · 0 input + 0 output tokens · cost n/a
Name cases: 4/4 PASS
Case endpoint checks: 9/9 PASS
RESULT: PASS

Report: reports/score-offline-20261129-1140.md
```

## Other checks

| Check | Result |
|---|---|
| Decoys: B01 "Juan M. Dela Cruz" vs C0001 "Juan Dela Paz"; B17 "Ricardo Pascual" vs C0005 "Ricardo Pascual Santos" | not matched (B01 not_found, B17 → C0003 only) |
| Ambiguous path (no sample triggers it): two records "Ana Cruz" / "Cruz, Ana" | `ambiguous [C1, C2]`; loan-file line "More than one possible record (C1, C2); officer to confirm [record: customers.csv#C1,C2]" |
| Loan file B17 / B18 section 5 and flag lines | as §4.10; B18 flag cites `[rule]`, `[src]` ×3 and `[record: customers.csv#C0007]` |
| R8 with a fake API client: reply stopped at `max_tokens`, and at `refusal` | document unreadable, note "reader stopped early (…); check this document by hand", tokens kept (5 in / 7 out) |
| Browser (headless Chrome), all 20 borrowers: Bank records card, section 5 in the loan file, one `bank_lookup` timeline row, expected flags (B08 XC-ADDR, B09 XC-FARM, B10 XC-DATE, B15/B16 XC-ALTER, B18 XC-BANK-ADDR) | 20/20, no JS errors |

## Fixed during testing

- The B18 flag read "Address on documents matches the bank's customer record: bank record C0007 …", which could be misread as saying the addresses match. The message now starts "address differs from bank record C0007 …", like the other flags ("… differs …").
- A reply cut off at `max_tokens` lost its token count; it's now kept, so the case cost stays honest.

## Not done / limits

- **No live run** (Q1, default skip). Live accuracy on the blurred ID (B07) and the altered documents (B15, B16) is still unmeasured. Run it with `ANTHROPIC_API_KEY=… .venv/bin/python score.py --live` (≈ 130 images on Haiku 5.5, well under USD 1).
- XC-ALTER only passes on what the reader reports seeing. It is a hint, not detection of forgery.
- Tagalog is still a draft; clause IDs are still placeholders.
