"""Case records: one JSON file per check in runs/, with a timeline of every step.

An audit trail without a database (PLAN.md §4.8). runs/ is git-ignored.
There is deliberately no way to record an approval or decline: only officer notes.
"""
import json
import re
import uuid
from datetime import datetime
from pathlib import Path
from zoneinfo import ZoneInfo

RUNS = Path(__file__).parent / "runs"
MANILA = ZoneInfo("Asia/Manila")
CASE_ID_RE = re.compile(r"^[0-9a-f]{32}$")


def now():
    return datetime.now(MANILA)


def event(step: str, **detail):
    return {"at": now().isoformat(timespec="seconds"), "step": step, "detail": detail}


def start(applicant: str, mode: str, model):
    """A new case record (not yet saved) with its file name fixed at creation time."""
    created = now()
    case_id = uuid.uuid4().hex
    return {"case_id": case_id, "created_at": created.isoformat(timespec="seconds"),
            "file": f"{created:%Y%m%d-%H%M%S}-{case_id[:8]}.json",
            "applicant": applicant, "mode": mode, "model": model, "timeline": []}


def save(record: dict) -> Path:
    RUNS.mkdir(exist_ok=True)
    path = RUNS / record["file"]
    path.write_text(json.dumps(record, indent=2, ensure_ascii=False) + "\n")
    return path


def load(case_id: str):
    """The record for case_id, or None. Callers must validate case_id with CASE_ID_RE first."""
    if not CASE_ID_RE.fullmatch(case_id):
        return None
    for path in RUNS.glob(f"*-{case_id[:8]}.json"):
        rec = json.loads(path.read_text())
        if rec.get("case_id") == case_id:
            return rec
    return None


STATUSES = ("present", "problem", "missing")


def counts_of(items) -> dict:
    return {s: sum(1 for i in items if i.get("status") == s) for s in STATUSES}


def summary(rec: dict) -> dict:
    """One row of the officer's case list."""
    return {"case_id": rec["case_id"], "created_at": rec.get("created_at"), "applicant": rec.get("applicant"),
            "mode": rec.get("mode"), "counts": rec.get("counts") or counts_of(rec.get("items", [])),
            "flags": [f["id"] for f in rec.get("flags", [])],
            "lookup_status": (rec.get("lookup") or {}).get("status"),
            "notes": sum(1 for e in rec.get("timeline", []) if e.get("step") == "officer_note"),
            "totals": rec.get("totals")}


def compare(prev: dict, items, flags) -> dict:
    """What a return visit changed against an earlier case (PLAN.md §5.5). Item ids and flag ids only."""
    before = {i["id"]: i["status"] for i in prev.get("items", [])}
    now = {i["id"]: i["status"] for i in items}
    was_open = {k for k, v in before.items() if v != "present"}
    fb, fn = {f["id"] for f in prev.get("flags", [])}, {f["id"] for f in flags}
    return {"previous_case_id": prev["case_id"], "previous_created_at": prev.get("created_at"),
            "resolved": [k for k, v in now.items() if k in was_open and v == "present"],
            "still_open": [k for k, v in now.items() if k in was_open and v != "present"],
            "new_gaps": [k for k, v in now.items() if before.get(k) == "present" and v != "present"],
            "flags_cleared": sorted(fb - fn), "flags_new": sorted(fn - fb)}


def list_cases(limit: int = 100):
    """Newest first (file names start with the Manila creation time). Unreadable files are skipped."""
    out = []
    for path in sorted(RUNS.glob("*.json"), reverse=True):
        if len(out) >= limit:
            break
        try:
            rec = json.loads(path.read_text())
            if CASE_ID_RE.fullmatch(str(rec.get("case_id", ""))):
                out.append(summary(rec))
        except (OSError, ValueError, TypeError, KeyError, AttributeError):
            continue
    return out


def add_note(record: dict, officer: str, note: str) -> dict:
    record["timeline"].append(event("officer_note", officer=officer, note=note))
    save(record)
    return record
