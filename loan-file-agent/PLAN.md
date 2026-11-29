# PLAN: Loan file assembly prototype (idea A), built with AI-DLC

Status: ready to build · Created: 2026-11-29 · Owner: Ian Cardona
Source docs: `Amihan Cohort 1 Inclusive Payments Road Map Resources` (PDF, 27 Nov 2026), `ruri-bot/PROBLEM.md`.

This file is the single source of truth for the build. Every AI-DLC intent below points here.
Read §1 and §4 before writing any code.

---

## 0. Context and decisions (already made, do not reopen)

| # | Decision |
|---|---|
| D1 | Build **idea A (loan file assembly)** on top of a **copy** of RuriBot. `ruri-bot/` is never modified. |
| D2 | All work lives in `loan-file-agent/`. Code in `loan-file-agent/app/`. |
| D3 | **Prototype only.** No database, no auth, no deploy, no new infrastructure. Case records are JSON files in `app/runs/` (git-ignored). |
| D4 | **Fast cycle.** AI-DLC proof-of-concept path, 3 intents, 2 approval gates each (§3), recorded as markdown in `aidlc-docs/`; no `aidlc` CLI. Each intent ends with the offline scorer passing. |
| D5 | **Deterministic first.** The model only *reads* documents. Checklist, cross-checks, loan file, borrower message and bank lookup are plain code. No LLM writes loan-file text. This keeps "every statement cites a source" true by construction. |
| D6 | **No decision, no recommendation, no score.** The officer decides. No approve/decline buttons. Officer can only add a note to the case timeline. |
| D7 | Synthetic data only. Clause IDs stay placeholders (`POL-AGRI-x.y`) and the UI says so. |
| D8 | Not built (out of scope): cash-flow estimate, borrower chat/agent loop, SMS/Messenger sending, policy Q&A copilot, resumable uploads, voice, deploy (the `docs/plans/2026-11-26-mvp-hardening` plan stays untouched and separate). |

---

## 1. Ground rules for the developer (also in `CLAUDE.md`)

1. Never edit anything outside `loan-file-agent/`.
2. Python 3.12 venv at `loan-file-agent/app/.venv` (already created). Run everything from `loan-file-agent/app/`.
3. No new pip dependencies. Stdlib + what is in `requirements.txt` only (`fastapi`, `uvicorn`, `anthropic`, `pyyaml`, `python-multipart`, `pillow`; `httpx` comes with `anthropic` and powers `fastapi.testclient`).
4. All DOM writes in `static/index.html` use `textContent` (never `innerHTML`) — document text is untrusted.
5. Never put words like approve / decline / recommend / eligible / creditworthy in generated output (except the fixed footer, §4.6).
6. Done = `score.py` offline prints **20/20 PASS** and all loan-file checks pass. Don't claim done otherwise; paste the scorer output into the AI-DLC Build and Test stage.
7. Keep changes small and readable; this is a workshop prototype, not production.

---

## 2. Setup

### 2.1 Already done (2026-11-29)
- `ruri-bot/prototype/` copied to `loan-file-agent/app/` (no `__pycache__`, no README).
- `.venv` created with Python 3.12.13; `requirements.txt` installed.
- Baseline verified: offline `/check` on the old 6-document sample set reproduces `samples/expected.json` (PASS).
- Verified bug for Intent 1: `names_match("Maria Teresa Santos", "Ma. Teresa Santos")` → False; `names_match("Juan Dela Cruz Jr.", "Juan Dela Cruz")` → False.

### 2.2 AI-DLC without extra tools (decided 2026-11-29)

We follow the AI-DLC method (phases, approval gates, audit trail) but **do not install the `aidlc` CLI**. Reason: everything shared must live in this repository and work for any teammate with only Claude Code. The record is plain markdown in `loan-file-agent/aidlc-docs/` and is committed.

