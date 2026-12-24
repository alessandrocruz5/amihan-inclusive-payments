---
type: prompt
plan: "[[2026-12-22-ruri-telegram-agents]]"
id: "04"
unit:
status: done
model: sonnet
effort: medium
depends_on: ["01"]
parallel_group: D
files:
  create:
    - ruribot-hermes/mcp-server/internal/policy/agri.yaml
    - ruribot-hermes/mcp-server/internal/core/seed/customers.csv
    - ruribot-hermes/mcp-server/internal/core/seed/loans.csv
    - ruribot-hermes/mcp-server/testdata/export_golden.py
    - ruribot-hermes/mcp-server/testdata/golden/*.json
    - ruribot-hermes/mcp-server/testdata/golden/prompt.txt
    - ruribot-hermes/mcp-server/testdata/samples/B14/*.png
    - ruribot-hermes/mcp-server/testdata/samples/B14-R/*.png
  modify: []
  delete: []
---
# 04 · Golden fixtures, prompt, sidecars, seed

## Task
Rebuild the Python reference environment and confirm the scorer still gives 20/20. Copy the agri policy and the bank export. Then write `export_golden.py`. It runs the **unchanged** Python rules on the 20 borrowers plus B14-R and writes:
- one golden fixture per borrower;
- the reader prompt;
- a sha256 → sidecar index;
- copies of the B14 and B14-R photos.

The Go port (05–06), the reader (08) and the tool tests (10, 16) must all reproduce or consume these.

## Context
- Repo root: the output of `git rev-parse --show-toplevel`. Plan: `docs/plans/2026-12-22-ruri-telegram-agents/2026-12-22-ruri-telegram-agents.md`. Read **S11** (outputs), **D5**, **D18** and **D22** (golden pin).
- **`loan-file-agent/` is read-only** (D18). Import its modules and read its files, but never write there. The only allowed side effects:
  - the git-ignored `.venv`;
  - `__pycache__`: set `sys.dont_write_bytecode = True` anyway;
  - the scorer's own new `reports/score-offline-*.md`. Delete only the untracked files the run created: capture `git ls-files -o --exclude-standard reports/` before the run and remove only the new ones (the Done-when line shows how). Never run `git clean` there: the existing reports are tracked, and other untracked files may be the user's.
- Reference code to read first:
  - `loan-file-agent/app/app.py:55-79` (`DOC_TYPES`, `PROMPT`), `:160-261` (`to_number`, `clean`, `problems_for`, `evaluate`), `:342-404` (the order of the `/check` pipeline);
  - `crosscheck.py` (`run`, `IMPLEMENTED`), `lookup.py` (`BANK`, `lookup`), `loanfile.py` (`build_loan_file`), `messages.py` (`gap_text`), `caselog.py:70-80` (`compare`);
  - `score.py:162-184` (`comparable`).
- Samples: `loan-file-agent/app/samples/borrowers/{B01..B20,B14-R}/`, each with `*.png` + `*.json` sidecars + `expected.json` (`applicant`, `status`, `unrecognised`, `extra`, `flags`, `lookup`; B14-R also has `return_of: "B14"`).
- Pin `TODAY = date(2026, 11, 29)` and `CASE_ID = "GOLDEN"`.

### Steps
1. **Python env.**
   - `cd loan-file-agent/app && uv venv --python 3.12 .venv && uv pip install --python .venv/bin/python -r requirements.txt`.
   - Then `.venv/bin/python score.py` must print `RESULT: PASS` (20/20).
   - Then delete only the report files that run created (see above).
   - If it doesn't pass, **stop and report**. Don't fix anything in `loan-file-agent/`.
2. **`internal/policy/agri.yaml`:** `cp loan-file-agent/app/policy.yaml`. Check it with `cmp`.
3. **Core seed:** `internal/core/seed/customers.csv` and `loans.csv` are **byte-identical** copies of `loan-file-agent/app/data/bank_export/*.csv`. No extra columns: SMS is gone (D11), so no mobile.
4. **`testdata/export_golden.py`** (stdlib + the reference modules only):
   - **Paths.** `HERE = Path(__file__).resolve().parent`, `ROOT = HERE.parents[2]` (repo root), `APP = ROOT/"loan-file-agent"/"app"`, `SEED = HERE.parent/"internal"/"core"/"seed"`, `OUT = HERE/"golden"`, `SAMPLES_OUT = HERE/"samples"`.
   - **Before importing:** `sys.dont_write_bytecode = True`, `os.environ["DEMO_OFFLINE"] = "1"`, `os.environ.pop("ANTHROPIC_API_KEY", None)`, `sys.path.insert(0, str(APP))`. Then `import app, crosscheck, lookup, loanfile, messages, caselog`, then `lookup.BANK = SEED`.
   - **Per borrower.** For each `id` in sorted dir names matching `^B\d{2}(-R)?$`:
     - `exp = json.load(expected.json)`, `applicant = exp["applicant"]`.
     - `pngs = sorted(dir.glob("*.png"))`.
     - `raw = [(p.name, json.loads(p.with_suffix(".json").read_text())) for p in pngs]`.
     - `docs = {n: app.clean(r) for n, r in raw}`.
     - `items, unrec, extra = app.evaluate(applicant, docs, TODAY)`.
     - `lk = lookup.lookup(applicant)`.
     - `flags = crosscheck.run(docs, TODAY, app.CROSS_CHECKS, lk, None)`.
     - `checks_run = [app.CROSS_CHECKS[x]["clause"] for x in crosscheck.IMPLEMENTED]`.
     - `md = loanfile.build_loan_file(applicant, items, flags, docs, unrec, extra, lk, {"case_id": CASE_ID, "prepared": TODAY.isoformat(), "checks_run": checks_run})["markdown"]`.
     - `msgs = {l: messages.gap_text(applicant, items, unrec, l) for l in ("en", "tl")}`.
     - `recheck`: for `B14-R` only, `caselog.compare({"case_id": "GOLDEN-B14", "created_at": None, "items": <B14 items>, "flags": <B14 flags>}, items, flags)`. Otherwise `None`.
   - **Assert.** Re-implement `score.py`'s `comparable` inline: the status map; sorted unrecognised and extra; sorted flag ids; lookup as `found:<id>` or the bare status. It must equal `expected.json` for every borrower. On any mismatch print the diff and `sys.exit(1)`.
   - **Write fixtures.** `OUT/<id>.json` in the S11 shape: `raw`/`docs` as lists of `[name, obj]`; keys `id, product ("agri"), applicant, today, case_id, raw, docs, items, unrecognised, extra, lookup, flags, checks_run, loan_file_markdown, messages, recheck`; written with `json.dumps(obj, indent=2, ensure_ascii=False) + "\n"`.
   - **Write the prompt.** `OUT/prompt.txt` = `app.PROMPT` written **exactly**: `write_text(app.PROMPT, encoding="utf-8")`, no added newline.
   - **Write the sidecar index.** `OUT/sidecars.json` = `{sha256(png bytes).hexdigest(): sidecar dict}` over **every** borrower's PNGs. If a sha repeats with a *different* sidecar, exit 1. Same format as the fixtures, keys sorted.
   - **Copy samples.** `SAMPLES_OUT/B14/*.png` and `SAMPLES_OUT/B14-R/*.png` = `shutil.copyfile` of those borrowers' PNGs (byte copies, same names).
   - Print `exported N fixtures, M sidecars` and exit 0.
5. **Run it:** `loan-file-agent/app/.venv/bin/python ruribot-hermes/mcp-server/testdata/export_golden.py`.

## Do not
- Edit anything under `loan-file-agent/` or `ruri-bot/` (D18). The `.venv` and the cleaned scorer reports are the only allowed side effects.
- Hand-edit golden JSON, or "fix" an expectation.
- Add pip dependencies.
- Create or switch branches, commit, or push.

## Done when
```bash
cmp ruribot-hermes/mcp-server/internal/policy/agri.yaml loan-file-agent/app/policy.yaml
cmp ruribot-hermes/mcp-server/internal/core/seed/customers.csv loan-file-agent/app/data/bank_export/customers.csv
cmp ruribot-hermes/mcp-server/internal/core/seed/loans.csv loan-file-agent/app/data/bank_export/loans.csv
loan-file-agent/app/.venv/bin/python ruribot-hermes/mcp-server/testdata/export_golden.py   # exported 21 fixtures, … sidecars
ls ruribot-hermes/mcp-server/testdata/golden/B*.json | wc -l   # 21
for f in loan-file-agent/app/samples/borrowers/B14/*.png; do cmp "$f" "ruribot-hermes/mcp-server/testdata/samples/B14/$(basename "$f")"; done
(cd loan-file-agent/app && before=$(git ls-files -o --exclude-standard reports/); .venv/bin/python score.py; rc=$?; git ls-files -o --exclude-standard reports/ | grep -vxF -e "$before" | xargs rm -f --; exit $rc)   # RESULT: PASS
git status --porcelain loan-file-agent ruri-bot   # empty
```
- `golden/B14-R.json` has `recheck.resolved == ["identity", "farmer_registration"]`; `golden/B18.json` has a flag with `"record": "customers.csv#C0007"`; `prompt.txt` starts with `You are reading ONE document`.
