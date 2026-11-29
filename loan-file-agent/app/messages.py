"""Borrower message and reason text, from structured checklist problems. Plain code, no model.

Tagalog strings are DRAFTS (PLAN.md §4.7): a native speaker must check them before any
borrower sees them. The UI says so.
"""

REASONS = {
    "en": {
        "illegible": "illegible",
        "name_unreadable": "name not readable on document",
        "name_mismatch": "name on document ({name}) does not match applicant",
        "expired": "expired on {date}",
        "issue_unreadable": "issue date not readable",
        "too_old": "issued {date}, older than {days} days",
    },
    "tl": {
        "illegible": "hindi mabasa",
        "name_unreadable": "hindi mabasa ang pangalan",
        "name_mismatch": "hindi tugma ang pangalan sa dokumento ({name})",
        "expired": "nag-expire noong {date}",
        "issue_unreadable": "hindi mabasa ang petsa ng pag-isyu",
        "too_old": "inisyu noong {date}, lampas na sa {days} araw",
    },
}

TEXT = {
    "en": {
        "header": "Loan file for {name}: please provide the following in ONE visit:",
        "none": "Loan file for {name}: no gaps found against the checklist.",
        "missing": "Missing",
        "problem": "Needs replacing",
        "label": "label",
    },
    "tl": {
        "header": "Para sa loan ni {name}: pakidala po ang mga sumusunod sa ISANG pagbisita:",
        "none": "Kumpleto na po ang mga dokumento ni {name} ayon sa checklist.",
        "missing": "Kulang",
        "problem": "Kailangang palitan",
        "label": "label_tl",
    },
}


def render_reason(p: dict, lang: str = "en") -> str:
    text = REASONS[lang][p["code"]].format(**p)
    if lang == "en" and p["code"] == "illegible" and p.get("note"):
        text += f" ({p['note']})"  # English keeps the reader's note, as before
    return text


def gap_text(applicant: str, items, unrecognised, lang: str = "en") -> str:
    t = TEXT[lang]
    gaps = [i for i in items if i["status"] != "present"]
    if not gaps:
        return t["none"].format(name=applicant)
    lines = [t["header"].format(name=applicant)]
    for i in gaps:
        verb = t[i["status"]]
        label = i.get(t["label"]) or i["label"]
        if i["status"] == "missing":
            why = ""
        else:
            why = " - " + "; ".join(render_reason(p, lang) for p in i["problems"]) + f" ({i['file']})"
        lines.append(f"- {verb}: {label}{why} [{i['clause']}]")
    return "\n".join(lines)
