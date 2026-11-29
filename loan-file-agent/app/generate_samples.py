"""Generate the SYNTHETIC sample set: 20 borrowers (PLAN.md §6.1) and a fake bank export (§6.2).

Everything here is invented: names, numbers, addresses and layouts. No real person or
document is represented. Dates are relative to today (Asia/Manila) so "expired" and
"recent" stay true; rerun this script if the committed samples go stale.

Writes:
  samples/borrowers/Bnn/NN_name.png   the document image (prints every field in its sidecar)
  samples/borrowers/Bnn/NN_name.json  sidecar: ground-truth extraction (offline demo mode only)
  samples/borrowers/Bnn/expected.json what the checker should report for this borrower
  data/bank_export/customers.csv, loans.csv
"""
import copy
import csv
import json
import shutil
from datetime import datetime, timedelta
from pathlib import Path
from zoneinfo import ZoneInfo

from PIL import Image, ImageDraw, ImageFilter, ImageFont

BASE = Path(__file__).parent
SAMPLES = BASE / "samples"
OUT = SAMPLES / "borrowers"
BANK = BASE / "data" / "bank_export"
TODAY = datetime.now(ZoneInfo("Asia/Manila")).date()
RESIDENCE = "Brgy. San Isidro, Sample Town"
PROPERTY = "Sitio Ilaya, Brgy. San Isidro, Sample Town"
ITEMS = ["identity", "farm_tenure", "farmer_registration", "barangay_clearance", "income_evidence",
         "application_form"]


def day(n):
    return (TODAY + timedelta(days=n)).isoformat()


def font(size):
    return ImageFont.load_default(size=size)


# ---------- documents ----------

# Per doc type: title and the printed label of each field, in print order.
LAYOUT = {
    "national_id": ("PHILIPPINE IDENTIFICATION CARD (SAMPLE)",
                    [("name", "Name"), ("address", "Address"), ("issue_date", "Date issued"),
                     ("expiry_date", "Valid until")]),
    "other_gov_id": ("POSTAL IDENTITY CARD (SAMPLE)",
                     [("name", "Name"), ("address", "Address"), ("issue_date", "Date issued"),
                      ("expiry_date", "Valid until")]),
    "tax_declaration": ("TAX DECLARATION OF REAL PROPERTY",
                        [("name", "Owner"), ("address", "Property location"), ("farm", "Area"),
                         ("issue_date", "Date issued")]),
    "lease_agreement": ("FARM LAND LEASE AGREEMENT",
                        [("name", "Lessee"), ("address", "Property location"), ("farm", "Area leased"),
                         ("issue_date", "Lease start"), ("expiry_date", "Lease ends")]),
    "rsbsa_certificate": ("RSBSA - REGISTRY SYSTEM FOR BASIC SECTORS IN AGRICULTURE",
                          [("name", "Farmer"), ("address", "Address"), ("farm", "Farm size"),
                           ("issue_date", "Date registered")]),
    "barangay_clearance": ("BARANGAY CLEARANCE",
                           [("name", "This certifies that"), ("address", "is a resident of"),
                            ("issue_date", "Date issued")]),
    "gcash_statement": ("E-WALLET STATEMENT (SAMPLE)",
                        [("name", "Account name"), ("amount", "Cash-in total"), ("issue_date", "Statement date")]),
    "buyer_receipt": ("OFFICIAL RECEIPT - PALAY BUYER (SAMPLE)",
                      [("name", "Sold by"), ("amount", "Total paid"), ("issue_date", "Date")]),
    "loan_application": ("AGRI LOAN APPLICATION FORM (SAMPLE)",
                         [("name", "Applicant"), ("address", "Residence address"), ("farm", "Farm size"),
                          ("amount", "Amount requested"), ("issue_date", "Date signed")]),
    "other": ("FAMILY OUTING", []),
}
EXTRA_LINES = {
    "loan_application": ["Signature: (signed)"],
    "gcash_statement": ["Transactions: 63"],
    "rsbsa_certificate": ["Main crop: Palay"],
    "tax_declaration": ["Kind: Agricultural land, palay"],
    "other": ["Photo caption: Fiesta 2025", "(not a loan document)"],
}


