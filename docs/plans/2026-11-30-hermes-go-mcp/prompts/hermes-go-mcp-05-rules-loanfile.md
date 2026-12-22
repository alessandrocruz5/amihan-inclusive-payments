---
type: prompt
plan: "[[2026-11-30-hermes-go-mcp]]"
id: 05
unit:
status: todo
model: opus
effort: high
depends_on: [04]
parallel_group: D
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
# 05 · Rules port 2: cross-checks, lookup, loan file, re-check, assess

## Task
Finish the Go port of the Python rules: cross-checks, exact-name bank lookup, the cited loan file, the re-check comparison and an `Assess` aggregate. Extend the golden test so every fixture's flags, lookup, re-check and **loan-file markdown (byte for byte)** match, and every Go loan file passes the three compliance hard checks.

## Context
- Repo root `/home/apa/Code/amihan-inclusive-payments`. Module `ruribot` at `ruribot-hermes/mcp-server`. Prompt 04 created `internal/policy` and `internal/rules/{names,clean,evaluate,messages,golden_test}.go`. Use their types (`Doc`, `NamedDoc`, `Item`, `Problem`, `policy.Product`) unchanged.
- Plan: `docs/plans/2026-11-30-hermes-go-mcp/2026-11-30-hermes-go-mcp.md`. Read **S6** (match the signatures), **S7** and **S8** (all 14 traps; #4, #5, #6, #12, #13 and #14 matter most here), plus **D4** (mobile never leaves the server) and **D9** (no ratios or summaries).
- Python source to port, read in full:
  - `loan-file-agent/app/crosscheck.py`
  - `loan-file-agent/app/lookup.py`
  - `loan-file-agent/app/loanfile.py`
  - `loan-file-agent/app/caselog.py:70-80` (`compare`)
  - `loan-file-agent/app/score.py:52-71` (hard checks: `CITATION`, `DECISION_WORDS`, `SCORE_WORDS`, `loan_file_problems`)
- Fixtures `testdata/golden/*.json` (21; `lookup` came from `internal/core/seed/*.csv`, `checks_run` lists the product's cross-check clauses, `case_id` is `GOLDEN`).

### Files
- **`crosscheck.go`:**
  - `type Flag struct{ ID, Clause, Label, Message string; Files []string; Record string }`, JSON `id, clause, label, message, files`, plus `record` only when non-empty.
  - `func CrossCheck(p policy.Product, docs []NamedDoc, today time.Time, lk *Lookup) []Flag`: run, in Python order `XC-ADDR, XC-FARM, XC-DATE, XC-ALTER, XC-BANK-ADDR`, **only the checks present in `p.CrossChecks`**. Clause and label come from `p.Rule(id)`.
  - Messages are byte-identical to Python. The `{v:g}` formatting is S8 #4. The XC-ALTER separator is `" — "` (U+2014). XC-BANK-ADDR sets `Record = "customers.csv#<id>"`.
  - `residence_keys` keeps doc order.
  - Field visit isn't supported (non-goal): drop that parameter.
  - Never returns nil.
- **`lookup.go`:**
  - `type Customer struct{ CustomerID, FullName, BirthDate, Address, MemberSince, Mobile string }`.
  - `type Loan struct{ LoanID, CustomerID, Product, AmountPHP, Released, Due, Status string }`, JSON keys = the `loans.csv` header names (`loan_id, customer_id, product, amount_php, released, due, status`).
  - `type Lookup struct{ Status, CustomerID, MemberSince, Address string; Loans []Loan; Summary map[string]int; Candidates []string; mobile string /* unexported, never marshalled */ }`, with `MarshalJSON` emitting exactly the Python key sets:
    - `not_found` → `{status}`
    - `ambiguous` → `{status, candidates}`
    - `found` → `{status, customer_id, member_since, address, loans, summary}`, with `loans` always an array and summary keys `paid_on_time, paid_late, open, written_off`
  - `func (l Lookup) Mobile() string` returns the core mobile for prompt 08 (D4).
  - `func LookupCustomer(applicant string, cs []Customer, ls []Loan) Lookup` uses `NamesEqual` (exact match; never pick one of several).
  - `func ParseCustomersCSV(r io.Reader) ([]Customer, error)` and `func ParseLoansCSV(r io.Reader) ([]Loan, error)`: header-driven, `encoding/csv`. `mobile` is optional (empty when the column is absent).
- **`loanfile.go`:**
  - `const Footer = "RuriBot prepares this file. It makes no decision and no recommendation; the loan officer decides."`
  - `func OneLine(s string) string` (S8 #6), `func PHP(x float64) string` (S8 #5).
  - `func BuildLoanFile(p policy.Product, applicant string, items []Item, flags []Flag, docs []NamedDoc, unrec, extra []string, lk *Lookup, caseID, prepared string) string`. A line-by-line port of `build_loan_file`/`section_*`, producing exactly Python's `markdown` (S8 #13):
    - `checks_run` = the clauses of `p.CrossChecks` in file order.
    - `INCOME_TYPES` = `p.IncomeTypes`.
    - Section 5 is present iff `lk != nil`.
    - No field-visit line.
    - Section 5's past-loans line includes `, N written off` only when the count is non-zero.
- **`recheck.go`:** `type Recheck struct{ Resolved, StillOpen, NewGaps, FlagsCleared, FlagsNew []string }`, JSON `resolved, still_open, new_gaps, flags_cleared, flags_new`, never null. `func Compare(prevItems []Item, prevFlags []Flag, items []Item, flags []Flag) Recheck` ports `caselog.compare`: item order follows `items`, and the flag lists are sorted.
- **`assess.go`:**
  - `type Counts struct{ Present, Problem, Missing int }`, JSON lower-case.
  - `type Assessment struct{ Product string; Items []Item; Unrecognised, Extra []string; Flags []Flag; Counts Counts; Complete bool; GapText map[string]string }`, JSON `product, items, unrecognised, extra, flags, counts, complete, gap_text`.
  - `func Assess(p policy.Product, applicant string, docs []NamedDoc, lk Lookup, today time.Time) Assessment` = Evaluate → CrossCheck(&lk) → counts → `Complete = Problem == 0 && Missing == 0` → GapText en/tl.
- **`golden_test.go` (modify):** inside each `TestGolden/<id>` subtest, add:
  - (d) `LookupCustomer(applicant, seed…)`, with the seed parsed from `../core/seed/*.csv`, equals `lookup`.
  - (e) `CrossCheck` equals `flags`.
  - (f) `BuildLoanFile(…, "GOLDEN", fixture.today)` equals `loan_file_markdown` **byte for byte**. On failure, print the first differing line from each.
  - (g) The hard checks on the Go markdown, ported from `score.py:58-71`: every line starting with `"- "` contains `[src: `, `[rule: ` or `[record: `; the footer line is present; with the footer removed, no match for `(?i)\b(approv\w*|declin\w*|recommend\w*|eligib\w*|creditworth\w*|reject\w*)\b` or `(?i)\b(scor\w*|ratios?|affordab\w*|dti|capacity)\b`.
  - (h) When `recheck` isn't null, `Compare(B14 items/flags, these items/flags)` equals its five list fields. Load `B14.json` for the previous side.
  - (i) `Assess(...)` items/flags equal (b)/(e), and `Complete` matches the counts.
  - Also `TestLookupJSONHasNoMobile`: marshal a found lookup whose customer has a mobile, and assert the substring `mobile` is absent.

## Do not
- Touch files outside the `files` list. Never edit fixtures, the seed or `loan-file-agent/`.
- Add dependencies, or exported API beyond S6 and the types above.
- Add any ratio, score, summary or model-written text to the loan file (D9), or any approve/decline wording beyond the fixed footer.
- Create or switch branches, commit, or push.

## Done when
```bash
cd ruribot-hermes/mcp-server && test -z "$(gofmt -l .)"
cd ruribot-hermes/mcp-server && go vet ./...
cd ruribot-hermes/mcp-server && go test ./...
cd ruribot-hermes/mcp-server && go test ./internal/rules/ -run Golden -v | grep -c -- '--- PASS: TestGolden/'   # 21
```
- B18's Go loan file contains `[record: customers.csv#C0007]`, and B17's contains `Past loans: 3 (2 paid on time, 0 paid late, 1 open) [record: loans.csv#L0101,L0102,L0103]`.
