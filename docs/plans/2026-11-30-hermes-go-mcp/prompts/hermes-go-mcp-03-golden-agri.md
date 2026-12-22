---
type: prompt
plan: "[[2026-11-30-hermes-go-mcp]]"
id: 03
unit:
status: todo
model: sonnet
effort: medium
depends_on: [01]
parallel_group: B
files:
  create:
    - ruribot-hermes/mcp-server/internal/policy/agri.yaml
    - ruribot-hermes/mcp-server/internal/core/seed/customers.csv
    - ruribot-hermes/mcp-server/internal/core/seed/loans.csv
    - ruribot-hermes/mcp-server/testdata/export_golden.py
    - ruribot-hermes/mcp-server/testdata/golden/*.json
  modify: []
  delete: []
---
# 03 · Golden fixtures (agri) and core seed

## Task
Rebuild the Python reference environment and confirm the scorer still gives 20/20. Copy the agri policy and write the synthetic core seed. Then write `export_golden.py`: it runs the **unchanged** Python rules on the 20 borrowers plus B14-R and writes one golden fixture per borrower, which the Go port (prompts 04–05) must reproduce exactly.

## Context
- Repo root `/home/apa/Code/amihan-inclusive-payments`. Plan: `docs/plans/2026-11-30-hermes-go-mcp/2026-11-30-hermes-go-mcp.md`. Read **S7** (fixture format), **D4**, **D8** and **D13**.
- **`loan-file-agent/` is read-only** (D8). Import its modules and read its files, but never write there. The only allowed side effects:
  - the git-ignored `.venv`;
  - `__pycache__`: set `sys.dont_write_bytecode = True` anyway;
  - the scorer's own `reports/score-offline-*.md`, which you delete with `git clean -fq reports/` from `loan-file-agent/app`.
- Reference code to read first:
  - `loan-file-agent/app/app.py:160-261`: `to_number`, `clean`, `problems_for`, `evaluate`.
  - `app.py:342-404`: the order of the `/check` pipeline.
  - `crosscheck.py` (`run`, `IMPLEMENTED`), `lookup.py` (`BANK`, `lookup`), `loanfile.py` (`build_loan_file`), `messages.py` (`gap_text`), `caselog.py:70-80` (`compare`).
  - `score.py:162-184`: `comparable`, the scored keys.
- Samples: `loan-file-agent/app/samples/borrowers/{B01..B20,B14-R}/`, each with `*.png` + `*.json` sidecars + `expected.json` (`applicant`, `status`, `unrecognised`, `extra`, `flags`, `lookup`; B14-R also has `return_of: "B14"`).
- Sample date: the samples were generated on **2026-11-29** (D13), so pin `TODAY = date(2026, 11, 29)` and `CASE_ID = "GOLDEN"`.

### Steps

1. **Python env.**
   - `cd loan-file-agent/app && uv venv --python 3.12 .venv && uv pip install --python .venv/bin/python -r requirements.txt`.
   - Then `.venv/bin/python score.py` must print `RESULT: PASS` (20/20).
   - Then `git clean -fq reports/`.
   - If it doesn't pass, **stop and report**. Don't fix anything in `loan-file-agent/`.
2. **`internal/policy/agri.yaml`.** A byte-identical copy of `loan-file-agent/app/policy.yaml` (`cp`). Check it with `cmp`.
3. **Core seed** in `internal/core/seed/`:
   - `customers.csv` = `loan-file-agent/app/data/bank_export/customers.csv` with one extra **last** column, `mobile`. Every value is empty (D4: no real person can be texted).
   - `loans.csv` = a byte-identical copy of `loans.csv`. Don't add columns: the lookup output includes every loans column.
4. **`testdata/export_golden.py`** (stdlib + the reference modules only):
   - **Paths.** `HERE = Path(__file__).resolve().parent`, `ROOT = HERE.parents[2]` (repo root), `APP = ROOT/"loan-file-agent"/"app"`, `SEED = HERE.parent/"internal"/"core"/"seed"`, `OUT = HERE/"golden"`.
   - **Before importing:** `sys.dont_write_bytecode = True`, `os.environ["DEMO_OFFLINE"] = "1"`, `os.environ.pop("ANTHROPIC_API_KEY", None)`, `sys.path.insert(0, str(APP))`. Then `import app, crosscheck, lookup, loanfile, messages, caselog`, then `lookup.BANK = SEED`.
   - **Per borrower.** For each `id` in sorted dir names matching `^B\d{2}(-R)?$`:
     - `exp = json.load(expected.json)`, `applicant = exp["applicant"]`.
     - `pngs = sorted(dir.glob("*.png"))`.
     - `raw = [(p.name, json.loads(p.with_suffix(".json").read_text())) for p in pngs]`.
     - `docs = {n: app.clean(r) for n, r in raw}` (insertion order = sorted).
     - `items, unrec, extra = app.evaluate(applicant, docs, TODAY)`.
     - `lk = lookup.lookup(applicant)`.
     - `flags = crosscheck.run(docs, TODAY, app.CROSS_CHECKS, lk, None)`.
     - `checks_run = [app.CROSS_CHECKS[x]["clause"] for x in crosscheck.IMPLEMENTED]`.
     - `md = loanfile.build_loan_file(applicant, items, flags, docs, unrec, extra, lk, {"case_id": CASE_ID, "prepared": TODAY.isoformat(), "checks_run": checks_run})["markdown"]`.
     - `msgs = {l: messages.gap_text(applicant, items, unrec, l) for l in ("en", "tl")}`.
     - `recheck`: for `B14-R` only, `caselog.compare({"case_id": "GOLDEN-B14", "created_at": None, "items": <B14 items>, "flags": <B14 flags>}, items, flags)`. Otherwise `None`.
   - **Assert.** Re-implement `score.py`'s `comparable` inline: the status map; sorted unrecognised and extra; sorted flag ids; lookup as `found:<id>` or the bare status. It must equal `expected.json` for every borrower. On any mismatch print the diff and `sys.exit(1)`. This proves that patching `lookup.BANK` changed nothing.
   - **Write** `OUT/<id>.json` in the S7 shape. `raw` and `docs` are lists of `[name, obj]` pairs. Keys: `id, product ("agri"), applicant, today, case_id, raw, docs, items, unrecognised, extra, lookup, flags, checks_run, loan_file_markdown, messages, recheck`. Use `json.dumps(obj, indent=2, ensure_ascii=False) + "\n"`.
   - Print `exported N fixtures` and exit 0.
5. **Run it:** `loan-file-agent/app/.venv/bin/python ruribot-hermes/mcp-server/testdata/export_golden.py`. It must write 21 files.

## Do not
- Edit anything under `loan-file-agent/` or `ruri-bot/` (D8). The `.venv` and the cleaned scorer reports are the only allowed side effects.
- Hand-edit golden JSON, or "fix" an expectation.
- Add pip dependencies.
- Create or switch branches, commit, or push.

## Done when
```bash
cmp ruribot-hermes/mcp-server/internal/policy/agri.yaml loan-file-agent/app/policy.yaml
cmp ruribot-hermes/mcp-server/internal/core/seed/loans.csv loan-file-agent/app/data/bank_export/loans.csv
head -1 ruribot-hermes/mcp-server/internal/core/seed/customers.csv   # customer_id,full_name,birth_date,address,member_since,mobile
loan-file-agent/app/.venv/bin/python ruribot-hermes/mcp-server/testdata/export_golden.py   # exported 21 fixtures
ls ruribot-hermes/mcp-server/testdata/golden/*.json | wc -l   # 21
cd loan-file-agent/app && .venv/bin/python score.py; rc=$?; git clean -fq reports/; exit $rc   # RESULT: PASS
git status --porcelain loan-file-agent ruri-bot   # empty
```
- `golden/B14-R.json` has `recheck.resolved == ["identity", "farmer_registration"]`, and `golden/B18.json` has a flag with `"record": "customers.csv#C0007"`.