def doc(doc_type, name, issue=None, expiry=None, address=None, farm=None, amount=None):
    return {"doc_type": doc_type, "name": name, "issue_date": issue, "expiry_date": expiry,
            "address": address, "farm": farm, "amount": amount, "alteration_signs": [],
            "legible": True, "legibility_note": "", "blur": False, "patch": None}


def base_docs(name):
    return {
        "01_id": doc("national_id", name, day(-730), day(1095), address=RESIDENCE),
        "02_farm_tenure": doc("tax_declaration", name, day(-900), address=PROPERTY, farm=1.8),
        "03_rsbsa": doc("rsbsa_certificate", name, day(-700), address=RESIDENCE, farm=1.8),
        "04_barangay_clearance": doc("barangay_clearance", name, day(-45), address=RESIDENCE),
        "05_income": doc("gcash_statement", name, day(-30), amount=48500.0),
        "06_loan_application": doc("loan_application", name, day(-3), address=RESIDENCE, farm=1.8,
                                   amount=30000.0),
    }


def printed(field, value):
    if field == "farm":
        return f"{value:g} hectares"
    if field == "amount":
        return f"PHP {value:,.2f}"
    return str(value)


def sidecar(d):
    if not d["legible"]:  # the reader cannot see the fields
        return {"doc_type": d["doc_type"], "legible": False, "legibility_note": d["legibility_note"],
                "name_on_document": None, "issue_date": None, "expiry_date": None, "address": None,
                "farm_size_ha": None, "amount_php": None, "alteration_signs": []}
    return {"doc_type": d["doc_type"], "legible": True, "legibility_note": "",
            "name_on_document": d["name"], "issue_date": d["issue_date"], "expiry_date": d["expiry_date"],
            "address": d["address"], "farm_size_ha": d["farm"], "amount_php": d["amount"],
            "alteration_signs": d["alteration_signs"]}


def render(d, path):
    title, fields = LAYOUT[d["doc_type"]]
    img = Image.new("RGB", (900, 600), (248, 246, 238))
    g = ImageDraw.Draw(img)
    g.rectangle([12, 12, 887, 587], outline=(60, 60, 60), width=3)
    g.text((40, 36), "SYNTHETIC SAMPLE - NOT A REAL DOCUMENT", fill=(170, 40, 40), font=font(18))
    g.text((40, 76), title, fill=(20, 20, 20), font=font(30 if len(title) < 45 else 22))
    is_id = d["doc_type"] in ("national_id", "other_gov_id")
    if is_id:  # photo box
        g.rectangle([700, 150, 850, 330], fill=(200, 200, 200), outline=(90, 90, 90), width=2)
        g.text((735, 230), "PHOTO", fill=(90, 90, 90), font=font(22))
    y, line_y = 150, {}
    for field, label in fields:
        if d[field] is None:
            continue
        line_y[field] = y
        g.text((40, y), f"{label}: {printed(field, d[field])}", fill=(30, 30, 30), font=font(24))
        y += 44
    for line in EXTRA_LINES.get(d["doc_type"], []):
        g.text((40, y), line, fill=(30, 30, 30), font=font(24))
        y += 44
    if d["patch"] == "amount":  # white patch over the amount, re-typed in another size and colour
        py = line_y["amount"]
        label = dict(fields)["amount"]
        g.rectangle([30, py - 4, 520, py + 34], fill=(255, 255, 255))
        g.text((40, py), f"{label}: {printed('amount', d['amount'])}", fill=(20, 50, 150), font=font(28))
    if d["patch"] == "photo":  # pasted photo: white-edged patch over the photo box, name re-typed
        g.rectangle([690, 140, 862, 342], fill=(255, 255, 255))
        g.rectangle([706, 158, 846, 326], fill=(150, 170, 190), outline=(40, 40, 40), width=1)
        g.text((728, 230), "PHOTO", fill=(30, 30, 60), font=font(26))
        py = line_y["name"]
        g.rectangle([30, py - 4, 640, py + 34], fill=(255, 255, 255))
        g.text((40, py), f"Name: {d['name']}", fill=(20, 50, 150), font=font(28))
    if d["doc_type"] == "barangay_clearance":
        g.text((560, 500), "Brgy. Captain", fill=(40, 70, 160), font=font(26))
    if d["blur"]:
        img = img.filter(ImageFilter.GaussianBlur(6))
    img.save(path)


