"""Loan file builder (PLAN.md §4.6). Plain code, no model.

Every line starting with "- " cites a document [src: …], a rule [rule: …] or a record
[record: …]. Amounts are shown as read: no ratios, no scores, no computed affordability.
The file makes no decision; the footer says the officer decides.
"""
import re

FOOTER = "RuriBot prepares this file. It makes no decision and no recommendation; the loan officer decides."
INCOME_TYPES = {"gcash_statement", "buyer_receipt"}


def one_line(s) -> str:
    """Document text is untrusted: flatten it so it cannot add lines to the file."""
    return re.sub(r"\s+", " ", str(s)).strip()


def php(x) -> str:
    return f"PHP {x:,.2f}"


def section_applicant(applicant, docs):
    lines = [f"- Name as entered by officer: {one_line(applicant)} [src: officer entry]"]
    lines += [f"- Name on {n}: {one_line(d['name_on_document'])} [src: {n}]"
              for n, d in docs.items() if d["name_on_document"]]
    return lines


def section_checklist(items):
    lines = []
    for i in items:
        rule = f"[rule: {i['clause']}]"
        if i["status"] == "present":
            lines.append(f"- {i['label']}: Present ({i['file']}) {rule} [src: {i['file']}]")
        elif i["status"] == "problem":
            lines.append(f"- {i['label']}: Problem — {one_line(i['reason'])} ({i['file']}) {rule} [src: {i['file']}]")
        else:
            lines.append(f"- {i['label']}: Missing {rule}")
    return lines


def section_flags(flags, checks_run):
    if not flags:
        return ["- None raised " + " ".join(f"[rule: {c}]" for c in checks_run)]
    return [f"- {f['label']}: {one_line(f['message'])} [rule: {f['clause']}] "
            + " ".join(f"[src: {n}]" for n in f["files"])
            + (f" [record: {f['record']}]" if f.get("record") else "") for f in flags]


def section_bank(lookup):
    """PLAN.md §4.10: facts from the bank export only. No score, no payer judgement."""
    if lookup["status"] == "not_found":
        return ["- No existing customer record found by exact name [record: customers.csv]"]
    if lookup["status"] == "ambiguous":
        ids = ",".join(lookup["candidates"])
        return [f"- More than one possible record ({', '.join(lookup['candidates'])}); officer to confirm "
                f"[record: customers.csv#{ids}]"]
    cid, sm, loans = lookup["customer_id"], lookup["summary"], lookup["loans"]
    lines = [f"- Existing customer {cid} since {lookup['member_since']} [record: customers.csv#{cid}]"]
    if not loans:
        lines.append("- Past loans: 0 [record: loans.csv]")
    else:
        counts = f"{sm['paid_on_time']} paid on time, {sm['paid_late']} paid late, {sm['open']} open"
        if sm.get("written_off"):
            counts += f", {sm['written_off']} written off"
        lines.append(f"- Past loans: {len(loans)} ({counts}) "
                     f"[record: loans.csv#{','.join(ln['loan_id'] for ln in loans)}]")
    return lines


def section_evidence(docs, field_farm_ha=None):
    farm, income, requested, addresses = [], [], [], []
    for n, d in docs.items():
        if not d["legible"]:
            continue
        if d.get("farm_size_ha") is not None:
            farm.append(f"- Farm size: {d['farm_size_ha']:g} ha [src: {n}]")
        if d.get("amount_php") is not None:
            if d["doc_type"] in INCOME_TYPES:
                income.append(f"- Income evidence amount: {php(d['amount_php'])} [src: {n}]")
            elif d["doc_type"] == "loan_application":
                requested.append(f"- Requested loan amount: {php(d['amount_php'])} [src: {n}]")
        if d.get("address"):
            addresses.append(f"- Address on {n}: {one_line(d['address'])} [src: {n}]")
    if field_farm_ha:
        farm.append(f"- Farm size (officer field visit): {field_farm_ha:g} ha [src: officer field visit]")
    lines = farm + income + requested + addresses
    return lines or ["- No farm size, amount or address could be read [src: reader output]"]


def section_open_items(items, unrecognised, extra):
    lines = []
    for i in items:
        rule = f"[rule: {i['clause']}]"
        if i["status"] == "missing":
            lines.append(f"- Missing: {i['label']} {rule}")
        elif i["status"] == "problem":
            lines.append(f"- Needs replacing: {i['label']} — {one_line(i['reason'])} ({i['file']}) {rule} [src: {i['file']}]")
    if unrecognised:
        lines.append(f"- Files not matched to any requirement: {', '.join(unrecognised)} "
                     + " ".join(f"[src: {n}]" for n in unrecognised))
    if extra:
        lines.append(f"- Extra copies not used: {', '.join(extra)} " + " ".join(f"[src: {n}]" for n in extra))
    if not lines:
        lines.append("- Nothing open against the checklist " + " ".join(f"[rule: {i['clause']}]" for i in items))
    return lines


def build_loan_file(applicant, items, flags, docs, unrecognised, extra, lookup, meta):
    """meta: {"case_id", "prepared" (YYYY-MM-DD, Asia/Manila), "checks_run": [clause, ...],
    "field_farm_size_ha" (optional officer estimate)}. The officer's free-text field note is never included.
    lookup: result of lookup.lookup() (section 5, Bank records), or None to leave section 5 out."""
    sections = [
        {"title": "1. Applicant", "lines": section_applicant(applicant, docs)},
        {"title": "2. Checklist", "lines": section_checklist(items)},
        {"title": "3. Cross-check flags", "lines": section_flags(flags, meta["checks_run"])},
        {"title": "4. Evidence read from documents", "lines": section_evidence(docs, meta.get("field_farm_size_ha"))},
        *([{"title": "5. Bank records", "lines": section_bank(lookup)}] if lookup else []),
        {"title": "6. Open items for the borrower (one visit)", "lines": section_open_items(items, unrecognised, extra)},
    ]
    out = [f"# Loan file: {one_line(applicant)} (prepared {meta['prepared']}, case {meta['case_id']})"]
    for s in sections:
        out += ["", f"## {s['title']}", *s["lines"]]
    out += ["", "---", FOOTER]
    return {"sections": sections, "markdown": "\n".join(out) + "\n"}
