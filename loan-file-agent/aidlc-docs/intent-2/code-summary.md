# Intent 2 — Code summary

Stage 3 of 4 · 2026-11-29 Asia/Manila

| File | What changed | Why (req.) |
|---|---|---|
| `app/loanfile.py` (new) | `build_loan_file` → sections 1–4 and 6 plus the fixed footer (`FOOTER`). Every `- ` line carries `[src: …]` or `[rule: …]`; "None raised" / "Nothing open" lines cite the rules that ran. Doc-derived text is flattened to one line (`one_line`) so document text cannot add uncited lines. Amounts as read (`PHP 48,500.00`). | R1 |
| `app/messages.py` | `REASONS`/`TEXT` tables for `en` and `tl` (exact §4.7 drafts); `render_reason(p, lang)`; `gap_text(..., lang)` moved here from `app.py`. | R2 |
| `app/policy.yaml` | `label_tl` on all 6 items, marked as a draft. | R3 |
| `app/caselog.py` (new) | `start`, `event`, `save`, `load` (validates `^[0-9a-f]{32}$`, then matches the full id inside the file), `add_note`. Files in `runs/<YYYYmmdd-HHMMSS>-<id8>.json`, Manila time. | R4, R5 |
| `app/pricing.py` (new) | `PRICES = {"claude-haiku-5-5": (0.10, 0.50)}` (source: `claude-api` skill, cached 2026-11-03, read 2026-11-29); `cost_usd` → `None` for unknown models. | R6 |
| `app/crosscheck.py` | `IMPLEMENTED` list (so the case timeline and the loan file name the checks that ran). | R1, R4 |
| `app/app.py` | `read_live` → `(parsed, usage)`; `read_one` → `(doc, meta)` timed with `perf_counter`; rows carry `label_tl`; `/check` builds the timeline (`received`, `document_read` ×n, `checklist_evaluated`, `cross_checks`, `loan_file_built`), the loan file, EN + TL messages and the case file (with policy/prompt SHA-256 and totals); returns `loan_file`, `messages`, `case`. New `GET /cases/{case_id}` and `POST /cases/{case_id}/note` (path pattern → 422, unknown → 404, officer 1–60 / note 1–500 chars → else 400). No approve/decline endpoint. | R4, R5, R7, R8 |
| `app/static/index.html` | Loan file card (`<pre>` + Copy); English / Tagalog toggle with the draft note; Case record card (id, totals with "n/a" cost offline, timeline table, officer note form). `textContent` only. | R9 |
| `app/score.py` | Per borrower: hard checks 1–3, case file exists with steps in order and the same loan file, TL header present. Once: note POST + 8 bad-request checks. Totals line (ms, tokens, cost). | R10 |
