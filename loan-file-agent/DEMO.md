# Workshop demo script (10 minutes)

Follows PLAN.md §7. Every result below is what the offline demo shows today (synthetic data, 2026-11-29 samples).

## Before you start (2 minutes, before the session)

```bash
cd loan-file-agent/app
.venv/bin/python generate_samples.py      # only if the samples are stale (dates are relative to the day they were made)
.venv/bin/python score.py                 # must print RESULT: PASS (20/20); keep this terminal open for step 7
DEMO_OFFLINE=1 .venv/bin/uvicorn app:app --port 8000
```

Open http://127.0.0.1:8000. The orange banner says **OFFLINE DEMO**: say so out loud, as answers come from sidecar files, not a model.

## Script

| # | Time | Do | Show | Say |
|---|---|---|---|---|
| 1 | 0:00 | — | Title | "Loan officers build each agri loan file by hand; missing items send the farmer back, again and again. This prepares the file. The officer decides." |
| 2 | 0:45 | Select **B14 · Teresa Lopez** → *Run sample borrower* | "4 of 6 requirements met – 1 missing, 1 need replacing": expired ID, missing RSBSA, unrelated photo not matched. Message card: click **Tagalog** | "One list, one visit. Every item cites a clause. Tagalog is a draft, and a native speaker checks it before any borrower sees it." |
| 3 | 2:00 | Run **B08 · Mario Garcia**, then **B09 · Elena Ramos** | Cross-check flags: B08 **XC-ADDR** (clearance says Malinis, ID and application say San Isidro); B09 **XC-FARM** (RSBSA 3.5 ha vs 1.8 ha) | "A checklist can't catch these: every document is present, but they disagree. Flags are for the officer; they never change the checklist." |
| 4 | 3:30 | Run **B18 · Imelda Ocampo** | Bank records card: existing customer C0007 since 2018, 1 past loan paid late; flag **XC-BANK-ADDR** (bank says Bagong Silang) | "Exact-name lookup in the bank's export. It never guesses: two possible records are shown for the officer to pick. No score, no 'good or bad payer'." |
| 5 | 5:00 | Scroll to **Loan file** on B18 | Section 5 Bank records; every line ends in `[src: …]`, `[rule: …]` or `[record: …]`; footer | "Built by plain code, not by the model, so every line has a source by construction. Last line: the officer decides." |
| 6 | 6:15 | Scroll to **Case record**; add a note, e.g. officer "Demo", note "Asked for the farm lease" | Timeline: received → each document read (ms, tokens, cost) → checklist → cross-checks → bank lookup → loan file → your note | "The audit trail examiners ask for. No approve or decline button: the officer's decision stays in their system." |
| 7 | 7:30 | Switch to the terminal from setup | `20/20 correct`, name cases, case endpoint checks | "Offline, the rules score 20 out of 20 borrowers. Live reading accuracy is not measured yet: that's the next run." |
| 8 | 8:30 | — | — | Honest limits (below) |

Optional if time allows: **B15 · Antonio Dizon** shows **XC-ALTER** ("patch over cash-in amount, mismatched font — inspect the original"). Say it is a hint from the reader, not forgery detection.

## Honest limits (step 8)

- Synthetic data only; clause IDs (`POL-AGRI-x.y`) are placeholders, not a real bank's policy.
- The alteration flag is a hint, not detection.
- Time and cost savings are unmeasured: there is no baseline from a pilot bank yet.
- Tagalog is a draft, pending a native speaker's check.
- Live reading of blurred or altered photos is untested (`score.py --live` not run yet).
- Not built yet: the agent loop and borrower chat from the road map's Part 7; overlap with Higala to confirm with Talino.

## If something goes wrong

- Page shows "No reader configured": the server was started without `DEMO_OFFLINE=1`.
- A borrower shows an unexpected "too old" or "expired": the samples are stale; stop the server, run `generate_samples.py`, start again.
- Port busy: use `--port 8001`.