# ---------- borrowers (PLAN.md §6.1) ----------

def expired_id(docs):
    docs["01_id"].update(issue_date=day(-1825), expiry_date=day(-400))


def unrelated(docs):
    docs["07_unrelated_photo"] = doc("other", None)


def b07(docs):
    docs["01_id"].update(blur=True, legible=False, legibility_note="image too blurred to read")


def b13(docs):
    for d in docs.values():
        d["name"] = "Benjamin Cruz"


def b14(docs):
    expired_id(docs)
    del docs["03_rsbsa"]
    unrelated(docs)


def b15(docs):
    docs["05_income"].update(patch="amount", alteration_signs=["patch over cash-in amount", "mismatched font"])


def b16(docs):
    docs["01_id"].update(patch="photo", alteration_signs=["pasted photo"])


def b19(docs):
    n = docs["02_farm_tenure"]["name"]
    docs["02_farm_tenure"] = doc("lease_agreement", n, day(-400), day(700), address=PROPERTY, farm=1.8)
    docs["05_income"] = doc("buyer_receipt", n, day(-20), amount=12000.0)


def b20(docs):
    expired_id(docs)
    docs["08_second_id"] = doc("other_gov_id", docs["01_id"]["name"], day(-365), day(1460), address=RESIDENCE)


def none(docs):
    pass


# (id, applicant, change, non-present statuses, unrecognised, extra, flags, lookup)
BORROWERS = [
    ("B01", "Juan M. Dela Cruz", none, {}, [], [], [], "not_found"),
    ("B02", "Pedro Santos Reyes", expired_id, {"identity": "problem"}, [], [], [], "not_found"),
    ("B03", "Ana Bautista", lambda d: d["04_barangay_clearance"].update(name="Analyn Bautista"),
     {"barangay_clearance": "problem"}, [], [], [], "not_found"),
    ("B04", "Ramon Aquino", lambda d: d.pop("06_loan_application"),
     {"application_form": "missing"}, [], [], [], "not_found"),
    ("B05", "Liza Fernandez", unrelated, {}, ["07_unrelated_photo.png"], [], [], "not_found"),
    ("B06", "Carlo Mendoza", lambda d: d["04_barangay_clearance"].update(issue_date=day(-200)),
     {"barangay_clearance": "problem"}, [], [], [], "not_found"),
    ("B07", "Rosa Villanueva", b07, {"identity": "problem"}, [], [], [], "not_found"),
    ("B08", "Mario Garcia", lambda d: d["04_barangay_clearance"].update(address="Brgy. Malinis, Sample Town"),
     {}, [], [], ["XC-ADDR"], "not_found"),
    ("B09", "Elena Ramos", lambda d: d["03_rsbsa"].update(farm=3.5), {}, [], [], ["XC-FARM"], "not_found"),
    ("B10", "Jose Torres", lambda d: d["05_income"].update(issue_date=day(30)), {}, [], [], ["XC-DATE"],
     "not_found"),
    ("B11", "Nena Castillo", lambda d: d.pop("05_income"), {"income_evidence": "missing"}, [], [], [],
     "not_found"),
    ("B12", "Maria Teresa Santos",
     lambda d: [d[k].update(name="Ma. Teresa Santos") for k in ("01_id", "04_barangay_clearance")],
     {}, [], [], [], "not_found"),
    ("B13", "Benjamin Cruz Jr.", b13, {}, [], [], [], "not_found"),
    ("B14", "Teresa Lopez", b14, {"identity": "problem", "farmer_registration": "missing"},
     ["07_unrelated_photo.png"], [], [], "not_found"),
    ("B15", "Antonio Dizon", b15, {}, [], [], ["XC-ALTER"], "not_found"),
    ("B16", "Gloria Navarro", b16, {}, [], [], ["XC-ALTER"], "not_found"),
    ("B17", "Ricardo Pascual", none, {}, [], [], [], "found:C0003"),
    ("B18", "Imelda Ocampo", none, {}, [], [], ["XC-BANK-ADDR"], "found:C0007"),
    ("B19", "Fernando Aguilar", b19, {}, [], [], [], "not_found"),
    ("B20", "Carmela Reyes", b20, {}, [], ["01_id.png"], [], "not_found"),
]

