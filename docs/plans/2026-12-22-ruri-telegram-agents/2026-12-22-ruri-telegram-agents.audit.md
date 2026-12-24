# Audit report: [[2026-12-22-ruri-telegram-agents]]

## Audit · ruri-telegram-agents · 2026-12-22 · Codex (model not recorded) · BLOCK
Status: applied 2026-12-22: 3 applied, 0 disputed

> Codex reported this section as saved here, but the file didn't exist when `/apply-review` ran: its sandbox
> likely couldn't write the plan folder. Rebuilt from the summary Codex printed in chat. The full evidence
> and the Prompt for Claude weren't kept.

Verdict: BLOCK. 2 BLOCK, 1 FIX, 0 NOTE.

- **BLOCK, Retention.** The plan stores borrower photos and Hermes transcripts, but deletion is only a manual
  after-demo step. The project constraint purges audit rows daily, and no retention policy covers the new
  sensitive data.
- **BLOCK, False clean-tree verification.** The end-to-end commands run `git clean -fq reports/`, which can
  delete untracked files that were already there. The working tree already has untracked Hermes runtime files,
  so the plan's clean-tree assumptions are unsafe.
- **FIX, Verification commands.** The command block uses `cd` on separate lines. A failed `cd` can leave later
  commands running from the wrong directory. Wrap each in a subshell or use `set -e`.

### Outcome (Claude, /apply-review, 2026-12-22)

| Finding | Result | Evidence and change |
|---|---|---|
| BLOCK Retention | Applied | The cited rule (daily `/cron/purge`) belongs to `ruri-bot/prototype`, not `ruribot-hermes/`, but the risk holds: "Retention automation" was a non-goal, `audit.args` would keep applicant names forever, and the bot is open to the public. The user chose automated 30-day retention: new D24; P07 `store.Purge` + tests; P15 compose `pruner` + README; P03 SPIKE item 12; S7 notice sentence; S8/S9; D4 never-cut list. |
| BLOCK Clean-tree | Applied as FIX (severity disputed) | `loan-file-agent/app/reports/*.md` are tracked and nothing there was untracked, so `git clean` only removed the scorer's new output. The untracked runtime files are in `hermes-ruribot/`, outside every clean or porcelain check in the plan. Still narrowed: the scorer line deletes only the untracked files the run created (tested in a scratch repo). Plan Commands, P04 steps and the Blast radius row updated. |
| FIX `cd` lines | Applied | Worse than reported: Claude Code's Bash keeps the cwd between calls, so line 2's `cd` fails after line 1 and the repo-root guards (`test ! -f ruribot-hermes/…`) pass vacuously. Every `cd` line in the plan and 12 prompts is now `( cd … && … )`. |

**Found while applying (Claude):**
- **BLOCK, P01 overwrote the root `CLAUDE.md`.** The file has been tracked since `4c2e5e3` and holds the
  prototype's Review constraints. The plan called it "new", P01 said to write "exactly these five headings",
  Done-when expected 5, and Rollback ran `git rm … CLAUDE.md`. Fixed: P01 only adds lines under the six
  existing headings, and Done-when checks 6 headings, no removed lines and `LIVE_PROCESSING_APPROVED`.
  Rollback restores the file from `c75bd03`. Change list, Blast radius, D19 and Context updated.
- **NOTE, Repo path.** All 16 prompts gave `/home/apa/Code/amihan-inclusive-payments`. Replaced with
  `git rev-parse --show-toplevel` (user's choice).
- **NOTE, `hermes-ruribot/`.** An earlier Hermes deployment with a name close to `ruribot-hermes/`; the plan
  didn't mention it. Added to D18's read-only list and to P01's Project line. Its `.gitignore` doesn't cover
  `gateway/`, `cache/` and `.local/` (the untracked files in `git status`). That's outside this plan; fix it separately.