To start: open Claude Code **from `loan-file-agent/`** (so this folder's `CLAUDE.md` loads), switch to the cheaper model with `/model sonnet`, then paste the Intent 1 prompt from §3.

---

## 3. How to run the build with AI-DLC

Three intents, in order. Each runs the AI-DLC **proof-of-concept path** in four stages with **two approval gates** (the person approves; the model never skips a gate):

| Stage | What the model does | Writes (in `aidlc-docs/intent-N/`) | Gate |
|---|---|---|---|
| 1. Intent & requirements | Restates the intent, lists requirements and acceptance checks from PLAN.md §4–§6, asks only questions PLAN.md does not answer | `requirements.md` | **Stop. Person approves or requests changes.** |
| 2. Reverse engineering | Reads the current code it will touch; notes what changes where | `code-plan.md` | none |
| 3. Code generation | Implements the intent | `code-summary.md` (files changed, why) | none |
| 4. Build and test | Runs `score.py`; fixes until it passes; pastes the output | `build-and-test.md` | **Stop. Person approves; then commit.** |

Shared files in `aidlc-docs/`:
- `aidlc-state.md`: one line per intent with its current stage and status (`not started / in progress / awaiting approval / done`). Update it at every stage change.
- `audit.md`: append-only log. Each entry: date-time (Asia/Manila), intent, stage, what was asked or decided, and who approved. Record every approval, every change request and every question with its answer, word for word.

Prompts to paste in Claude Code (from `loan-file-agent/`):

| Intent | Prompt | Covers |
|---|---|---|
| 1 | `Run AI-DLC Intent 1 (dataset, scorer, cross-checks) as described in PLAN.md §3, building exactly what §4 and §5.1 specify. PLAN.md is the source of truth. Stop at each gate.` | 20 synthetic borrowers, extended extraction schema, name fixes, extra vs unrecognised, cross-checks XC-ADDR/XC-FARM/XC-DATE, Manila date, in-process scorer |
| 2 | `Run AI-DLC Intent 2 (loan file, borrower message, case record, cost) as described in PLAN.md §3, building exactly what §4 and §5.2 specify. PLAN.md is the source of truth. Stop at each gate.` | Cited loan file, EN + draft TL borrower message, case timeline JSON + officer note, tokens/time/cost per file |
| 3 | `Run AI-DLC Intent 3 (bank records lookup, alteration flag) as described in PLAN.md §3, building exactly what §4 and §5.3 specify. PLAN.md is the source of truth. Stop at each gate.` | Fake bank CSV lookup + XC-BANK-ADDR, possible-alteration flag XC-ALTER, optional live scoring run |
| 4 | `Run AI-DLC Intent 4 (case list, loan file download) as described in PLAN.md §3, building exactly what §4 and §5.4 specify. PLAN.md is the source of truth. Stop at each gate.` | Past cases list for the officer, open a past case, download the loan file as Markdown (added 2026-11-29) |
| 5 | `Run AI-DLC Intent 5 (re-check, field visit, cost summary, case filter, print) as described in PLAN.md §3, building exactly what §4 and §5.5 specify. PLAN.md is the source of truth. Stop at each gate.` | Re-check a returning borrower against a past case, officer field-visit farm size in XC-FARM, cost/time summary, Past cases filter, print view of the loan file (added 2026-11-29) |

Suggestions that conflict with §0 are declined with "decided in PLAN.md §0" and logged in `audit.md`.
Time box: Intent 1 ≈ half a day, Intent 2 ≈ half a day, Intent 3 ≈ a few hours.

---

## 4. Shared specification

### 4.1 Target layout (`loan-file-agent/`)

```
loan-file-agent/
  PLAN.md  CLAUDE.md  README.md  .gitignore
  aidlc-docs/                 # AI-DLC record (committed): aidlc-state.md, audit.md, intent-1..3/
  app/
    app.py                    # FastAPI app + reading + checklist evaluation (existing, extended)
    names.py                  # NEW (I1) name normalising + matching, barangay key
    crosscheck.py             # NEW (I1) XC-* rules
    loanfile.py               # NEW (I2) loan file builder
    messages.py               # NEW (I2) borrower message EN/TL + reason rendering
    caselog.py                # NEW (I2) case record + timeline JSON files
    pricing.py                # NEW (I2) per-model token prices
    lookup.py                 # NEW (I3) bank export lookup
    policy.yaml               # extended: label_tl, cross_checks
    generate_samples.py       # REWRITTEN (I1) 20 borrowers + bank CSVs (I3 rows written from I1)
    score.py                  # NEW (I1) replaces check_samples.py (delete it)
    static/index.html         # extended UI
    samples/borrowers/B01..B20/   # *.png + *.json sidecars + expected.json
    data/bank_export/customers.csv, loans.csv
    runs/                     # case records, git-ignored
    reports/                  # scorer reports (commit the final ones for the workshop)
```

New modules must not import `app` (avoid cycles). `app.py` imports them.

### 4.2 Extraction schema (reading by the model; sidecars use the same shape)

Extend `PROMPT` and `clean()` in `app.py` to exactly these keys:

| key | type | meaning |
|---|---|---|
| `doc_type` | one of `DOC_TYPES` | unchanged |
| `legible` | bool | unchanged |
| `legibility_note` | str | unchanged |
| `name_on_document` | str \| null | unchanged |
| `issue_date` | `YYYY-MM-DD` \| null | unchanged |
| `expiry_date` | `YYYY-MM-DD` \| null | unchanged |
| `address` | str \| null | residence or property address as printed |
| `farm_size_ha` | number \| null | farm area in hectares, if printed |
| `amount_php` | number \| null | the document's main peso amount: cash-in total (e-wallet statement), receipt total (buyer receipt), requested loan amount (loan application); else null |
| `alteration_signs` | list[str] | short visible signs of editing (e.g. "patch over amount", "mismatched font", "pasted photo"); `[]` if none. Prompt: "Report only what is visible. Do not judge authenticity." |

`clean()` coercion: `farm_size_ha`/`amount_php` → float or None (strip `PHP`, `₱`, commas, `ha`); `alteration_signs` → list of up to 5 non-empty strings, else `[]`; `address` → stripped str or None.

### 4.3 Names (`names.py`) — fixes false alarms

- `norm_tokens(s)`: as today (NFKD → ascii → lower → split on non-letters), then map aliases `{"ma": "maria", "sto": "santo", "sta": "santa"}`, then drop suffixes `{"jr", "sr", "ii", "iii", "iv"}`.
- `names_match(applicant, on_doc)`: as today (all applicant tokens with len > 1 present in doc tokens) using the new `norm_tokens`.
- `names_equal(a, b)`: `set` of len>1 tokens equal (used for bank lookup exact match).
- `barangay_key(address)`: lower/ascii; split on `,`; take the first part containing `brgy` or `barangay`, else the first part; remove the words `brgy`, `barangay`, dots and extra spaces; return e.g. `"san isidro"`; None if address is None/empty.

Required results: `names_match("Maria Teresa Santos","Ma. Teresa Santos")` True; `names_match("Juan Dela Cruz Jr.","Juan Dela Cruz")` True; `names_match("Juan M. Dela Cruz","DELA CRUZ, JUAN M.")` True; `names_match("Ana Bautista","Analyn Bautista")` False.

### 4.4 Checklist evaluation changes (`app.py`)

- `today` = `datetime.now(ZoneInfo("Asia/Manila")).date()` everywhere (app, generator, scorer).
- `problems_for` returns structured problems: list of dicts `{"code": ..., ...params}` with codes `illegible(note)`, `name_unreadable`, `name_mismatch(name)`, `expired(date)`, `issue_unreadable`, `too_old(date, days)`. Keep `row["reason"]` as the English string (`messages.render_reason(p, "en")` joined with `; `) and add `row["problems"]` (structured).
- `evaluate` returns `items, unrecognised, extra`:
  - `unrecognised` = docs whose `doc_type` is in no item's `accepts` (includes `other`).
  - `extra` = docs whose type is accepted by some item but were not the file chosen for any item (e.g. a second ID).
- `/check` response adds: `extra`, `flags` (cross-checks), and later `loan_file`, `messages`, `case`, `lookup`.

### 4.5 Cross-checks (`crosscheck.py`) and policy additions

Add to `policy.yaml` (top-level key `cross_checks`; load it alongside `items`):

| id | clause | label |
|---|---|---|
| XC-ADDR | POL-AGRI-2.1 | Residence address consistent across ID, barangay clearance and application |
| XC-FARM | POL-AGRI-2.2 | Farm size consistent across tenure document, RSBSA and application (within 10%) |
| XC-DATE | POL-AGRI-2.3 | Document dates plausible (not dated in the future; expiry after issue) |
| XC-ALTER | POL-AGRI-2.4 | Possible alteration noted by the reader; officer to inspect the original |
| XC-BANK-ADDR | POL-AGRI-2.5 | Address on documents matches the bank's customer record |

Rules (only legible docs; each flag = `{"id","clause","label","message","files":[...]}`; at most one flag per id per check, listing all files involved):
- **XC-ADDR**: `barangay_key` of docs with type in `{national_id, other_gov_id, barangay_clearance, loan_application}` and non-null address. More than one distinct key → flag; message lists `file: key` pairs. (Farm/property addresses are NOT compared: a farm can be in another barangay.)
- **XC-FARM**: `farm_size_ha` of docs with type in `{land_title, tax_declaration, lease_agreement, barangay_farmer_cert, rsbsa_certificate, loan_application}`. At least 2 values and `max/min > 1.10` → flag.
- **XC-DATE**: any doc with `issue_date > today`, or `expiry_date < issue_date` → flag.
- **XC-ALTER** (I3): any doc with non-empty `alteration_signs` → flag; message "possible alteration: <signs> — inspect the original". Never changes a checklist status.
- **XC-BANK-ADDR** (I3): bank record found and its `barangay_key` not among the XC-ADDR residence keys (and those keys are non-empty) → flag.

Flags never change checklist statuses and never block anything; they are for the officer.

### 4.6 Loan file (`loanfile.py`, Intent 2)

`build_loan_file(applicant, items, flags, docs, unrecognised, extra, lookup, meta) -> {"sections": [...], "markdown": str}`. Plain code, no model. Markdown layout:

```
# Loan file: <applicant>          (prepared <YYYY-MM-DD Asia/Manila>, case <case_id>)
## 1. Applicant
- Name as entered by officer: <applicant> [src: officer entry]
- Name on <file>: <name_on_document> [src: <file>]                (one line per doc with a name)
## 2. Checklist
- <label>: Present (<file>) [rule: <clause>] [src: <file>]
- <label>: Problem — <reason> (<file>) [rule: <clause>] [src: <file>]
- <label>: Missing [rule: <clause>]
## 3. Cross-check flags
- <label>: <message> [rule: <clause>] [src: <file>] ...           (or "- None raised [rule: POL-AGRI-2.x]")
## 4. Evidence read from documents
- Farm size: <x> ha [src: <file>]                                  (one line per doc with farm_size_ha)
- Income evidence amount: PHP <x,xxx.xx> [src: <file>]
- Requested loan amount: PHP <x,xxx.xx> [src: <file>]
- Address on <file>: <address> [src: <file>]
## 5. Bank records                                                 (added in Intent 3; omit this section entirely before then)
## 6. Open items for the borrower (one visit)
- Missing/Needs replacing ... [rule: <clause>]
- Files not matched to any requirement: <files> [src: <file>]
- Extra copies not used: <files> [src: <file>]
---
RuriBot prepares this file. It makes no decision and no recommendation; the loan officer decides.
```

Hard checks (enforced in `score.py` for every borrower):
1. Every line starting with `- ` contains at least one of `[src: `, `[rule: `, `[record: `.
2. After removing the exact footer line, the markdown matches none of `\b(approv\w*|declin\w*|recommend\w*|eligib\w*|creditworth\w*|reject\w*)\b` (case-insensitive).
3. No ratios, scores, or computed affordability. Amounts are shown as read.

### 4.7 Borrower message (`messages.py`, Intent 2)

- `gap_text(applicant, items, unrecognised, lang)` for `lang in ("en","tl")`. `en` keeps today's wording. `tl` uses the templates below and `label_tl` from `policy.yaml`. Reasons rendered from structured problems via `render_reason(p, lang)`.
- UI shows: "Draft Tagalog — have a native speaker check it before showing borrowers."
- Tagalog drafts (use exactly; a native speaker reviews later):
  - header: `Para sa loan ni {name}: pakidala po ang mga sumusunod sa ISANG pagbisita:`
  - none missing: `Kumpleto na po ang mga dokumento ni {name} ayon sa checklist.`
  - `Kulang` (missing) / `Kailangang palitan` (problem)
  - illegible: `hindi mabasa` · name_unreadable: `hindi mabasa ang pangalan` · name_mismatch: `hindi tugma ang pangalan sa dokumento ({name})` · expired: `nag-expire noong {date}` · issue_unreadable: `hindi mabasa ang petsa ng pag-isyu` · too_old: `inisyu noong {date}, lampas na sa {days} araw`
- `label_tl` values to add in `policy.yaml`:
  - identity: `Valid na government ID`
  - farm_tenure: `Patunay ng pagmamay-ari o paggamit ng sakahan (titulo, tax declaration, kontrata ng upa, o sertipikasyon ng barangay)`
  - farmer_registration: `RSBSA registration certificate`
  - barangay_clearance: `Barangay clearance na inisyu sa loob ng huling 6 na buwan`
  - income_evidence: `Patunay ng kita (GCash/e-wallet statement o resibo mula sa buyer)`
  - application_form: `Pirmadong loan application form`

### 4.8 Case record (`caselog.py`, Intent 2) — audit trail without a database

- Each `/check` creates `case_id = uuid4().hex` and writes `runs/<YYYYmmdd-HHMMSS>-<case_id[:8]>.json` (Asia/Manila time).
- Record: `case_id, created_at, applicant, mode, model, policy_sha256 (of policy.yaml bytes), prompt_sha256 (of PROMPT), documents (extractions), items, flags, extra, unrecognised, lookup, loan_file_markdown, totals, timeline`.
- `timeline` events `{"at": ISO time, "step": ..., "detail": {...}}` with steps in order: `received` (file names, count), `document_read` (one per file: file, ms, input_tokens, output_tokens, cost_usd, mode), `checklist_evaluated`, `cross_checks`, `bank_lookup` (I3), `loan_file_built`, then any `officer_note`.
- `GET /cases/{case_id}` returns the record; `POST /cases/{case_id}/note` (form: `officer` ≤ 60 chars, `note` 1–500 chars) appends an `officer_note` event and rewrites the file. Validate `case_id` with `^[0-9a-f]{32}$` (no path traversal); 404 if not found. **No approve/decline endpoint.**
- `runs/` is git-ignored.

### 4.9 Time and cost (`pricing.py`, Intent 2)

- `read_live` returns `(parsed, usage)`; capture `msg.usage.input_tokens` / `output_tokens`. Offline: tokens 0, cost `None`.
- `read_one` returns `(doc, meta)` with `meta = {"ms", "input_tokens", "output_tokens"}`; time each read with `time.perf_counter()`.
- `pricing.py`: `PRICES = {"<model id>": (usd_per_mtok_in, usd_per_mtok_out)}`. **Get the current price for `claude-haiku-5-5` by invoking the `claude-api` skill — do not guess — and write the source and date in a comment.** Unknown model → cost `None` (UI shows "n/a").
- Totals per case: `ms`, `input_tokens`, `output_tokens`, `cost_usd`.

### 4.10 Bank lookup (`lookup.py`, Intent 3)

- Reads `data/bank_export/customers.csv` (`customer_id,full_name,birth_date,address,member_since`) and `loans.csv` (`loan_id,customer_id,product,amount_php,released,due,status` with status in `paid_on_time|paid_late|open|written_off`).
- `lookup(applicant)`: records with `names_equal(applicant, full_name)`. 0 → `{"status":"not_found"}`; 1 → `{"status":"found","customer_id","member_since","address","loans":[...],"summary":{...counts by status}}`; >1 → `{"status":"ambiguous","candidates":[ids]}` (officer confirms; never guess).
- Loan file §5 lines: `- Existing customer <id> since <date> [record: customers.csv#<id>]`, `- Past loans: <n> (<k> paid on time, <m> paid late, <o> open) [record: loans.csv#<ids comma-separated>]`, or `- No existing customer record found by exact name [record: customers.csv]`, or `- More than one possible record (<ids>); officer to confirm [record: customers.csv#<ids>]`.
- No score, no "good/bad payer" wording.

### 4.11 UI (`static/index.html`)

- Replace "Use the synthetic sample set" with a `<select>` of sample borrowers (from `/status` → `borrowers: [{id, applicant}]`) + "Run sample borrower" button; it fills the name and posts `use_samples=<id>`.
- Cards in order: Checklist (existing) → Cross-check flags (I1) → Loan file (I2: `<pre>` + Copy) → Message for the borrower (I2: EN | Tagalog toggle + draft note) → Bank records (I3) → Case record (I2: case id, totals incl. tokens/ms/cost, timeline table, officer note form) → What the reader extracted (add address, farm size, amount, alteration signs columns).
- Keep the existing look, mobile layout and `textContent`-only rendering.

### 4.12 `/check` and `/status` changes

- `use_samples` must match `^B\d{2}$` and an existing `samples/borrowers/<id>/` dir, else 400. Old value `"1"` is no longer supported.
- Sample mode passes each file's sidecar path into `read_one` (`read_offline` uses the sidecar next to the source file; uploads in offline mode keep today's "no sidecar" behaviour).
- `/status` returns `{"mode","model","borrowers":[{"id","applicant"}]}` (applicant from each `expected.json`).

