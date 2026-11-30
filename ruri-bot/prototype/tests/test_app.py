import json
from pathlib import Path

import pytest

import app as app_module

SAMPLES = Path(__file__).resolve().parent.parent / "samples"
EXPECTED = json.loads((SAMPLES / "expected.json").read_text())


def test_sample_set_offline(client, offline):
    r = client.post("/check", data={"applicant": EXPECTED["applicant"], "use_samples": "1", "synthetic_ack": "1"})
    assert r.status_code == 200
    got = r.json()
    status = {i["id"]: i["status"] for i in got["items"]}
    for k, v in EXPECTED["status"].items():
        assert status.get(k) == v, k
    assert sorted(got["unrecognised"]) == sorted(EXPECTED["unrecognised"])


def test_blank_applicant_400(client, offline):
    r = client.post("/check", data={"applicant": "  ", "use_samples": "1"})
    assert r.status_code == 400


def test_no_files_400(client, offline):
    r = client.post("/check", data={"applicant": "Juan M. Dela Cruz", "synthetic_ack": "1"})
    assert r.status_code == 400


def test_mode_none_503(client):
    r = client.post("/check", data={"applicant": "Juan M. Dela Cruz", "use_samples": "1", "synthetic_ack": "1"})
    assert r.status_code == 503


def test_unsupported_file_flagged(client, offline):
    r = client.post(
        "/check",
        data={"applicant": "Juan M. Dela Cruz", "synthetic_ack": "1"},
        files=[("files", ("note.txt", b"hello", "text/plain"))],
    )
    assert r.status_code == 200
    doc = r.json()["documents"]["note.txt"]
    assert doc["legible"] is False
    assert "unsupported file type" in doc["legibility_note"]


def test_missing_ack_400(client, offline):
    r = client.post("/check", data={"applicant": "Juan M. Dela Cruz", "use_samples": "1"})
    assert r.status_code == 400
    assert r.json()["detail"] == "Confirm these are synthetic test documents (tick the box)."


def test_status_offline(client, offline):
    r = client.get("/status")
    assert r.status_code == 200
    body = r.json()
    assert body["mode"] == "offline"
    assert sorted(body["samples"]) == sorted(p.name for p in SAMPLES.glob("*.png"))
    assert len(body["samples"]) == 6


@pytest.mark.parametrize("applicant,on_doc,expected", [
    ("Juan M. Dela Cruz", "DELA CRUZ, JUAN M.", True),
    ("Juan M. Dela Cruz", "Juan Dela Cruz", True),
    ("José Rizal", "Jose Rizal", True),
    ("Juan M. Dela Cruz", "Jose M. Dela Cruz", False),
    ("Juan Dela Cruz", None, False),
])
def test_names_match(applicant, on_doc, expected):
    assert app_module.names_match(applicant, on_doc) is expected
