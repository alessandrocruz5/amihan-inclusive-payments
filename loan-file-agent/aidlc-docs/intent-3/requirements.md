# Intent 3 — Requirements: bank lookup, alteration flag

Stage 1 of 4 · Written 2026-11-29 11:39 Asia/Manila · Status: **approved by Ian 2026-11-29 ("Continue"; Q1: live run skipped)**

Source of truth: PLAN.md §4.5, §4.6 (section 5), §4.8, §4.10, §4.11, §5.3, §6. Plus one change request from Ian (R8).

## Intent (restated)

Show the officer what the bank already knows about the applicant, using **exact** name matching against the fake bank export and never guessing between two records. Flag an address that differs from the bank's record, and flag visible signs of editing on a document for the officer to inspect. Neither flag changes the checklist, and nothing scores the borrower or calls them a good or bad payer.

## Requirements

| # | Requirement | Source |
|---|---|---|
| R1 | New `app/lookup.py`: reads `data/bank_export/customers.csv` and `loans.csv`; `lookup(applicant)` matches with `names_equal` only. 0 matches → `{"status":"not_found"}`; 1 → `{"status":"found","customer_id","member_since","address","loans":[...],"summary":{counts by status}}`; more than 1 → `{"status":"ambiguous","candidates":[ids]}`. Does not import `app`. | §4.10 |
| R2 | Loan file section **5. Bank records**, using the exact §4.10 line formats (`[record: customers.csv#<id>]`, `[record: loans.csv#<ids>]`, not-found and ambiguous lines). | §4.6, §4.10 |
| R3 | **XC-BANK-ADDR** in `crosscheck.py`: bank record found, its `barangay_key` not among the residence keys, and those keys are non-empty → flag. | §4.5 |
| R4 | **XC-ALTER** in `crosscheck.py`: any legible doc with non-empty `alteration_signs` → one flag listing all such files; message `possible alteration: <signs> — inspect the original`. Never changes a checklist status. | §4.5 |
| R5 | Timeline step `bank_lookup` between `cross_checks` and `loan_file_built`; the case record's `lookup` field filled in; `/check` returns `lookup`. | §4.8, §4.4 |
| R6 | UI **Bank records** card between "Message for the borrower" and "Case record". `textContent` only. | §4.11 |
| R7 | `score.py`: `SCORED_KEYS += lookup`; `IMPLEMENTED_FLAGS += XC-ALTER, XC-BANK-ADDR`; the timeline check expects `bank_lookup`. Offline must reach 20/20 with all keys and flags. | §5.3 |
| R8 | **Change request (Ian):** fix the possible live-read truncation in `read_live` (`max_tokens=500` while Haiku 5.5 thinks by default). Use the setting the `claude-api` skill documents, and treat a reply cut off at `max_tokens` (or refused) as unreadable, with a clear note. | audit 2026-11-29 11:38 |

## Acceptance checks

1. Offline `score.py` → **20/20 PASS**, now also scoring `lookup` and all five flags (B15/B16 XC-ALTER, B17 found:C0003, B18 found:C0007 + XC-BANK-ADDR), with the loan-file and case checks from Intent 2 still passing.
2. The decoys hold: B01 does not match C0001 (Juan Dela Paz) and B17 does not match C0005 (Ricardo Pascual Santos).
3. Bank records card shown for B17, B18 and a not-found borrower (headless Chrome).

## Decisions where the plan is silent (tell me if any is wrong)

- **Order of steps:** the bank lookup runs right after the document cross-checks. Its timeline event records the lookup status and whether XC-BANK-ADDR was raised, so the step order stays as §4.8 lists it.
- **Citing the bank record on the XC-BANK-ADDR flag:** the flag gets an extra `record` field (`customers.csv#C0007`), so its loan-file line cites `[record: …]` as well as `[rule: …]` and `[src: …]`.
- **Written-off loans:** §4.10's past-loans line has no "written off" slot. I add `, <w> written off` only when that count is above 0 (none in the sample data). With no past loans the line is `- Past loans: 0 [record: loans.csv]`.
- **Hyphen in the decline-word check:** the XC-ALTER message uses "—", which the decision-word check doesn't care about. The words "alteration" and "inspect" don't trip it either.

## Question

**Q1. Optional live run (PLAN.md §5.3).** `score.py --live` sends the 20 synthetic borrowers (≈ 130 images) to `claude-haiku-5-5`. At USD 0.10 / 0.50 per million tokens that should cost well under USD 1, but it needs `ANTHROPIC_API_KEY` set in this shell. Run it at the end of this intent and commit the report? (Default: **skip**; you can run it yourself later with `ANTHROPIC_API_KEY=… .venv/bin/python score.py --live`.)