---

## 5. Intents

### 5.1 Intent 1 — dataset, scorer, cross-checks

Tasks:
1. `names.py` (§4.3); `app.py` uses it.
2. Extraction schema (§4.2): prompt + `clean()`.
3. Manila date, structured problems, `extra` vs `unrecognised` (§4.4). Create a minimal `messages.render_reason(p, "en")` now (TL comes in I2).
4. `crosscheck.py` with XC-ADDR, XC-FARM, XC-DATE (§4.5); `policy.yaml` `cross_checks` (all 5 rows now).
5. Rewrite `generate_samples.py` to produce the 20 borrowers in §6 (images + sidecars + `expected.json` each) and the bank CSVs in §6.2. Remove the old flat `samples/*.png|json`. Images print every field the sidecar claims (name, address, farm size, amounts, dates) so live mode can read them; `B07` ID is heavily blurred (`ImageFilter.GaussianBlur(6)`); altered docs (B15, B16) get a white patch with re-typed text in a different font size and colour.
6. `/check` + `/status` changes (§4.12); UI select + cross-check card (§4.11).
7. `score.py` (delete `check_samples.py`):
   - Default offline: sets `DEMO_OFFLINE=1`, removes `ANTHROPIC_API_KEY` from `os.environ` **before** importing `app`; calls the app in-process with `fastapi.testclient.TestClient` (no server).
   - `--live [--only B01,B15]`: uses the real key (costs money; prints a warning first).
   - Compares per borrower only the keys in `SCORED_KEYS` (I1: `status, unrecognised, extra, flags`), and flags filtered to `IMPLEMENTED_FLAGS` (I1: `XC-ADDR, XC-FARM, XC-DATE`). Flags compared as sorted list of ids.
   - Prints a per-borrower PASS/FAIL table with diffs, `N/20 correct`, avg ms; writes `reports/score-<mode>-<YYYYmmdd-HHMM>.md`. Exit 1 unless offline is 20/20.

