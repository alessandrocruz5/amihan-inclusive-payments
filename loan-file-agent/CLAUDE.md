# loan-file-agent: rules for Claude

`PLAN.md` is the source of truth. Read §0, §1, §3 and §4 before writing code. Build intents in order (§3, §5).

## AI-DLC process (PLAN.md §3)
- Work in stages: requirements → code plan → code → build and test. Write each stage's file in `aidlc-docs/intent-N/`.
- **Stop and wait for the person's approval** after `requirements.md` and after `build-and-test.md`. Never skip a gate or approve on the person's behalf.
- Keep `aidlc-docs/aidlc-state.md` current and append every question, answer, approval and change request to `aidlc-docs/audit.md` (Asia/Manila time).

## Guardrails (from the Amihan road map, Part 7)
- The agent prepares; a person decides. No code path may approve, decline, score or move money. No approve/decline buttons.
- Every statement in a loan file cites a record or a rule (`[src: …]`, `[rule: …]`, `[record: …]`). If nothing covers it, say so and flag it.
- Use exact matching for customer data (bank CSVs); never fuzzy-match a customer.
- Fictional data only. Never add or commit real customer data.
- Log every document read and every step to the case timeline (`app/runs/*.json`).

## Project rules
- Never edit anything outside `loan-file-agent/` (especially `ruri-bot/`).
- Prototype only: no database, auth, deploy or new infrastructure. No new pip dependencies.
- Work from `loan-file-agent/app/` with `.venv/bin/python` (Python 3.12).
- The model only reads documents. Checklist, cross-checks, loan file, messages and lookup are plain code.
- UI renders untrusted text with `textContent` only.
- Done means `.venv/bin/python score.py` prints 20/20 PASS offline (plus the loan-file checks from Intent 2). Paste the output; never edit `expected.json` to make a test pass unless PLAN.md §6 says the expectation is wrong.
- Model prices: get them from the `claude-api` skill, never from memory.
