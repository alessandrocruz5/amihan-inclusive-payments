"""Bank records lookup against the fake bank export (PLAN.md §4.10). Plain code, no model.

Exact name matching only (names.names_equal): never fuzzy-match a customer. More than one
match is reported as ambiguous for the officer to confirm; the code never picks one.
No score and no "good/bad payer" wording: only counts of loans by status, as recorded.
"""
import csv
from pathlib import Path

from names import names_equal

BANK = Path(__file__).parent / "data" / "bank_export"
STATUSES = ["paid_on_time", "paid_late", "open", "written_off"]


def _rows(name):
    with (BANK / name).open(newline="") as f:
        return list(csv.DictReader(f))


def lookup(applicant: str) -> dict:
    matches = [c for c in _rows("customers.csv") if names_equal(applicant, c["full_name"])]
    if not matches:
        return {"status": "not_found"}
    if len(matches) > 1:
        return {"status": "ambiguous", "candidates": [c["customer_id"] for c in matches]}
    c = matches[0]
    loans = [ln for ln in _rows("loans.csv") if ln["customer_id"] == c["customer_id"]]
    return {"status": "found", "customer_id": c["customer_id"], "member_since": c["member_since"],
            "address": c["address"], "loans": loans,
            "summary": {s: sum(1 for ln in loans if ln["status"] == s) for s in STATUSES}}
