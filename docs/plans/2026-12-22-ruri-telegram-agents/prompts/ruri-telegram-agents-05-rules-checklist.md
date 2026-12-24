---
type: prompt
plan: "[[2026-12-22-ruri-telegram-agents]]"
id: "05"
unit:
status: done
model: sonnet
effort: high
depends_on: ["04"]
parallel_group: E
files:
  create:
    - ruribot-hermes/mcp-server/internal/policy/policy.go
    - ruribot-hermes/mcp-server/internal/rules/names.go
    - ruribot-hermes/mcp-server/internal/rules/clean.go
    - ruribot-hermes/mcp-server/internal/rules/evaluate.go
    - ruribot-hermes/mcp-server/internal/rules/messages.go
    - ruribot-hermes/mcp-server/internal/rules/golden_test.go
  modify:
    - ruribot-hermes/mcp-server/go.mod
    - ruribot-hermes/mcp-server/go.sum
  delete: []
---
# 05 · Rules port 1: policy, names, clean, checklist, messages

## Task
Port the deterministic checklist rules from the Python reference to Go, and prove parity against the golden fixtures from prompt 04:
- names;
- `clean`;
- `problems_for`/`evaluate`;
- `render_reason`/`gap_text`;
- an embedded policy loader.

These are pure functions, with no I/O except the embedded policy files.

## Context
- Repo root: the output of `git rev-parse --show-toplevel`. Module `ruribot` at `ruribot-hermes/mcp-server`.
- Plan: `docs/plans/2026-12-22-ruri-telegram-agents/2026-12-22-ruri-telegram-agents.md`. Read **S10** (Rules API: match the signatures), **S11** (fixture format) and **S12** (parity traps 1–11; follow them exactly).
- The Python source to port, read in full:
  - `loan-file-agent/app/names.py`
  - `loan-file-agent/app/app.py:55-59` (DOC_TYPES, in order), `:160-189` (`to_number`, `clean`), `:215-261` (`problems_for`, `evaluate`)
  - `loan-file-agent/app/messages.py`
  - `loan-file-agent/app/crosscheck.py:17-21` (`parse_date`)
- Fixtures: `ruribot-hermes/mcp-server/testdata/golden/B*.json` (21 files, B01–B20 and B14-R), pinned `today` 2026-11-29. Policy: `internal/policy/agri.yaml`, a byte copy of `loan-file-agent/app/policy.yaml`, and the only product (D23). The loader must still support more `*.yaml` files later.
- New deps (D20): `gopkg.in/yaml.v3`, `golang.org/x/text` (NFKD). Nothing else.

