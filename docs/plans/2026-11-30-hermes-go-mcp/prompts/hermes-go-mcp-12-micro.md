---
type: prompt
plan: "[[2026-11-30-hermes-go-mcp]]"
id: 12
unit:
status: todo
model: sonnet
effort: high
depends_on: [11]
parallel_group: J
files:
  create:
    - ruribot-hermes/mcp-server/internal/policy/micro.yaml
    - ruribot-hermes/samples/micro/generate_micro.py
    - ruribot-hermes/samples/micro/M01..M05/* (generated)
    - ruribot-hermes/mcp-server/testdata/golden/M01..M05.json (generated)
  modify:
    - ruribot-hermes/mcp-server/testdata/export_golden.py
    - ruribot-hermes/mcp-server/internal/core/seed/customers.csv
    - ruribot-hermes/mcp-server/internal/core/seed/loans.csv
    - "only if a micro fixture fails: ruribot-hermes/mcp-server/internal/rules/{evaluate,crosscheck,loanfile}.go"
  delete: []
---
# 12 · Microenterprise product *(cut first if behind schedule)*

## Task
Add the microenterprise (sari-sari) loan product from the mockups as a second policy, with 5 synthetic borrowers (images + sidecars + expectations) and two core seed rows. Then extend the golden exporter so the **same Python rules engine** produces the micro references, and make the Go port pass them.

**Cut rule (plan):** if prompt 11 isn't done by Dec 2, 12:00 Manila, skip this prompt entirely. Nothing else depends on it.

## Context
- Repo root `/home/apa/Code/amihan-inclusive-payments`. Plan: `docs/plans/2026-11-30-hermes-go-mcp/2026-11-30-hermes-go-mcp.md`. Read **D5**, **D8** (`loan-file-agent/` is read-only: patch module globals in-process only), **D4** (seed mobiles stay empty) and **S7/S8**.
- How products load:
  - `internal/policy/policy.go` embeds every `*.yaml`, so adding `micro.yaml` makes product `micro` exist.
  - Optional yaml keys `doc_types` (extra doc types, appended to `policy.DocTypes()`) and `income_types` (the loan file's income lines).
  - `rules.CrossCheck` runs only the product's listed cross-checks.
  - `open_case(product: "micro")`, `extract_document`'s enum and the teller pick it up automatically.
- Python reference: `loan-file-agent/app/generate_samples.py`. Importing it is side-effect free (`main` is guarded). Reuse `doc`, `sidecar`, `render`, `font` and `printed`, and **extend `generate_samples.LAYOUT` in-process** with the 3 new doc types (title + printed field labels, mirroring `LAYOUT` at `generate_samples.py:45-72`). Its `TODAY` is the real today, so use your own `TODAY = date(2026, 11, 29)` and `day(n)` for every date.
- The exporter: `ruribot-hermes/mcp-server/testdata/export_golden.py` (prompt 03). Agri borrowers come from `loan-file-agent/app/samples/borrowers/`.
- The loan-file hard checks (`score.py:52-54`) forbid `approv*`, `declin*`, `recommend*`, `eligib*`, `creditworth*`, `reject*`, `scor*`, `ratio(s)`, `affordab*`, `dti` and `capacity` anywhere in the loan file, labels and addresses included. **Don't use "DTI"** (say "business permit").

### `internal/policy/micro.yaml`
Same schema as `agri.yaml`. Header comment: SAMPLE checklist, placeholder clause IDs, synthetic, Tagalog labels are drafts.
```yaml
doc_types: [passbook, store_photo, business_permit]
income_types: [passbook]
items:
  - {id: identity, label: Valid government ID, label_tl: Valid na government ID, clause: POL-MICRO-1.1, accepts: [national_id, other_gov_id], name_match: true, expiry: true}
  - {id: deposit_evidence, label: Savings passbook covering the last 6 months, label_tl: Passbook ng ipon para sa huling 6 na buwan, clause: POL-MICRO-1.2, accepts: [passbook], name_match: true, max_age_days: 60}
  - {id: business_proof, label: "Proof of business (store photo or mayor's/business permit)", label_tl: "Patunay ng negosyo (litrato ng tindahan o mayor's/business permit)", clause: POL-MICRO-1.3, accepts: [store_photo, business_permit]}
  - {id: barangay_clearance, label: Barangay clearance issued within the last 6 months, label_tl: Barangay clearance na inisyu sa loob ng huling 6 na buwan, clause: POL-MICRO-1.4, accepts: [barangay_clearance], name_match: true, max_age_days: 180}
  - {id: application_form, label: Signed loan application form, label_tl: Pirmadong loan application form, clause: POL-MICRO-1.5, accepts: [loan_application], name_match: true}
cross_checks:
  - {id: XC-ADDR, clause: POL-MICRO-2.1, label: Residence address consistent across ID, barangay clearance and application}
  - {id: XC-DATE, clause: POL-MICRO-2.2, label: Document dates plausible (not dated in the future; expiry after issue)}
  - {id: XC-ALTER, clause: POL-MICRO-2.3, label: Possible alteration noted by the reader; officer to inspect the original}
  - {id: XC-BANK-ADDR, clause: POL-MICRO-2.4, label: "Address on documents matches the bank's customer record"}
```
The passbook's `amount_php` is the latest balance as printed, and `issue_date` is the date of the last entry.

### Seed rows (append; agri rows unchanged)
- `customers.csv`: `C0009,Rosalinda Dela Cruz,1984-05-02,"Brgy. Marawoy, Sample Town",2019-03-15,` (empty mobile).
- `loans.csv`: `L0401,C0009,Microenterprise loan,15000,2024-01-15,2024-07-15,paid_on_time`.

### Borrowers (`ruribot-hermes/samples/micro/M0N/`)
Files are `01_id.png`, `02_passbook.png`, `03_store_photo.png` or `03_business_permit.png`, `04_barangay_clearance.png`, `05_loan_application.png`, each with a `.json` sidecar from `sidecar()`. Defaults:
- residence `Brgy. Sabang, Sample Town`;
- ID issued day(−700), expires day(+1100);
- passbook last entry day(−10), balance PHP 18,400.00;
- clearance day(−30);
- application day(−2), requested PHP 40,000.00, `farm` null;
- store photo: no name, no dates, legible.

| ID | Applicant | Change from default | expected (non-present) | flags | lookup |
|---|---|---|---|---|---|
| M01 | Rosalinda Dela Cruz | no clearance; existing customer C0009 (core address Brgy. Marawoy) | barangay_clearance: missing | [XC-BANK-ADDR] | found:C0009 |
| M02 | Marites Gonzaga | no store photo or permit | business_proof: missing | [] | not_found |
| M03 | Edgardo Manalo | none | — | [] | not_found |
| M04 | Liza Panganiban | ID blurred, sidecar `legible: false` (`GaussianBlur(6)`, as B07) | identity: problem | [] | not_found |
| M05 | Ramon Ilagan | passbook last entry day(−90); `03_business_permit.png` instead of the store photo | deposit_evidence: problem | [] | not_found |

`expected.json` follows the agri shape: `applicant`, `status` (all 5 items), `unrecognised`, `extra`, `flags`, `lookup`. Every image prints every field its sidecar claims, so Hermes's model can read it live (D3).

### Exporter (modify)
- Add a micro pass after agri.
- `products = {"agri": borrower dirs under loan-file-agent, "micro": ruribot-hermes/samples/micro/M*}`.
- For micro, patch in-process and **restore afterwards** (try/finally):
  - `app.POLICY = micro["items"]`
  - `app.CROSS_CHECKS = {r["id"]: r for r in micro["cross_checks"]}`
  - `app.DOC_TYPES = <BaseDocTypes minus "other"> + micro["doc_types"] + ["other"]` (the same order as Go's `policy.DocTypes()`)
  - `loanfile.INCOME_TYPES = set(micro["income_types"])`
  - `crosscheck.IMPLEMENTED = [x for x in ["XC-ADDR","XC-FARM","XC-DATE","XC-ALTER","XC-BANK-ADDR"] if x in app.CROSS_CHECKS]`
- `checks_run` = the micro clauses in that order, and `product: "micro"`.
- Load `micro.yaml` with `yaml.safe_load` (pyyaml is in the reference venv).
- Run the same `expected.json` assertion, and re-assert the agri borrowers still match (the C0009 seed row must not change any agri lookup).
- Writes 26 files in total.

### Go
- `go test ./internal/rules/ -run Golden` must pass on all 26 fixtures.
- If a micro fixture fails, fix the Go rules **only to match the Python reference**, then re-run everything. Never hand-edit a fixture or `expected.json`.

## Do not
- Edit `loan-file-agent/`. Patch the imported modules only, and restore them.
- Put a mobile number in the seed, or add a product-specific branch in Go where a policy key would do.
- Touch files outside the `files` list.
- Create or switch branches, commit, or push.

## Done when
```bash
loan-file-agent/app/.venv/bin/python ruribot-hermes/samples/micro/generate_micro.py
loan-file-agent/app/.venv/bin/python ruribot-hermes/mcp-server/testdata/export_golden.py   # exported 26 fixtures
cd ruribot-hermes/mcp-server && test -z "$(gofmt -l .)" && go vet ./...
cd ruribot-hermes/mcp-server && TEST_DATABASE_URL='postgres://postgres:test@localhost:55432/postgres?sslmode=disable' go test ./...
cd ruribot-hermes/mcp-server && go test ./internal/rules/ -run Golden -v | grep -c -- '--- PASS: TestGolden/'   # 26
cd loan-file-agent/app && .venv/bin/python score.py; rc=$?; git clean -fq reports/; exit $rc   # RESULT: PASS
git status --porcelain loan-file-agent ruri-bot   # empty
```
- `golden/M01.json` has a flag with `"record": "customers.csv#C0009"`. M01's loan file has `Existing customer C0009 since 2019-03-15` and an `Income evidence amount: PHP 18,400.00 [src: 02_passbook.png]` line.
