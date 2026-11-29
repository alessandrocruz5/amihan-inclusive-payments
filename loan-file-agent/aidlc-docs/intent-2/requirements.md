# Intent 2 — Requirements: loan file, borrower message, case record, cost

Stage 1 of 4 · Written 2026-11-29 11:30 Asia/Manila · Status: **approved by Ian 2026-11-29**

Source of truth: PLAN.md §0, §1, §4.6–§4.9, §4.11, §5.2. Nothing here adds scope beyond those sections.

## Intent (restated)

Turn each check into something an officer can file and audit: a loan file where every line cites a document, rule or record; the borrower's gap message in English plus a draft in Tagalog; a case record with a timeline in `runs/`, which the officer can add notes to; and the time, tokens and cost of each read. Plain code only: no model writes loan-file text, and nothing approves, declines or scores.

## Requirements

| # | Requirement | Source |
|---|---|---|
| R1 | New `app/loanfile.py`: `build_loan_file(applicant, items, flags, docs, unrecognised, extra, lookup, meta) -> {"sections", "markdown"}` using the §4.6 layout (sections 1–4 and 6; section 5 Bank records is **left out** until Intent 3). Ends with the exact footer line. Amounts are printed as read (`PHP 48,500.00`), with no ratios, scores or computed affordability. | §4.6 |
| R2 | `app/messages.py`: `gap_text(applicant, items, unrecognised, lang)` for `en` (today's wording, moved from `app.py`) and `tl` (exact Tagalog templates of §4.7); `render_reason(p, "tl")`. | §4.7 |
| R3 | `policy.yaml`: `label_tl` on all 6 items, exactly as in §4.7. | §4.7 |
| R4 | New `app/caselog.py`: each `/check` creates `case_id = uuid4().hex` and writes `runs/<YYYYmmdd-HHMMSS>-<case_id[:8]>.json` (Manila time) with every §4.8 field, including `policy_sha256`, `prompt_sha256` and `totals`. Timeline steps in order: `received`, `document_read` (one per file: file, ms, input_tokens, output_tokens, cost_usd, mode), `checklist_evaluated`, `cross_checks`, `loan_file_built`, then any `officer_note`s. | §4.8 |
| R5 | `GET /cases/{case_id}` returns the record. `POST /cases/{case_id}/note` (form `officer` ≤ 60 chars, `note` 1–500 chars) appends an `officer_note` event and rewrites the file. `case_id` must match `^[0-9a-f]{32}$`, otherwise the request is rejected; unknown ids → 404. **No approve/decline endpoint.** | §4.8 |
| R6 | New `app/pricing.py`: `PRICES = {model_id: (usd_per_mtok_in, usd_per_mtok_out)}` with the `claude-haiku-5-5` price taken from the `claude-api` skill (source and date in a comment). Unknown model → cost `None`. | §4.9 |
| R7 | `read_live` returns `(parsed, usage)`; `read_one` returns `(doc, meta)` with `meta = {ms, input_tokens, output_tokens}`, timed with `time.perf_counter()`. Offline: tokens 0, cost `None`. Case `totals` = `ms, input_tokens, output_tokens, cost_usd`. | §4.9 |
| R8 | `/check` response adds `loan_file` (`{sections, markdown}`), `messages` (`{"en","tl"}`) and `case` (`{case_id, file, totals, timeline}`). `text` stays the English message. | §4.4, §4.12 |
| R9 | UI cards, in order: Checklist → Cross-check flags → **Loan file** (`<pre>` + Copy) → **Message for the borrower** (EN / Tagalog toggle + "Draft Tagalog — have a native speaker check it before showing borrowers.") → **Case record** (case id; totals incl. tokens, ms, cost or "n/a"; timeline table; officer note form) → What the reader extracted. `textContent` only. | §4.11 |
| R10 | `score.py`, for every borrower: loan-file hard checks 1–3; a case file exists in `runs/` with the timeline steps in order; the TL message renders without error. Once per run: `POST /cases/<id>/note` appends an event, and bad ids (`../etc`-style, wrong length/characters) → 404/422. Prints total ms/tokens/cost. | §5.2 |

## Acceptance checks

1. Offline `score.py` → **20/20 PASS** plus all loan-file, case-file and message checks; output pasted in `build-and-test.md`.
2. The officer-note POST is tested once in `score.py`; bad case ids → 404/422.
3. The UI shows the new cards for any B01–B20 (checked in headless Chrome, as in Intent 1).

## Decisions where the plan is silent (tell me if any is wrong)

- **"None" lines need a citation too** (hard check 1). Section 3 with no flags: `- None raised [rule: POL-AGRI-2.1] [rule: POL-AGRI-2.2] [rule: POL-AGRI-2.3]` (the cross-checks that actually ran; §4.6 writes this as `POL-AGRI-2.x`). Section 6 with nothing open: `- Nothing open against the checklist [rule: POL-AGRI-1.1] … [rule: POL-AGRI-1.6]`.
- **Section 6 line format**: `- Missing: <label> [rule: <clause>]` and `- Needs replacing: <label> — <reason> (<file>) [rule: <clause>] [src: <file>]`.
- **Hard check 3** is automated as: no `score`, `ratio`, `affordab…`, `DTI` or `capacity` words in the loan file (a `%` check would trip over the existing "within 10%" label).
- **Officer note**: `officer` is required (1–60 chars) so every note has an author.
- Every `score.py` run writes 20 case files into `runs/` (git-ignored); I won't clean them up automatically.

No open questions: PLAN.md covers the rest.
