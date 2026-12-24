---
type: prompt
plan: "[[2026-12-22-ruri-telegram-agents]]"
id: "06"
unit:
status: done
model: opus
effort: high
depends_on: ["05"]
parallel_group: F
files:
  create:
    - ruribot-hermes/mcp-server/internal/rules/crosscheck.go
    - ruribot-hermes/mcp-server/internal/rules/lookup.go
    - ruribot-hermes/mcp-server/internal/rules/loanfile.go
    - ruribot-hermes/mcp-server/internal/rules/recheck.go
    - ruribot-hermes/mcp-server/internal/rules/assess.go
  modify:
    - ruribot-hermes/mcp-server/internal/rules/golden_test.go
  delete: []
---
# 06 · Rules port 2: cross-checks, lookup, loan file, re-check, assess

## Task
Finish the Go port of the Python rules: cross-checks, exact-name bank lookup, the cited loan file, the re-check comparison and an `Assess` aggregate. Extend the golden test so that, for every fixture, the flags, lookup, re-check and **loan-file markdown (byte for byte)** match. Every Go loan file must also pass the three compliance hard checks.

## Context
- Repo root: the output of `git rev-parse --show-toplevel`. Module `ruribot` at `ruribot-hermes/mcp-server`. Prompt 05 created `internal/policy` and `internal/rules/{names,clean,evaluate,messages,golden_test}.go`. Use their types (`Doc`, `NamedDoc`, `Item`, `Problem`, `policy.Product`) unchanged.
- Plan: `docs/plans/2026-12-22-ruri-telegram-agents/2026-12-22-ruri-telegram-agents.md`. Read **S10** (match the signatures), **S11** and **S12** (all 14 traps; #4, #5, #6, #12, #13 and #14 matter most here).
- Python source to port, read in full:
  - `loan-file-agent/app/crosscheck.py`
  - `loan-file-agent/app/lookup.py`
  - `loan-file-agent/app/loanfile.py`
  - `loan-file-agent/app/caselog.py:70-80` (`compare`)
  - `loan-file-agent/app/score.py:52-71` (hard checks: `CITATION`, `DECISION_WORDS`, `SCORE_WORDS`, `loan_file_problems`)
- Fixtures `testdata/golden/B*.json` (21). Their `lookup` came from `internal/core/seed/*.csv` (byte copies of the bank export), `checks_run` lists the product's cross-check clauses, and `case_id` is `GOLDEN`.

### Files
- **`crosscheck.go`:**
  - `type Flag struct{ ID, Clause, Label, Message string; Files []string; Record string }`. JSON keys `id, clause, label, message, files`, plus `record` only when non-empty.
  - `func CrossCheck(p policy.Product, docs []NamedDoc, today time.Time, lk *Lookup) []Flag`:
    - Run, in Python order `XC-ADDR, XC-FARM, XC-DATE, XC-ALTER, XC-BANK-ADDR`, **only the checks present in `p.CrossChecks`**. Clause and label come from `p.Rule(id)`.
    - Messages are byte-identical to Python. `{v:g}` formatting is S12 #4. The XC-ALTER separator is `" — "` (U+2014). XC-BANK-ADDR sets `Record = "customers.csv#<id>"`.
    - `residence_keys` keeps doc order.
    - Field visit isn't supported: drop that parameter.
    - Never returns nil.
- **`lookup.go`:**
  - `type Customer struct{ CustomerID, FullName, BirthDate, Address, MemberSince string }`.
  - `type Loan struct{ LoanID, CustomerID, Product, AmountPHP, Released, Due, Status string }`. JSON keys = the `loans.csv` header names (`loan_id, customer_id, product, amount_php, released, due, status`).
  - `type Lookup struct{ Status, CustomerID, MemberSince, Address string; Loans []Loan; Summary map[string]int; Candidates []string }`, with `MarshalJSON` emitting exactly the Python key sets:
    - `not_found` → `{status}`
    - `ambiguous` → `{status, candidates}`
    - `found` → `{status, customer_id, member_since, address, loans, summary}`, where `loans` is always an array and the summary keys are `paid_on_time, paid_late, open, written_off`
  - `func LookupCustomer(applicant string, cs []Customer, ls []Loan) Lookup` uses `NamesEqual` (exact match; never pick one of several).
  - `func ParseCustomersCSV(r io.Reader) ([]Customer, error)` and `func ParseLoansCSV(r io.Reader) ([]Loan, error)`: header-driven, `encoding/csv`.
- **`loanfile.go`:**
  - `const Footer = "RuriBot prepares this file. It makes no decision and no recommendation; the loan officer decides."`
  - `func OneLine(s string) string` (S12 #6) and `func PHP(x float64) string` (S12 #5).
  - `func BuildLoanFile(p policy.Product, applicant string, items []Item, flags []Flag, docs []NamedDoc, unrec, extra []string, lk *Lookup, caseID, prepared string) string`. A line-by-line port of `build_loan_file`/`section_*`, producing exactly Python's `markdown` (S12 #13):
    - `checks_run` = the clauses of `p.CrossChecks` in file order.
    - `INCOME_TYPES` = `p.IncomeTypes`.
    - Section 5 is present iff `lk != nil`.
    - No field-visit line.
    - Section 5's past-loans line includes `, N written off` only when that count is non-zero.
- **`recheck.go`:** `type Recheck struct{ Resolved, StillOpen, NewGaps, FlagsCleared, FlagsNew []string }`, JSON `resolved, still_open, new_gaps, flags_cleared, flags_new`, never null. `func Compare(prevItems []Item, prevFlags []Flag, items []Item, flags []Flag) Recheck` ports `caselog.compare`: item order follows `items`, and the flag lists are sorted.
- **`assess.go`:**
  - `type Counts struct{ Present, Problem, Missing int }`, JSON lower-case.
  - `type Assessment struct{ Product string; Items []Item; Unrecognised, Extra []string; Flags []Flag; Counts Counts; Complete bool; GapText map[string]string }`, JSON `product, items, unrecognised, extra, flags, counts, complete, gap_text`.
  - `func Assess(p policy.Product, applicant string, docs []NamedDoc, lk Lookup, today time.Time) Assessment` = Evaluate → CrossCheck(&lk) → counts → `Complete = Problem == 0 && Missing == 0` → GapText en/tl.
- **`golden_test.go` (modify):** inside each `TestGolden/<id>` subtest, add:
  - (d) `LookupCustomer(applicant, seed…)`, with the seed parsed from `../core/seed/*.csv`, equals `lookup`.
  - (e) `CrossCheck` equals `flags`.
  - (f) `BuildLoanFile(…, "GOLDEN", fixture.today)` equals `loan_file_markdown` **byte for byte**. On failure, print the first differing line from each.
  - (g) The hard checks on the Go markdown, ported from `score.py:58-71`:
    - every line starting with `"- "` contains `[src: `, `[rule: ` or `[record: `;
    - the footer line is present;
    - with the footer removed, there's no match for `(?i)\b(approv\w*|declin\w*|recommend\w*|eligib\w*|creditworth\w*|reject\w*)\b` or `(?i)\b(scor\w*|ratios?|affordab\w*|dti|capacity)\b`.
  - (h) When `recheck` isn't null, `Compare(B14 items/flags, these items/flags)` equals its five list fields. Load `B14.json` for the previous side.
  - (i) `Assess(...)` items/flags equal (b)/(e), and `Complete` matches the counts.

## Do not
- Touch files outside the `files` list. Never edit fixtures, the seed or `loan-file-agent/`.
- Add dependencies, or exported API beyond S10 and the types above.
- Add any ratio, score, summary or model-written text to the loan file, or any approve/decline wording beyond the fixed footer.
- Create or switch branches, commit, or push.

## Done when
```bash
(cd ruribot-hermes/mcp-server && test -z "$(gofmt -l .)")
(cd ruribot-hermes/mcp-server && go vet ./...)
(cd ruribot-hermes/mcp-server && go test ./...)
(cd ruribot-hermes/mcp-server && go test ./internal/rules/ -run Golden -v | grep -c -- '--- PASS: TestGolden/')   # 21
```
- B18's Go loan file contains `[record: customers.csv#C0007]`, and B17's contains `Past loans: 3 (2 paid on time, 0 paid late, 1 open) [record: loans.csv#L0101,L0102,L0103]`.