Acceptance: `.venv/bin/python generate_samples.py && .venv/bin/python score.py` → **20/20 PASS**; the four name cases in §4.3 hold; UI runs B01–B20 locally (`DEMO_OFFLINE=1 .venv/bin/uvicorn app:app --port 8000`).

### 5.2 Intent 2 — loan file, borrower message, case record, cost

Tasks: `loanfile.py` (§4.6) · `messages.py` EN/TL (§4.7) + `label_tl` · `caselog.py` + endpoints (§4.8) · `pricing.py` + token/time capture (§4.9) · UI cards (§4.11) · `score.py`: add loan-file hard checks 1–3 for every borrower, check a case file exists in `runs/` with the timeline steps in order, add `messages` TL render without error for every borrower, show total ms/tokens/cost.

Acceptance: offline 20/20 PASS including loan-file checks; `POST /cases/<id>/note` appends an event (test it in `score.py` once); `GET /cases/../etc` style ids → 404/422.

### 5.3 Intent 3 — bank lookup, alteration flag

Tasks: `lookup.py` (§4.10), loan file §5 lines, XC-BANK-ADDR, `bank_lookup` timeline event, Bank records UI card · XC-ALTER rule (prompt field already exists from I1) · `SCORED_KEYS += lookup`, `IMPLEMENTED_FLAGS += XC-ALTER, XC-BANK-ADDR`.
Optional (needs `ANTHROPIC_API_KEY`, costs a little): `score.py --live` on all 20; commit the report. Report honestly: live misses on XC-ALTER or blurred B07 are findings, not things to hide or "fix" by editing expectations.

