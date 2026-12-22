import re
from datetime import date, datetime, timezone

from fastapi.testclient import TestClient

import app as app_module


def test_clean_legible_must_be_true():
    assert app_module.clean({"legible": "false"})["legible"] is False
    assert app_module.clean({"legible": 1})["legible"] is False
    assert app_module.clean({"legible": True})["legible"] is True


def test_clean_bad_types_become_defaults():
    assert app_module.clean({"name_on_document": 123})["name_on_document"] is None
    assert app_module.clean({"name_on_document": "  "})["name_on_document"] is None
    assert app_module.clean({"name_on_document": " Juan "})["name_on_document"] == "Juan"
    assert app_module.clean({"issue_date": 20240101})["issue_date"] is None
    assert app_module.clean({"issue_date": "2024-13-40"})["issue_date"] is None
    assert app_module.clean({"expiry_date": "2024-02-30"})["expiry_date"] is None
    assert app_module.clean({"issue_date": "2024-01-31"})["issue_date"] == "2024-01-31"
    assert app_module.clean({"doc_type": ["x"]})["doc_type"] == "other"
    assert len(app_module.clean({"legibility_note": "x" * 500})["legibility_note"]) == 200


def test_clean_non_dict_is_all_defaults():
    expected = {"doc_type": "other", "legible": False, "legibility_note": "",
                "name_on_document": None, "issue_date": None, "expiry_date": None}
    for bad in (None, "text", ["a"], 5):
        assert app_module.clean(bad) == expected


def test_non_str_name_does_not_500(client, offline, monkeypatch):
    monkeypatch.setattr(app_module, "read_offline", lambda *a: {
        "doc_type": "national_id", "legible": True, "name_on_document": 123})
    r = client.post("/check", data={"applicant": "Juan M. Dela Cruz", "synthetic_ack": "1"},
                    files=[("files", ("a.png", b"\x89PNG....", "image/png"))])
    assert r.status_code == 200
    ident = next(i for i in r.json()["items"] if i["status"] != "missing")
    assert ident["status"] == "problem"


def test_today_ph():
    assert app_module.today_ph(datetime(2026, 1, 1, 17, 0, tzinfo=timezone.utc)) == date(2026, 1, 2)
    assert isinstance(app_module.today_ph(), date)


def test_upload_over_total_cap_413(client, offline):
    big = b"\x89PNG" + b"0" * 2_100_000
    r = client.post("/check", data={"applicant": "Juan M. Dela Cruz", "synthetic_ack": "1"},
                    files=[("files", ("a.png", big, "image/png")), ("files", ("b.png", big, "image/png"))])
    assert r.status_code == 413


def test_docs_are_hidden(client):
    assert client.get("/docs").status_code == 404
    assert client.get("/openapi.json").status_code == 404


def test_security_headers_on_index(client):
    r = client.get("/")
    assert r.headers["X-Content-Type-Options"] == "nosniff"
    assert r.headers["X-Frame-Options"] == "DENY"
    assert "frame-ancestors 'none'" in r.headers["Content-Security-Policy"]


def test_status_hashes(client):
    j = client.get("/status").json()
    assert re.fullmatch(r"[0-9a-f]{12}", j["policy_sha"])
    assert re.fullmatch(r"[0-9a-f]{12}", j["prompt_sha"])


def test_check_response_has_hashes(client, offline):
    r = client.post("/check", data={"applicant": "Juan M. Dela Cruz", "use_samples": "1", "synthetic_ack": "1"})
    assert r.json()["policy_sha"] == app_module.POLICY_SHA
    assert r.json()["prompt_sha"] == app_module.PROMPT_SHA


def test_unexpected_error_is_json_500_with_headers(offline, monkeypatch):
    def boom(*a, **k):
        raise RuntimeError("secret internals")
    monkeypatch.setattr(app_module, "evaluate", boom)
    c = TestClient(app_module.app, raise_server_exceptions=False)
    r = c.post("/check", data={"applicant": "Juan M. Dela Cruz", "use_samples": "1", "synthetic_ack": "1"})
    assert r.status_code == 500
    assert r.json()["detail"] == "Something went wrong on the server. Try again."
    assert "secret" not in r.text
    assert r.headers["X-Content-Type-Options"] == "nosniff"
    assert "frame-ancestors 'none'" in r.headers["Content-Security-Policy"]


def test_index_has_ack_and_notice(client):
    r = client.get("/")
    assert r.status_code == 200
    for needle in ['id="ack"', 'id="notice"', "synthetic_ack", "Demo mode: files are not sent",
                   "the file names", "normally within 32"]:
        assert needle in r.text
    assert "at most 32" not in r.text
