# AI-DLC audit log

Append-only. Times are Asia/Manila. Newest entries at the bottom.

## 2026-11-29 · Intent 0 · Setup and planning
- Read the road map PDF and the RuriBot code; matched the doc against the code.
- Decided (Ian): build idea A (loan file assembly), prototype only, no database, quick cycle; Ian's work goes in `loan-file-agent/`, `ruri-bot/` stays untouched.
- Decided (Ian): follow AI-DLC without installing the `aidlc` CLI; everything shared lives in the repository as markdown in `aidlc-docs/`.
- Done: copied `ruri-bot/prototype/` to `loan-file-agent/app/`, created the Python 3.12 venv, verified the original 6-document sample passes offline.
- Found: name matching gives false mismatches for "Ma." vs "Maria" and for "Jr." suffixes (fixed in Intent 1).
- Wrote PLAN.md, CLAUDE.md, README.md.
