"""Score the 20 synthetic borrowers against their expected.json, in-process (no server).

Usage (from loan-file-agent/app/):
  .venv/bin/python score.py                       offline: sidecars, no model, no cost
  .venv/bin/python score.py --live [--only B01,B15]   live: real Claude API reads (costs money)

Per borrower it also checks the loan file (every "- " line cites a source; no decision words;
no ratios or scores), the case file in runs/ (timeline steps in order) and the Tagalog message.
Offline must print 20/20 PASS; exit code 1 otherwise. Live results are findings, reported as measured.
"""
import argparse
import json
import os
import re
import sys
import time
from datetime import datetime
from pathlib import Path
from zoneinfo import ZoneInfo

ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
ap.add_argument("--live", action="store_true", help="read documents with the real model (costs money)")
ap.add_argument("--only", default="", help="comma-separated borrower ids, e.g. B01,B15")
args = ap.parse_args()

# Mode must be fixed BEFORE importing app.
if args.live:
    if not os.environ.get("ANTHROPIC_API_KEY"):
        sys.exit("--live needs ANTHROPIC_API_KEY in the environment.")
    print("WARNING: live mode sends the synthetic documents to the Claude API and costs money.\n")
else:
    os.environ["DEMO_OFFLINE"] = "1"
    os.environ.pop("ANTHROPIC_API_KEY", None)

from fastapi.testclient import TestClient  # noqa: E402

import app as appmod  # noqa: E402
import caselog  # noqa: E402
from loanfile import FOOTER  # noqa: E402
from names import names_match  # noqa: E402

SCORED_KEYS = ["status", "unrecognised", "extra", "flags", "lookup"]
IMPLEMENTED_FLAGS = {"XC-ADDR", "XC-FARM", "XC-DATE", "XC-ALTER", "XC-BANK-ADDR"}
NAME_CASES = [  # PLAN.md §4.3
    ("Maria Teresa Santos", "Ma. Teresa Santos", True),
    ("Juan Dela Cruz Jr.", "Juan Dela Cruz", True),
    ("Juan M. Dela Cruz", "DELA CRUZ, JUAN M.", True),
    ("Ana Bautista", "Analyn Bautista", False),
]
BASE = Path(__file__).parent
MANILA = ZoneInfo("Asia/Manila")
CITATION = ("[src: ", "[rule: ", "[record: ")
DECISION_WORDS = re.compile(r"\b(approv\w*|declin\w*|recommend\w*|eligib\w*|creditworth\w*|reject\w*)\b", re.I)
SCORE_WORDS = re.compile(r"\b(scor\w*|ratios?|affordab\w*|dti|capacity)\b", re.I)  # hard check 3
TL_STARTS = ("Para sa loan ni ", "Kumpleto na po ang mga dokumento ni ")


def loan_file_problems(md: str):
    """PLAN.md §4.6 hard checks 1-3."""
    out = []
    uncited = [ln for ln in md.splitlines() if ln.startswith("- ") and not any(c in ln for c in CITATION)]
    if uncited:
        out.append(f"loan file: {len(uncited)} line(s) without a citation, e.g. {uncited[0][:60]!r}")
    if FOOTER not in md.splitlines():
        out.append("loan file: footer missing")
    body = "\n".join(ln for ln in md.splitlines() if ln != FOOTER)
    if m := DECISION_WORDS.search(body):
        out.append(f"loan file: decision word {m.group(0)!r}")
    if m := SCORE_WORDS.search(body):
        out.append(f"loan file: score/ratio word {m.group(0)!r}")
    return out


def case_problems(j: dict):
    out = []
    path = caselog.RUNS / j["case"]["file"]
    if not path.is_file():
        return [f"case file missing: runs/{j['case']['file']}"]
    rec = json.loads(path.read_text())
    steps = [e["step"] for e in rec["timeline"]]
    want = (["received"] + ["document_read"] * len(j["documents"]) + ["checklist_evaluated", "cross_checks", "bank_lookup"]
            + (["recheck_compared"] if j.get("recheck") else []) + ["loan_file_built"])
    if steps != want:
        out.append(f"case timeline: expected {want}, got {steps}")
    if rec.get("loan_file_markdown") != j["loan_file"]["markdown"]:
        out.append("case file: loan file differs from the response")
    if not j["messages"].get("tl", "").startswith(TL_STARTS):
        out.append("tagalog message missing or wrong header")
    return out


