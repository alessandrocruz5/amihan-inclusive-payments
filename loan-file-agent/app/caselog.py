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


def add_note(record: dict, officer: str, note: str) -> dict:
    record["timeline"].append(event("officer_note", officer=officer, note=note))
    save(record)
    return record