Acceptance: offline 20/20 PASS with all keys and flags.

### 5.4 Intent 4 — case list, loan file download (added 2026-11-29)

Why: the road map's Part 7 asks for an officer queue ("a simple screen to open each file … and keep a record of every step"); PROBLEM.md §3 says the committee and audit need every file to be examinable later. Both reuse the case records in `runs/` (D3: no database). Nothing here approves, declines or scores (D6).

Tasks:
1. `caselog.list_cases(limit=100)` → summaries, newest first: `case_id, created_at, applicant, mode, counts {present, problem, missing}, flags [ids], lookup_status, notes (count of officer_note events)`. Unreadable or malformed files in `runs/` are skipped, not fatal.
2. `GET /cases` → `{"cases": [...]}`.
3. Case records also store `messages` (`{"en","tl"}`) and `counts`. `GET /cases/{case_id}` fills both in for older records that lack them (rebuilt with `gap_text` from the stored items).
4. `GET /cases/{case_id}/loan-file.md` → the stored `loan_file_markdown` as `text/markdown; charset=utf-8` with `Content-Disposition: attachment; filename="loan-file-<case_id[:8]>.md"` (no applicant name in the file name). Same id validation as §4.8: bad id → 422, unknown → 404.
5. UI: a **Past cases** card under the intake card (refreshed after each check and each note): table of date, applicant, gaps, flags, bank lookup, notes, with an **Open** button per row. Opening a case renders it in the same result cards (checklist, flags, loan file, message, bank records, case record with notes) from the stored record, labelled "Opened from case record <created_at>". Loan file card gets a **Download .md** link to task 4. `textContent` only.
6. `score.py`: after the 20 borrowers, check `GET /cases` lists every case id from this run; `GET /cases/<id>/loan-file.md` returns the same markdown with the attachment header; `GET /cases/<bad>/loan-file.md` → 404/422.