def intent5_checks(client):
    """PLAN.md §5.5: re-check, field visit, case totals."""
    out = []
    a = client.post("/check", data={"applicant": "Teresa Lopez", "use_samples": "B14"}).json()
    r = client.post("/check", data={"applicant": "Teresa Lopez", "use_samples": "B14-R",
                                    "previous_case": a["case"]["case_id"]})
    b = r.json() if r.status_code == 200 else {}
    rc = b.get("recheck") or {}
    out.append(("re-check B14 -> B14-R: resolved identity, farmer_registration; nothing still open",
                rc.get("resolved") == ["identity", "farmer_registration"] and rc.get("still_open") == []
                and rc.get("new_gaps") == []))
    out.append(("re-check timeline has recheck_compared in order", r.status_code == 200 and not case_problems(b)))
    code = client.post("/check", data={"applicant": "Juan M. Dela Cruz", "use_samples": "B01",
                                       "previous_case": a["case"]["case_id"]}).status_code
    out.append((f"re-check against another applicant's case -> {code}", code == 400))
    code = client.post("/check", data={"applicant": "Teresa Lopez", "use_samples": "B14",
                                       "previous_case": "0" * 32}).status_code
    out.append((f"re-check against unknown case -> {code}", code == 404))
    note = "Visited the farm; I recommend nothing, officer decides"
    j = client.post("/check", data={"applicant": "Juan M. Dela Cruz", "use_samples": "B01",
                                    "field_farm_size_ha": "3.0", "field_note": note}).json()
    farm = [f for f in j["flags"] if f["id"] == "XC-FARM"]
    md = j["loan_file"]["markdown"]
    out.append(("field visit 3.0 ha on B01 raises XC-FARM citing the field visit",
                bool(farm) and "officer field visit" in farm[0]["files"]
                and "[src: officer field visit]" in md))
    out.append(("field note kept out of the loan file; loan file hard checks pass",
                note not in md and not loan_file_problems(md) and j["field_visit"]["note"] == note))
    j = client.post("/check", data={"applicant": "Juan M. Dela Cruz", "use_samples": "B01",
                                    "field_farm_size_ha": "1.9"}).json()
    out.append(("field visit 1.9 ha on B01 (within 10%) raises no flag", j["flags"] == []))
    code = client.post("/check", data={"applicant": "Juan M. Dela Cruz", "use_samples": "B01",
                                       "field_farm_size_ha": "abc"}).status_code
    out.append((f"field farm size 'abc' -> {code}", code == 400))
    rows = client.get("/cases").json()["cases"]
    out.append(("GET /cases rows carry totals", bool(rows) and all("ms" in (c.get("totals") or {}) for c in rows[:20])))
    return out


def endpoint_checks(client, case_id, run_ids, markdowns):
    """Once per run: officer note is appended; bad case ids are refused (PLAN.md §5.2);
    case list and loan-file download (PLAN.md §5.4)."""
    out = []
    listed = {c["case_id"] for c in client.get("/cases").json()["cases"]}
    out.append((f"GET /cases lists all {len(run_ids)} cases from this run", set(run_ids) <= listed))
    same = []
    for cid in run_ids:
        r = client.get(f"/cases/{cid}/loan-file.md")
        same.append(r.status_code == 200 and r.text == markdowns[cid]
                    and r.headers.get("content-disposition") == f'attachment; filename="loan-file-{cid[:8]}.md"'
                    and r.headers.get("content-type", "").startswith("text/markdown"))
    out.append((f"GET /cases/<id>/loan-file.md matches the loan file ({sum(same)}/{len(same)})", all(same)))
    for bad in ["ABC", "0" * 32]:
        code = client.get(f"/cases/{bad}/loan-file.md").status_code
        out.append((f"GET /cases/{bad}/loan-file.md -> {code}", code in (404, 422)))
    r = client.post(f"/cases/{case_id}/note", data={"officer": "Scorer", "note": "score.py test note"})
    rec = client.get(f"/cases/{case_id}").json()
    ok = r.status_code == 200 and rec["timeline"][-1]["step"] == "officer_note" \
        and rec["timeline"][-1]["detail"]["note"] == "score.py test note"
    out.append(("POST /cases/<id>/note appends officer_note", ok))
    for bad in ["..%2F..%2Fetc%2Fpasswd", "../etc", "ABC", "0" * 31, "g" * 32, "0" * 32]:
        code = client.get(f"/cases/{bad}").status_code
        out.append((f"GET /cases/{bad} -> {code}", code in (404, 422)))
    code = client.post(f"/cases/{'0' * 32}/note", data={"officer": "x", "note": "y"}).status_code
    out.append((f"POST note to unknown case -> {code}", code == 404))
    code = client.post(f"/cases/{case_id}/note", data={"officer": "x", "note": "y" * 501}).status_code
    out.append((f"POST note of 501 chars -> {code}", code == 400))
    return out


def comparable(r):
    """Reduce an expected.json or a /check response to the scored keys."""
    if "items" in r:  # /check response
        status = {i["id"]: i["status"] for i in r["items"]}
        flags = [f["id"] for f in r["flags"]]
        lk = r["lookup"]
        lookup = f"found:{lk['customer_id']}" if lk["status"] == "found" else lk["status"]
    else:
        status, flags, lookup = r["status"], r["flags"], r["lookup"]
    full = {"status": status, "unrecognised": sorted(r["unrecognised"]), "extra": sorted(r["extra"]),
            "flags": sorted(f for f in flags if f in IMPLEMENTED_FLAGS), "lookup": lookup}
    return {k: full[k] for k in SCORED_KEYS}


