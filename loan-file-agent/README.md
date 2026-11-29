# loan-file-agent

Prototype of **idea A, loan file assembly** from the Amihan Cohort 1 Inclusive Payments road map.
It starts from a copy of RuriBot (`ruri-bot/prototype/`, untouched) and adds cross-checks, a cited loan file,
a borrower message in English and Tagalog, a case timeline, time and cost per file, and a bank-records lookup.
The model only reads documents; the officer makes every decision.

**Synthetic data only. Clause IDs are placeholders. No database, no deploy.**

- Plan and specs: [PLAN.md](PLAN.md)
- Rules for Claude: [CLAUDE.md](CLAUDE.md)
- AI-DLC record (requirements, code plans, test results, approvals): [aidlc-docs/](aidlc-docs/)
- Workshop demo script (10 minutes): [DEMO.md](DEMO.md)

## Run

```bash
cd app
.venv/bin/python generate_samples.py                       # regenerate the 20 synthetic borrowers (dates are relative to today)
DEMO_OFFLINE=1 .venv/bin/uvicorn app:app --port 8000       # offline demo, no API key; pick a borrower B01-B20
# or live: export ANTHROPIC_API_KEY=... ; .venv/bin/uvicorn app:app --port 8000
.venv/bin/python score.py                                   # offline score: must print 20/20 PASS
.venv/bin/python score.py --live [--only B07,B15]           # live reading score (costs a little; not run yet)
```

The committed samples use dates relative to the day they were generated (2026-11-29). If `score.py` starts
failing on dates (e.g. a clearance becomes "too old"), rerun `generate_samples.py`.

Status (2026-11-29): Intents 1-5 done and approved (Intent 4: Past cases, reopen, download; Intent 5: re-check a returning borrower against a past case, officer field visit, cost/time summary, case filter, print); offline score 20/20. Not yet done: a live scoring run,
a native-speaker check of the Tagalog drafts, and an agent loop / borrower chat (road map Part 7; kept out of
scope for now, see `aidlc-docs/audit.md`).

Recreate the venv if needed: `uv venv --python 3.12 .venv && uv pip install -r requirements.txt --python .venv/bin/python`.