Acceptance: offline 20/20 PASS plus the new endpoint checks; in the browser, a case opened from Past cases shows the same checklist, flags, loan file and timeline as when it was run, and an officer note can be added to it.

### 5.5 Intent 5 — re-check, field visit, cost summary, case filter, print (added 2026-11-29)

Why: PROBLEM.md §7 measures bounce-backs (re-check shows what a return visit resolved); PROBLEM.md §4 lists the officer's field-visit notes as an input; the road map's Part 7 has an optional cost-to-serve table; the committee reads files on paper. Nothing here approves, declines or scores (D6); no database (D3).

Tasks:
1. **Re-check.** `/check` takes optional `previous_case` (`^[0-9a-f]{32}$`; unknown → 404; bad → 400; applicant not `names_equal` to the previous case's applicant → 400). The response and case record get `recheck = {previous_case_id, previous_created_at, resolved: [item ids], still_open: [item ids], new_gaps: [item ids], flags_cleared: [ids], flags_new: [ids]}` (`resolved` = not present before, present now; `still_open` = not present before or now; `new_gaps` = present before, not now). Timeline step `recheck_compared` after `bank_lookup`, before `loan_file_built`. Not added to the loan file (its layout stays §4.6).
2. **Return-visit sample.** The generator also writes `samples/borrowers/B14-R/` (Teresa Lopez's second visit: valid ID, RSBSA brought, no unrelated photo; expected all present) with an `expected.json` that has `"return_of": "B14"`. `use_samples` accepts `^B\d{2}(-R)?$`. `/status` lists it under `returns: [{id, applicant, return_of}]`; `borrowers` and the 20/20 score are unchanged.
3. **Field visit.** `/check` takes optional `field_farm_size_ha` (number > 0, ≤ 1000) and `field_note` (≤ 1000 chars). Stored in the case record as `field_visit`; `received` timeline detail says whether it was given. XC-FARM includes the officer's farm size as source `officer field visit`. Loan file §4 adds `- Farm size (officer field visit): <x> ha [src: officer field visit]`. The free-text note is kept in the case record and shown in the UI, **not** in the loan file (officer free text could contain decision words).
4. **Cost and time summary.** `list_cases` rows add `totals` (`ms, input_tokens, output_tokens, cost_usd`). The Past cases card shows one line over the listed cases: count, average reading ms per case, total tokens, total cost (or "n/a" when no case has a cost).
5. **Past cases filter.** Client-side: text filter on applicant, checkboxes "has gaps" and "has flags".
6. **Print view.** Loan file card gets **Print**; `@media print` shows only the loan file text (no buttons, no other cards).
7. `score.py`: B14 then B14-R with `previous_case` → `resolved = [identity, farmer_registration]`, `still_open = []`, timeline has `recheck_compared`; re-check with another applicant's case → 400; unknown case → 404. B01 with `field_farm_size_ha=3.0` → XC-FARM raised citing `officer field visit`; with `1.9` → not raised. `/cases` rows carry `totals`.

Acceptance: offline 20/20 PASS plus the new checks; browser: re-check B14 → B14-R shows 2 resolved; field farm size 3.0 on B01 raises XC-FARM; filter narrows the list; print preview shows only the loan file.

---

## 6. Synthetic dataset (Intent 1 generates all of it)

### 6.1 Borrowers

Default "clean" file (same name on all docs, residence `Brgy. San Isidro, Sample Town`, farm 1.8 ha):
`01_id.png` national_id (issued today−2y, expires today+3y) · `02_farm_tenure.png` tax_declaration (issued today−900d, 1.8 ha, property address `Sitio Ilaya, Brgy. San Isidro, Sample Town`) · `03_rsbsa.png` rsbsa_certificate (today−700d, 1.8 ha) · `04_barangay_clearance.png` (today−45d) · `05_income.png` gcash_statement (issue today−30d, cash-in PHP 48,500.00) · `06_loan_application.png` loan_application (today−3d, requested PHP 30,000.00, 1.8 ha, residence address).
Extra files when needed: `07_unrelated_photo.png` (doc_type other) · `08_second_id.png`.

| ID | Applicant | Change from clean | expected status (non-present only) | unrecognised | extra | flags | lookup |
|---|---|---|---|---|---|---|---|
| B01 | Juan M. Dela Cruz | none | — | [] | [] | [] | not_found |
| B02 | Pedro Santos Reyes | ID expired today−400d (issued today−5y) | identity: problem | [] | [] | [] | not_found |
| B03 | Ana Bautista | clearance name `Analyn Bautista` | barangay_clearance: problem | [] | [] | [] | not_found |
| B04 | Ramon Aquino | no `06_loan_application.png` | application_form: missing | [] | [] | [] | not_found |
| B05 | Liza Fernandez | + `07_unrelated_photo.png` | — | [07_unrelated_photo.png] | [] | [] | not_found |
| B06 | Carlo Mendoza | clearance issued today−200d | barangay_clearance: problem | [] | [] | [] | not_found |
| B07 | Rosa Villanueva | ID blurred, sidecar `legible:false` | identity: problem | [] | [] | [] | not_found |
| B08 | Mario Garcia | clearance address `Brgy. Malinis, Sample Town` | — | [] | [] | [XC-ADDR] | not_found |
| B09 | Elena Ramos | RSBSA farm 3.5 ha | — | [] | [] | [XC-FARM] | not_found |
| B10 | Jose Torres | e-wallet statement issue date today+30d | — | [] | [] | [XC-DATE] | not_found |
| B11 | Nena Castillo | no `05_income.png` | income_evidence: missing | [] | [] | [] | not_found |
| B12 | Maria Teresa Santos | ID and clearance print `Ma. Teresa Santos` | — | [] | [] | [] | not_found |
| B13 | Benjamin Cruz Jr. | all docs print `Benjamin Cruz` | — | [] | [] | [] | not_found |
| B14 | Teresa Lopez | ID expired + no `03_rsbsa.png` + `07_unrelated_photo.png` | identity: problem; farmer_registration: missing | [07_unrelated_photo.png] | [] | [] | not_found |
| B15 | Antonio Dizon | e-wallet amount patched (`alteration_signs: ["patch over cash-in amount","mismatched font"]`) | — | [] | [] | [XC-ALTER] | not_found |
| B16 | Gloria Navarro | ID photo pasted (`alteration_signs: ["pasted photo"]`) | — | [] | [] | [XC-ALTER] | not_found |
| B17 | Ricardo Pascual | none (existing customer) | — | [] | [] | [] | found:C0003 |
| B18 | Imelda Ocampo | none on docs; bank record address differs | — | [] | [] | [XC-BANK-ADDR] | found:C0007 |
| B19 | Fernando Aguilar | tenure = lease_agreement (issued today−400d, expires today+700d); income = buyer_receipt (today−20d, PHP 12,000.00) | — | [] | [] | [] | not_found |
| B20 | Carmela Reyes | `01_id.png` national_id expired + `08_second_id.png` other_gov_id valid | — | [] | [01_id.png] | [] | not_found |

`expected.json` per borrower: `{"applicant", "status": {all 6 items}, "unrecognised", "extra", "flags": [ids], "lookup": "not_found" | "found:<id>" | "ambiguous"}`.

### 6.2 Bank export (`data/bank_export/`)

customers.csv:
| customer_id | full_name | birth_date | address | member_since |
|---|---|---|---|---|
| C0001 | Juan Dela Paz | 1980-02-14 | Brgy. San Isidro, Sample Town | 2019-06-01 |
| C0003 | Ricardo Pascual | 1975-09-30 | Brgy. San Isidro, Sample Town | 2021-03-01 |
| C0005 | Ricardo Pascual Santos | 1990-01-05 | Brgy. Malinis, Sample Town | 2022-08-15 |
| C0007 | Imelda Ocampo | 1968-11-11 | Brgy. Bagong Silang, Sample Town | 2018-01-20 |

loans.csv:
| loan_id | customer_id | product | amount_php | released | due | status |
|---|---|---|---|---|---|---|
| L0101 | C0003 | Agri production loan | 25000 | 2023-05-01 | 2023-11-01 | paid_on_time |
| L0102 | C0003 | Agri production loan | 30000 | 2024-05-01 | 2024-11-01 | paid_on_time |
| L0103 | C0003 | Agri production loan | 30000 | 2026-06-01 | 2026-12-01 | open |
| L0201 | C0007 | Agri production loan | 20000 | 2024-04-01 | 2024-10-01 | paid_late |
| L0301 | C0005 | Salary loan | 15000 | 2025-02-01 | 2025-08-01 | paid_on_time |

C0001 and C0005 are decoys: exact matching must not return them for B01 or B17.

---

## 7. Workshop demo (10 minutes)

1. The problem in one line (PDF "Start here", Option 1).
2. Run B14 live or offline: one gap list, cited, in English and Tagalog.
3. B08 / B09: cross-checks a checklist can't do.
4. B18: bank record lookup + address flag, still no score.
5. Open the loan file: every line has a source; footer says the officer decides.
6. Case record: timeline, time and cost per file; add an officer note.
7. Scorer report: 20/20 offline (rules), live result (reading) as measured.
8. Honest limits: synthetic data, placeholder clauses, alteration flag is a hint not detection, savings unmeasured (no baseline), Tagalog is a draft, Higala overlap to confirm.

## 8. Known risks

- Live reading accuracy on blurred/altered images is unknown until `score.py --live` runs; report it as measured.
- Tagalog wording must be checked by a native speaker before any borrower sees it.
