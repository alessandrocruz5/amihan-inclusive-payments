"""Export golden fixtures from the unchanged Python reference (loan-file-agent/app).

Run with the reference venv from the repo root:
    loan-file-agent/app/.venv/bin/python ruribot-hermes/mcp-server/testdata/export_golden.py

Writes testdata/golden/<ID>.json (plan S11), golden/prompt.txt, golden/sidecars.json and
testdata/samples/{B14,B14-R}/*.png. Reads loan-file-agent/ only; never writes there (D18).
Stdlib plus the reference modules only.
"""
import hashlib
import json
import os
import re
import shutil
import sys
from datetime import date
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[2]
APP = ROOT / "loan-file-agent" / "app"
SEED = HERE.parent / "internal" / "core" / "seed"
OUT = HERE / "golden"
SAMPLES_OUT = HERE / "samples"
BORROWERS = APP / "samples" / "borrowers"

TODAY = date(2026, 11, 29)
CASE_ID = "GOLDEN"
COPY_SAMPLES = ("B14", "B14-R")

sys.dont_write_bytecode = True
os.environ["DEMO_OFFLINE"] = "1"
os.environ.pop("ANTHROPIC_API_KEY", None)
sys.path.insert(0, str(APP))

import app  # noqa: E402
import caselog  # noqa: E402
import crosscheck  # noqa: E402
import loanfile  # noqa: E402
import lookup  # noqa: E402
import messages  # noqa: E402

lookup.BANK = SEED


def dump(obj, sort_keys=False) -> str:
    return json.dumps(obj, indent=2, ensure_ascii=False, sort_keys=sort_keys) + "\n"


def comparable(r: dict) -> dict:
    """Inline copy of score.py's comparable: the scored keys of a result or an expected.json."""
    if "items" in r:
        status = {i["id"]: i["status"] for i in r["items"]}
        flags = [f["id"] for f in r["flags"]]
        lk = r["lookup"]
        lk = f"found:{lk['customer_id']}" if lk["status"] == "found" else lk["status"]
    else:
        status, flags, lk = r["status"], r["flags"], r["lookup"]
    return {"status": status, "unrecognised": sorted(r["unrecognised"]), "extra": sorted(r["extra"]),
            "flags": sorted(f for f in flags if f in crosscheck.IMPLEMENTED), "lookup": lk}


def export_one(bid: str, d: Path) -> dict:
    exp = json.loads((d / "expected.json").read_text(encoding="utf-8"))
    applicant = exp["applicant"]
    pngs = sorted(d.glob("*.png"))
    raw = [(p.name, json.loads(p.with_suffix(".json").read_text(encoding="utf-8"))) for p in pngs]
    docs = {n: app.clean(r) for n, r in raw}
    items, unrec, extra = app.evaluate(applicant, docs, TODAY)
    lk = lookup.lookup(applicant)
    flags = crosscheck.run(docs, TODAY, app.CROSS_CHECKS, lk, None)
    checks_run = [app.CROSS_CHECKS[x]["clause"] for x in crosscheck.IMPLEMENTED]
    md = loanfile.build_loan_file(applicant, items, flags, docs, unrec, extra, lk,
                                  {"case_id": CASE_ID, "prepared": TODAY.isoformat(),
                                   "checks_run": checks_run})["markdown"]
    msgs = {lang: messages.gap_text(applicant, items, unrec, lang) for lang in ("en", "tl")}
    fx = {"id": bid, "product": "agri", "applicant": applicant, "today": TODAY.isoformat(), "case_id": CASE_ID,
          "raw": [[n, r] for n, r in raw], "docs": [[n, x] for n, x in docs.items()],
          "items": items, "unrecognised": unrec, "extra": extra, "lookup": lk, "flags": flags,
          "checks_run": checks_run, "loan_file_markdown": md, "messages": msgs, "recheck": None}
    want, got = comparable(exp), comparable(fx)
    if want != got:
        print(f"{bid}: golden result differs from expected.json", file=sys.stderr)
        for k in want:
            if want[k] != got[k]:
                print(f"  {k}: expected {want[k]!r}, got {got[k]!r}", file=sys.stderr)
        sys.exit(1)
    return fx


def main() -> int:
    ids = sorted(p.name for p in BORROWERS.iterdir() if p.is_dir() and re.fullmatch(r"B\d{2}(-R)?", p.name))
    fixtures = {bid: export_one(bid, BORROWERS / bid) for bid in ids}

    prev = fixtures["B14"]
    fixtures["B14-R"]["recheck"] = caselog.compare(
        {"case_id": "GOLDEN-B14", "created_at": None, "items": prev["items"], "flags": prev["flags"]},
        fixtures["B14-R"]["items"], fixtures["B14-R"]["flags"])

    sidecars = {}
    for bid in ids:
        for p in sorted((BORROWERS / bid).glob("*.png")):
            sha = hashlib.sha256(p.read_bytes()).hexdigest()
            sc = json.loads(p.with_suffix(".json").read_text(encoding="utf-8"))
            if sha in sidecars and sidecars[sha] != sc:
                print(f"{bid}/{p.name}: same image bytes as another sample, different sidecar", file=sys.stderr)
                return 1
            sidecars[sha] = sc

    OUT.mkdir(parents=True, exist_ok=True)
    for bid, fx in fixtures.items():
        (OUT / f"{bid}.json").write_text(dump(fx), encoding="utf-8")
    (OUT / "prompt.txt").write_text(app.PROMPT, encoding="utf-8")
    (OUT / "sidecars.json").write_text(dump(sidecars, sort_keys=True), encoding="utf-8")

    for bid in COPY_SAMPLES:
        dst = SAMPLES_OUT / bid
        dst.mkdir(parents=True, exist_ok=True)
        for p in sorted((BORROWERS / bid).glob("*.png")):
            shutil.copyfile(p, dst / p.name)

    print(f"exported {len(fixtures)} fixtures, {len(sidecars)} sidecars")
    return 0


if __name__ == "__main__":
    sys.exit(main())
