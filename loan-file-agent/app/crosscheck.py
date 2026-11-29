"""Cross-checks between documents (PLAN.md §4.5). Plain code, no model.

Flags are for the loan officer to look into. They never change a checklist status and
never block anything. Only legible documents are compared.
"""
from datetime import date

from names import barangay_key

RESIDENCE_TYPES = {"national_id", "other_gov_id", "barangay_clearance", "loan_application"}
FARM_TYPES = {"land_title", "tax_declaration", "lease_agreement", "barangay_farmer_cert",
              "rsbsa_certificate", "loan_application"}
FARM_TOLERANCE = 1.10
IMPLEMENTED = ["XC-ADDR", "XC-FARM", "XC-DATE", "XC-ALTER", "XC-BANK-ADDR"]


def parse_date(s):
    try:
        return date.fromisoformat(s) if s else None
    except (TypeError, ValueError):
        return None


def _flag(rules, xc_id, message, files):
    r = rules[xc_id]
    return {"id": xc_id, "clause": r["clause"], "label": r["label"], "message": message, "files": files}


def residence_keys(docs: dict):
    """{file: barangay key} for legible residence documents that show an address."""
    out = {}
    for n, d in docs.items():
        if d["legible"] and d["doc_type"] in RESIDENCE_TYPES:
            k = barangay_key(d.get("address"))
            if k:
                out[n] = k
    return out


def check_addr(docs, rules):
    keys = residence_keys(docs)
    if len(set(keys.values())) > 1:
        msg = "residence barangay differs between documents: " + "; ".join(f"{n}: {k}" for n, k in keys.items())
        return _flag(rules, "XC-ADDR", msg, list(keys))


FIELD_VISIT = "officer field visit"  # source name for the officer's own farm-size estimate


def check_farm(docs, rules, field_visit=None):
    sizes = {n: d["farm_size_ha"] for n, d in docs.items()
             if d["legible"] and d["doc_type"] in FARM_TYPES and d.get("farm_size_ha") and d["farm_size_ha"] > 0}
    if field_visit and field_visit.get("farm_size_ha"):
        sizes[FIELD_VISIT] = field_visit["farm_size_ha"]
    if len(sizes) >= 2 and max(sizes.values()) / min(sizes.values()) > FARM_TOLERANCE:
        msg = "farm size differs by more than 10%: " + "; ".join(f"{n}: {v:g} ha" for n, v in sizes.items())
        return _flag(rules, "XC-FARM", msg, list(sizes))


def check_dates(docs, rules, today):
    bad = {}
    for n, d in docs.items():
        if not d["legible"]:
            continue
        issued, expiry = parse_date(d.get("issue_date")), parse_date(d.get("expiry_date"))
        if issued and issued > today:
            bad[n] = f"issue date {issued.isoformat()} is in the future"
        elif issued and expiry and expiry < issued:
            bad[n] = f"expiry {expiry.isoformat()} is before issue {issued.isoformat()}"
    if bad:
        return _flag(rules, "XC-DATE", "; ".join(f"{n}: {m}" for n, m in bad.items()), list(bad))


def check_alter(docs, rules):
    """Visible signs of editing, as reported by the reader. A hint for the officer, not detection."""
    signs = {n: d["alteration_signs"] for n, d in docs.items() if d["legible"] and d.get("alteration_signs")}
    if signs:
        msg = "; ".join(f"{n}: possible alteration: {', '.join(s)} — inspect the original" for n, s in signs.items())
        return _flag(rules, "XC-ALTER", msg, list(signs))


def check_bank_addr(docs, rules, lookup):
    """The bank's customer record is in a different barangay from the residence documents."""
    if not lookup or lookup.get("status") != "found":
        return None
    keys = residence_keys(docs)
    bank_key = barangay_key(lookup.get("address"))
    if keys and bank_key and bank_key not in set(keys.values()):
        msg = (f"address differs from bank record {lookup['customer_id']} (barangay {bank_key}); documents: "
               + "; ".join(f"{n}: {k}" for n, k in keys.items()))
        flag = _flag(rules, "XC-BANK-ADDR", msg, list(keys))
        flag["record"] = f"customers.csv#{lookup['customer_id']}"
        return flag


def run(docs: dict, today: date, rules: dict, lookup=None, field_visit=None):
    """rules: {xc_id: {clause, label}} from policy.yaml cross_checks. Returns a list of flags."""
    flags = [check_addr(docs, rules), check_farm(docs, rules, field_visit), check_dates(docs, rules, today),
             check_alter(docs, rules), check_bank_addr(docs, rules, lookup)]
    return [f for f in flags if f]
