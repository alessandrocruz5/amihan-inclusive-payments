---
name: loan-file-assembly
description: Assemble a loan file for a case: read documents, find gaps, draft the loan packet, and propose a borrower reminder.
---

1. `get_case`, then `get_customer` (watch for possible duplicate records) and `get_loan_history` (note the "as of" date).
2. For each photo the officer sends: `extract_document`, show the fields, then `attach_document` once the officer confirms.
3. `check_completeness` to get the gap list. Never mark an item done yourself.
4. `search_policy` for any rule you mention; include the citation.
5. `get_deposit_summary` for the cash-flow check.
6. When the file is ready: `draft_loan_packet` for the loan officer. Say plainly that a person decides.
7. If documents are missing: propose a `queue_borrower_sms` and wait for the officer's approval prompt. One SMS per case per day.