# Return visits (PLAN.md §5.5): the same applicant comes back with the gaps fixed. Not part of the 20.
# (folder, applicant, change, return_of)
RETURNS = [
    ("B14-R", "Teresa Lopez", none, "B14"),  # valid ID, RSBSA brought, unrelated photo left at home
]

CUSTOMERS = [
    ("customer_id", "full_name", "birth_date", "address", "member_since"),
    ("C0001", "Juan Dela Paz", "1980-02-14", "Brgy. San Isidro, Sample Town", "2019-06-01"),
    ("C0003", "Ricardo Pascual", "1975-09-30", "Brgy. San Isidro, Sample Town", "2021-03-01"),
    ("C0005", "Ricardo Pascual Santos", "1990-01-05", "Brgy. Malinis, Sample Town", "2022-08-15"),
    ("C0007", "Imelda Ocampo", "1968-11-11", "Brgy. Bagong Silang, Sample Town", "2018-01-20"),
]
LOANS = [
    ("loan_id", "customer_id", "product", "amount_php", "released", "due", "status"),
    ("L0101", "C0003", "Agri production loan", "25000", "2023-05-01", "2023-11-01", "paid_on_time"),
    ("L0102", "C0003", "Agri production loan", "30000", "2024-05-01", "2024-11-01", "paid_on_time"),
    ("L0103", "C0003", "Agri production loan", "30000", "2026-06-01", "2026-12-01", "open"),
    ("L0201", "C0007", "Agri production loan", "20000", "2024-04-01", "2024-10-01", "paid_late"),
    ("L0301", "C0005", "Salary loan", "15000", "2025-02-01", "2025-08-01", "paid_on_time"),
]


def write_csv(path, rows):
    with path.open("w", newline="") as f:
        csv.writer(f).writerows(rows)


def main():
    # Remove the old flat sample set and any previous borrowers.
    for old in SAMPLES.glob("*"):
        if old.is_file():
            old.unlink()
    shutil.rmtree(OUT, ignore_errors=True)
    cases = [(b, a, c, st, u, e, f, lk, None) for b, a, c, st, u, e, f, lk in BORROWERS]
    cases += [(b, a, c, {}, [], [], [], "not_found", of) for b, a, c, of in RETURNS]
    for bid, applicant, change, statuses, unrec, extra, flags, lookup, return_of in cases:
        folder = OUT / bid
        folder.mkdir(parents=True)
        docs = copy.deepcopy(base_docs(applicant))
        change(docs)
        for stem, d in sorted(docs.items()):
            render(d, folder / f"{stem}.png")
            (folder / f"{stem}.json").write_text(json.dumps(sidecar(d), indent=2) + "\n")
        expected = {"applicant": applicant, "status": {i: statuses.get(i, "present") for i in ITEMS},
                    "unrecognised": unrec, "extra": extra, "flags": flags, "lookup": lookup}
        if return_of:
            expected["return_of"] = return_of
        (folder / "expected.json").write_text(json.dumps(expected, indent=2) + "\n")
    BANK.mkdir(parents=True, exist_ok=True)
    write_csv(BANK / "customers.csv", CUSTOMERS)
    write_csv(BANK / "loans.csv", LOANS)
    print(f"Wrote {len(BORROWERS)} borrowers + {len(RETURNS)} return visit(s) to {OUT.relative_to(BASE)} and bank export to "
          f"{BANK.relative_to(BASE)} (today = {TODAY.isoformat()} Asia/Manila)")


if __name__ == "__main__":
    main()