def diff(want, got):
    out = []
    for k in SCORED_KEYS:
        if k == "status":
            out += [f"{i}: expected {v}, got {got[k].get(i)}" for i, v in want[k].items() if got[k].get(i) != v]
        elif want[k] != got[k]:
            out.append(f"{k}: expected {want[k]}, got {got[k]}")
    return out


def main():
    mode = "live" if args.live else "offline"
    lines = [f"mode={mode}  model={appmod.MODEL if args.live else '-'}  today={appmod.today_manila()} (Asia/Manila)", ""]

    name_fail = [c for c in NAME_CASES if names_match(c[0], c[1]) != c[2]]
    for a, b, want in NAME_CASES:
        ok = names_match(a, b) == want
        lines.append(f"names_match({a!r}, {b!r}) -> {names_match(a, b)}  {'PASS' if ok else 'FAIL'}")
    lines.append("")

    only = {s.strip() for s in args.only.split(",") if s.strip()}
    ids = [b["id"] for b in appmod.sample_borrowers() if not only or b["id"] in only]
    client = TestClient(appmod.app)
    rows, passed, total_ms = [], 0, 0.0
    tok_in = tok_out = 0
    cost = 0.0 if args.live else None
    first_case = None
    run_ids, markdowns = [], {}
    for bid in ids:
        expected = json.loads((appmod.BORROWERS / bid / "expected.json").read_text())
        t0 = time.perf_counter()
        r = client.post("/check", data={"applicant": expected["applicant"], "use_samples": bid})
        ms = (time.perf_counter() - t0) * 1000
        total_ms += ms
        if r.status_code != 200:
            problems = [f"HTTP {r.status_code}: {r.text[:200]}"]
        else:
            j = r.json()
            problems = diff(comparable(expected), comparable(j))
            problems += loan_file_problems(j["loan_file"]["markdown"]) + case_problems(j)
            t = j["case"]["totals"]
            tok_in += t["input_tokens"]
            tok_out += t["output_tokens"]
            cost = None if cost is None or t["cost_usd"] is None else cost + t["cost_usd"]
            first_case = first_case or j["case"]["case_id"]
            run_ids.append(j["case"]["case_id"])
            markdowns[j["case"]["case_id"]] = j["loan_file"]["markdown"]
        passed += not problems
        rows.append((bid, expected["applicant"], "PASS" if not problems else "FAIL", ms, problems))

    lines.append(f"{'ID':<4} {'Applicant':<22} {'Result':<6} {'ms':>7}  Diff")
    for bid, who, res, ms, problems in rows:
        lines.append(f"{bid:<4} {who:<22} {res:<6} {ms:7.1f}  {' | '.join(problems)}")
    n = len(rows)
    ep = endpoint_checks(client, first_case, run_ids, markdowns) if first_case else [("endpoint checks (no case)", False)]
    ep += intent5_checks(client) if not args.live else []
    lines += ["", "Case endpoints:"] + [f"  {'PASS' if good else 'FAIL'}  {what}" for what, good in ep]
    ep_fail = [w for w, good in ep if not good]
    lines += ["", f"Scored keys: {', '.join(SCORED_KEYS)}; flags: {', '.join(sorted(IMPLEMENTED_FLAGS))}",
              "Also per borrower: loan-file hard checks 1-3 (incl. section 5 Bank records), case file + timeline order, Tagalog message",
              f"{passed}/{n} correct · avg {total_ms / max(n, 1):.1f} ms per borrower",
              f"Totals: {total_ms:.0f} ms · {tok_in} input + {tok_out} output tokens · cost "
              + ("n/a" if cost is None else f"USD {cost:.4f}"),
              f"Name cases: {len(NAME_CASES) - len(name_fail)}/{len(NAME_CASES)} PASS",
              f"Case endpoint checks: {len(ep) - len(ep_fail)}/{len(ep)} PASS"]
    ok = passed == n == 20 and not name_fail and not ep_fail
    lines.append("RESULT: PASS" if ok else "RESULT: FAIL")
    text = "\n".join(lines)
    print(text)

    stamp = datetime.now(MANILA).strftime("%Y%m%d-%H%M")
    reports = BASE / "reports"
    reports.mkdir(exist_ok=True)
    out = reports / f"score-{mode}-{stamp}.md"
    out.write_text(f"# Score report ({mode}, {stamp} Asia/Manila)\n\n```\n{text}\n```\n")
    print(f"\nReport: {out.relative_to(BASE)}")
    if mode == "offline" and not ok:
        sys.exit(1)


main()