### `internal/policy/policy.go`
- `//go:embed *.yaml` → load every file at package init. The product name is the file stem (`agri`). A YAML error panics at init (it's a build-time asset).
- `type Item struct{ ID, Label, LabelTL, Clause string; Accepts []string; NameMatch, Expiry bool; MaxAgeDays int }`, with yaml tags `id, label, label_tl, clause, accepts, name_match, expiry, max_age_days`.
- `type CrossCheck struct{ ID, Clause, Label string }`.
- `type Product struct{ Name string; Items []Item; CrossChecks []CrossCheck; DocTypes []string /* yaml doc_types, optional */; IncomeTypes []string /* yaml income_types; default ["gcash_statement","buyer_receipt"] */; SHA256 string /* hex of file bytes */ }`.
- `func Get(name string) (Product, bool)`, `func Names() []string` (sorted), `func (p Product) Rule(xcID string) (CrossCheck, bool)`, `func (p Product) Item(id string) (Item, bool)`.
- `var BaseDocTypes = []string{"national_id","other_gov_id","land_title","tax_declaration","lease_agreement","barangay_farmer_cert","rsbsa_certificate","barangay_clearance","gcash_statement","buyer_receipt","loan_application","other"}` (the Python order).
- `func DocTypes() []string` = BaseDocTypes without `other`, then each product's `DocTypes` (products in sorted name order, deduplicated), then `other`.

### `internal/rules`
- **`names.go`:** `NormTokens`, `NamesMatch(applicant, onDoc string) bool` (false when onDoc is empty), `NamesEqual`, `BarangayKey(addr string) (string, bool)`. Follow S12 traps 2–3.
- **`clean.go`:**
  - `type Doc` exactly as S10, with JSON tags `doc_type, legible, legibility_note, name_on_document, issue_date, expiry_date, address, farm_size_ha, amount_php, alteration_signs`. Pointers marshal as `null`. `AlterationSigns` always marshals as an array.
  - `func Clean(raw map[string]any) Doc`, the port of `app.clean`. Use `policy.DocTypes()` for membership.
    - `legible` is Python truthiness (nil/false/0/""/empty → false).
    - `name_on_document`, `issue_date`, `expiry_date`: keep non-empty strings as-is, otherwise nil.
    - `address`: trimmed with Python whitespace (S12 #6); empty → nil.
    - Signs: `str(a).strip()`, non-empty only, at most 5.
  - `func ToNumber(v any) *float64` (S12 #7).
  - `func ParseDate(s *string) (time.Time, bool)` (S12 #8).
  - `type NamedDoc struct{ Name string; Doc Doc }`.
- **`evaluate.go`:**
  - `type Item struct{ ID, Label string; LabelTL *string; Clause string; File *string; Reason string; Problems []Problem; Status string }`, with JSON keys `id, label, label_tl, clause, file, reason, problems, status`. `Problems` always marshals as an array.
  - `type Problem` marshals with **exactly** the Python keys per code: `{"code":"illegible","note":…}` (note always present), `{"code":"name_unreadable"}`, `{"code":"name_mismatch","name":…}`, `{"code":"expired","date":…}`, `{"code":"issue_unreadable"}`, `{"code":"too_old","date":…,"days":<int>}`. Implement `MarshalJSON`.
  - `func ProblemsFor(it policy.Item, d Doc, applicant string, today time.Time) []Problem` (S12 #9).
  - `func Evaluate(…)` (S12 #10). The missing reason is `"no matching document uploaded"`. A problem reason is each `RenderReason(p, "en")` joined by `"; "`. `unrecognised` and `extra` are never nil.
  - `func ManilaToday(now time.Time) time.Time` (civil date at 00:00 UTC, from `now.In(Asia/Manila)`).
- **`messages.go`:** `RenderReason(p Problem, lang string) string` and `GapText(applicant string, items []Item, unrecognised []string, lang string) string`. Copy the `REASONS` and `TEXT` strings **byte for byte** from `messages.py`, including the Tagalog drafts (S12 #11).
- **`golden_test.go`:**
  - `TestGolden` globs `../../testdata/golden/B*.json`. For each fixture, `t.Run(<id>)`:
    - (a) `Clean(raw[i])` equals `docs[i]`: marshal the Go value, decode both into `any`, then `reflect.DeepEqual`.
    - (b) `Evaluate` → `items`, `unrecognised`, `extra` equal the fixture.
    - (c) `GapText` en/tl equal `messages.en`/`messages.tl` byte for byte.
    - Look up the product with `policy.Get(fixture.product)` and use `today` from the fixture. Show a readable diff on failure.
  - `TestNames`: the 4 cases from `loan-file-agent/app/score.py:44-49`, plus `BarangayKey("Sitio Ilaya, Brgy. San Isidro, Sample Town") == "san isidro"`.
  - `TestAgriPolicyMatchesReference`: if `../../../../loan-file-agent/app/policy.yaml` exists, its sha256 equals `policy.Get("agri").SHA256`; otherwise skip.
  - Leave a `// prompt 06 adds: flags, lookup, loan file, recheck, assess` marker inside the subtest.

## Do not
- Touch files outside the `files` list (`go.mod`/`go.sum` only via `go get` / `go mod tidy`). Never edit fixtures, `agri.yaml` or `loan-file-agent/`.
- Add dependencies beyond yaml.v3 and x/text, or any exported API not in S10 or above.
- "Improve" Python behaviour: parity is the requirement. The only allowed divergences are S12 #7 and #8.
- Create or switch branches, commit, or push.

## Done when
```bash
(cd ruribot-hermes/mcp-server && test -z "$(gofmt -l .)")
(cd ruribot-hermes/mcp-server && go vet ./...)
(cd ruribot-hermes/mcp-server && go test ./...)
(cd ruribot-hermes/mcp-server && go test ./internal/rules/ -run Golden -v | grep -c -- '--- PASS: TestGolden/')   # 21
```
- `go test ./internal/rules/ -run 'TestNames|TestAgriPolicy' -v` passes (it doesn't skip).
