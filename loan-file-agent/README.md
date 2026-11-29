# loan-file-agent

Prototype of **idea A, loan file assembly** from the Amihan Cohort 1 Inclusive Payments road map.
It starts from a copy of RuriBot (`ruri-bot/prototype/`, untouched) and adds cross-checks, a cited loan file,
a borrower message in English and Tagalog, a case timeline, time and cost per file, and a bank-records lookup.
The model only reads documents; the officer makes every decision.

**Synthetic data only. Clause IDs are placeholders. No database, no deploy.**

- Plan and specs: [PLAN.md](PLAN.md)
- Rules for Claude: [CLAUDE.md](CLAUDE.md)
- AI-DLC record (requirements, code plans, test results, approvals): [aidlc-docs/](aidlc-docs/)

## Run

```bash
cd app
.venv/bin/python generate_samples.py                       # synthetic borrowers (after Intent 1)
DEMO_OFFLINE=1 .venv/bin/uvicorn app:app --port 8000       # offline demo, no API key
# or live: export ANTHROPIC_API_KEY=... ; .venv/bin/uvicorn app:app --port 8000
.venv/bin/python score.py                                   # offline score (after Intent 1)
```

Recreate the venv if needed: `uv venv --python 3.12 .venv && uv pip install -r requirements.txt --python .venv/bin/python`.
