# Intent 2 — Code plan (reverse engineering)

Stage 2 of 4 · 2026-11-29 Asia/Manila

## Current code (after Intent 1)

- `app.py`: `read_live` returns only the parsed dict (usage thrown away); `read_one` returns only the doc, untimed. `gap_text` (English) lives in `app.py`. `/check` returns items, flags, extra, unrecognised, documents and `text`; nothing is written to disk.
- `messages.py`: `render_reason(p, "en")` only.
- `policy.yaml`: items have no `label_tl`.
- `score.py`: compares status/unrecognised/extra/flags only.
- `index.html`: Checklist → Cross-check flags → Message (EN only) → Extraction table.

## Changes

| File | Change |
|---|---|
| `app/loanfile.py` (new) | `build_loan_file(...)` → sections 1–4 and 6 + footer (§4.6). Doc-derived text is flattened to one line (no newline injection into the markdown). `FOOTER` constant. |
| `app/messages.py` | `render_reason(p, "tl")`; `gap_text(applicant, items, unrecognised, lang)` (EN moved from `app.py`, TL templates from §4.7). |
| `app/caselog.py` (new) | `start(...)`, `event(step, **detail)`, `save(record)`, `load(case_id)`, `add_note(...)`; `CASE_ID_RE`; files in `runs/`. |
| `app/pricing.py` (new) | `PRICES`, `cost_usd(model, in, out)`. |
| `app/policy.yaml` | `label_tl` on all 6 items. |
| `app/app.py` | `read_live` → `(parsed, usage)`; `read_one` → `(doc, meta)` timed with `perf_counter`; item rows get `label_tl`; `/check` builds the timeline, loan file, both messages and the case file; `GET /cases/{case_id}`, `POST /cases/{case_id}/note`. |
| `app/static/index.html` | Loan file card (`<pre>` + Copy); EN / Tagalog toggle + draft note; Case record card (id, totals, timeline table, note form). |
| `app/score.py` | Per borrower: loan-file hard checks 1–3, case file + timeline order, TL message present. Once: note POST + bad ids. Totals line. |

## Found while reading (not in PLAN.md; not changed)

- `read_live` uses `max_tokens=500`. According to the `claude-api` skill, Haiku 5.5 runs adaptive thinking by default, and thinking tokens count against `max_tokens`. A live read could therefore be cut off before the JSON is complete, which would show up as "could not read file". This only affects live mode, which nobody has run yet. It's raised for Ian to decide on in Intent 3's optional live run, not fixed here.
