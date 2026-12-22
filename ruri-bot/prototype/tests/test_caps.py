import os

import pytest
from fastapi.testclient import TestClient

import app as app_module
import db

TEST_URL = os.environ.get("TEST_DATABASE_URL")
FORM = {"applicant": "Juan M. Dela Cruz", "use_samples": "1", "synthetic_ack": "1"}
GATE_MSG = "Live document reading is not enabled on this deployment."
NOT_CONFIGURED = "Service not configured. Try again later."
GOOD_READ = {"doc_type": "national_id", "legible": True, "legibility_note": "",
             "name_on_document": "Juan M. Dela Cruz", "issue_date": "2025-01-01", "expiry_date": None}


class FakeDB:
    def __init__(self):
        self.connect_exc = None
        self.reserve_exc = None
        self.reserve_calls = []
        self.finish_calls = []
        self.purge_calls = []
        self.closed = 0
        self.purge_result = 0

    def connect(self, dsn=None):
        if self.connect_exc:
            raise self.connect_exc
        fake = self

        class Conn:
            def close(self):
                fake.closed += 1
        return Conn()

    def purge(self, conn, days=30):
        self.purge_calls.append(days)
        return self.purge_result

    def reserve_check(self, conn, **kw):
        self.reserve_calls.append(kw)
        if self.reserve_exc:
            raise self.reserve_exc
        return "11111111-1111-1111-1111-111111111111"

    def finish_check(self, conn, check_id, *, status, result):
        self.finish_calls.append((check_id, status, result))


@pytest.fixture
def fake_db(monkeypatch):
    f = FakeDB()
    monkeypatch.setenv("DATABASE_URL", "postgresql://fake/fake")
    for name in ("connect", "purge", "reserve_check", "finish_check"):
        monkeypatch.setattr(db, name, getattr(f, name))
    return f


@pytest.fixture
def reads(monkeypatch):
    calls = []

    def fake_read_live(name, data, media):
        calls.append(name)
        return dict(GOOD_READ)
    monkeypatch.setattr(app_module, "read_live", fake_read_live)
    return calls


@pytest.fixture
def live(monkeypatch, reads):
    monkeypatch.setenv("ANTHROPIC_API_KEY", "x")
    return reads


@pytest.fixture
def vercel_live(monkeypatch, live):
    monkeypatch.setenv("VERCEL_ENV", "production")
    monkeypatch.setenv("LIVE_PROCESSING_APPROVED", "1")
    monkeypatch.setenv("IP_HASH_SALT", "pepper")
    return live


# ---------- D18 live gate ----------

@pytest.mark.parametrize("approved", [None, "0"])
def test_live_gate_on_vercel(client, live, fake_db, monkeypatch, approved):
    monkeypatch.setenv("VERCEL_ENV", "production")
    monkeypatch.setenv("IP_HASH_SALT", "pepper")
    if approved is not None:
        monkeypatch.setenv("LIVE_PROCESSING_APPROVED", approved)
    r = client.post("/check", data=FORM)
    assert r.status_code == 503
    assert r.json()["detail"] == GATE_MSG
    assert live == []
    assert fake_db.reserve_calls == []


# ---------- caps (live) ----------

def test_client_cap_429(client, vercel_live, fake_db):
    fake_db.reserve_exc = db.CapExceeded("client")
    r = client.post("/check", data=FORM)
    assert r.status_code == 429
    assert r.headers["Retry-After"] == "3600"
    assert "hourly limit" in r.json()["detail"]
    assert vercel_live == []
    assert fake_db.closed == 1


def test_daily_cap_429(client, vercel_live, fake_db):
    fake_db.reserve_exc = db.CapExceeded("daily")
    r = client.post("/check", data=FORM)
    assert r.status_code == 429
    assert "Today's usage limit" in r.json()["detail"]
    assert vercel_live == []


def test_live_on_vercel_passes_both_caps_and_finishes(client, vercel_live, fake_db, monkeypatch):
    monkeypatch.setenv("DAILY_DOC_CAP", "50")
    r = client.post("/check", data=FORM)
    assert r.status_code == 200
    body = r.json()
    assert body["check_id"] == "11111111-1111-1111-1111-111111111111"
    (kw,) = fake_db.reserve_calls
    assert kw["daily_cap"] == 50 and kw["client_cap"] == 36
    assert kw["mode"] == "live" and kw["model"] == app_module.MODEL
    assert kw["doc_count"] == len(vercel_live) == 6
    assert fake_db.purge_calls == [30]
    (cid, status, result) = fake_db.finish_calls[0]
    assert status == "done"
    assert set(result) == {"items", "unrecognised", "counts", "documents"}
    assert result["counts"] == body["counts"]
    assert fake_db.closed == 1


# ---------- D19 / offline on Vercel ----------

def test_offline_on_vercel_applies_client_cap_only(client, offline, fake_db, monkeypatch):
    monkeypatch.setenv("VERCEL_ENV", "production")
    monkeypatch.setenv("IP_HASH_SALT", "pepper")
    r = client.post("/check", data=FORM)
    assert r.status_code == 200
    (kw,) = fake_db.reserve_calls
    assert kw["daily_cap"] is None
    assert kw["client_cap"] == 36
    assert kw["mode"] == "offline" and kw["model"] is None


def test_offline_on_vercel_client_cap_429(client, offline, fake_db, monkeypatch):
    monkeypatch.setenv("VERCEL_ENV", "production")
    monkeypatch.setenv("IP_HASH_SALT", "pepper")
    fake_db.reserve_exc = db.CapExceeded("client")
    r = client.post("/check", data=FORM)
    assert r.status_code == 429
    assert r.headers["Retry-After"] == "3600"


@pytest.mark.parametrize("where", ["connect", "reserve"])
def test_offline_on_vercel_db_error_degrades(client, offline, fake_db, monkeypatch, where):
    monkeypatch.setenv("VERCEL_ENV", "production")
    monkeypatch.setenv("IP_HASH_SALT", "pepper")
    if where == "connect":
        fake_db.connect_exc = Exception("down")
    else:
        fake_db.reserve_exc = Exception('relation "checks" does not exist')
    r = client.post("/check", data=FORM)
    assert r.status_code == 200
    assert r.json()["check_id"] is None
    assert fake_db.finish_calls == []


def test_preview_offline_without_salt_skips_audit(client, offline, fake_db, monkeypatch):
    monkeypatch.setenv("VERCEL_ENV", "preview")
    r = client.post("/check", data=FORM)
    assert r.status_code == 200
    assert r.json()["check_id"] is None
    assert fake_db.reserve_calls == []


# ---------- D6 fail closed (live on Vercel) ----------

def test_live_on_vercel_without_db_503(client, vercel_live):
    r = client.post("/check", data=FORM)
    assert r.status_code == 503
    assert r.json()["detail"] == NOT_CONFIGURED
    assert vercel_live == []


def test_live_on_vercel_without_salt_503(client, vercel_live, fake_db, monkeypatch):
    monkeypatch.delenv("IP_HASH_SALT")
    r = client.post("/check", data=FORM)
    assert r.status_code == 503
    assert r.json()["detail"] == NOT_CONFIGURED
    assert vercel_live == []
    assert fake_db.reserve_calls == []


@pytest.mark.parametrize("where", ["connect", "reserve"])
def test_live_on_vercel_db_error_503(client, vercel_live, fake_db, where):
    if where == "connect":
        fake_db.connect_exc = Exception("down")
    else:
        fake_db.reserve_exc = Exception("boom")
    r = client.post("/check", data=FORM)
    assert r.status_code == 503
    assert r.json()["detail"] == NOT_CONFIGURED
    assert vercel_live == []


# ---------- local (off Vercel) ----------

def test_local_offline_without_db(client, offline):
    r = client.post("/check", data=FORM)
    assert r.status_code == 200
    assert r.json()["check_id"] is None


def test_local_offline_with_db_passes_no_caps(client, offline, fake_db):
    r = client.post("/check", data=FORM)
    assert r.status_code == 200
    (kw,) = fake_db.reserve_calls
    assert kw["daily_cap"] is None and kw["client_cap"] is None


def test_local_db_error_continues_without_audit(client, offline, fake_db):
    fake_db.connect_exc = Exception("down")
    r = client.post("/check", data=FORM)
    assert r.status_code == 200
    assert r.json()["check_id"] is None


def test_finish_error_does_not_fail_response(client, offline, fake_db, monkeypatch):
    def broken_finish(*a, **k):
        raise Exception("lost connection")
    monkeypatch.setattr(db, "finish_check", broken_finish)
    r = client.post("/check", data=FORM)
    assert r.status_code == 200
    assert r.json()["check_id"] == "11111111-1111-1111-1111-111111111111"


def test_evaluate_error_marks_failed_and_500(offline, fake_db, monkeypatch):
    def boom(*a, **k):
        raise RuntimeError("rules broke")
    monkeypatch.setattr(app_module, "evaluate", boom)
    c = TestClient(app_module.app, raise_server_exceptions=False)
    r = c.post("/check", data=FORM)
    assert r.status_code == 500
    assert r.json()["detail"] == "Something went wrong on the server. Try again."
    assert fake_db.finish_calls == [("11111111-1111-1111-1111-111111111111", "failed", None)]
    assert fake_db.closed == 1


# ---------- client identity ----------

def test_client_hash_varies_by_ip_and_hides_it(client, offline, fake_db, monkeypatch):
    monkeypatch.setenv("VERCEL_ENV", "production")
    monkeypatch.setenv("IP_HASH_SALT", "pepper")
    client.post("/check", data=FORM, headers={"x-real-ip": "1.2.3.4"})
    client.post("/check", data=FORM, headers={"x-real-ip": "5.6.7.8"})
    a, b = (kw["client_hash"] for kw in fake_db.reserve_calls)
    assert a != b
    assert "1.2.3.4" not in a and "5.6.7.8" not in b
    assert len(a) == 32


def test_client_ip_fallbacks():
    class Req:
        def __init__(self, headers, host="9.9.9.9"):
            self.headers = headers
            self.client = type("C", (), {"host": host})() if host else None
    assert app_module.client_ip(Req({"x-real-ip": "1.1.1.1", "x-forwarded-for": "2.2.2.2"})) == "1.1.1.1"
    assert app_module.client_ip(Req({"x-forwarded-for": " 2.2.2.2, 3.3.3.3"})) == "2.2.2.2"
    assert app_module.client_ip(Req({})) == "9.9.9.9"
    assert app_module.client_ip(Req({}, host=None)) == "unknown"


# ---------- /cron/purge ----------

@pytest.fixture
def purge_db(fake_db):
    fake_db.purge_result = 3
    return fake_db


def test_purge_without_secret_503(client, purge_db):
    r = client.get("/cron/purge", headers={"Authorization": "Bearer anything"})
    assert r.status_code == 503
    assert purge_db.purge_calls == []


@pytest.mark.parametrize("headers", [{}, {"Authorization": "Bearer wrong"}, {"Authorization": "s3cret"}])
def test_purge_bad_bearer_401(client, purge_db, monkeypatch, headers):
    monkeypatch.setenv("CRON_SECRET", "s3cret")
    r = client.get("/cron/purge", headers=headers)
    assert r.status_code == 401
    assert r.json() == {"detail": "Unauthorized."}
    assert purge_db.purge_calls == []


def test_purge_non_ascii_bearer_401(client, purge_db, monkeypatch):
    monkeypatch.setenv("CRON_SECRET", "s3cret")
    r = client.get("/cron/purge", headers={"Authorization": "Bearer é".encode()})
    assert r.status_code == 401
    assert purge_db.purge_calls == []


def test_purge_ok(client, purge_db, monkeypatch):
    monkeypatch.setenv("CRON_SECRET", "s3cret")
    r = client.get("/cron/purge", headers={"Authorization": "Bearer s3cret"})
    assert r.status_code == 200
    assert r.json() == {"deleted": 3}
    assert purge_db.purge_calls == [30]
    assert purge_db.closed == 1


def test_purge_without_db_503(client, monkeypatch):
    monkeypatch.setenv("CRON_SECRET", "s3cret")
    r = client.get("/cron/purge", headers={"Authorization": "Bearer s3cret"})
    assert r.status_code == 503
    assert r.json() == {"detail": "Purge not configured."}


# ---------- real Postgres ----------

@pytest.mark.skipif(not TEST_URL, reason="TEST_DATABASE_URL not set")
def test_real_db_writes_one_done_row(client, offline, monkeypatch):
    import migrate
    migrate.migrate(TEST_URL)
    monkeypatch.setenv("DATABASE_URL", TEST_URL)
    r = client.post("/check", data=FORM)
    assert r.status_code == 200
    body = r.json()
    cid = body["check_id"]
    assert cid
    st = client.get("/status").json()
    with db.connect(TEST_URL) as conn:
        try:
            rows = conn.execute(
                "SELECT status, result, policy_sha, prompt_sha, mode, doc_count FROM checks WHERE id = %s",
                (cid,)).fetchall()
            assert len(rows) == 1
            status, result, policy_sha, prompt_sha, mode, doc_count = rows[0]
            assert status == "done"
            assert result["counts"] == body["counts"]
            assert policy_sha == st["policy_sha"] and prompt_sha == st["prompt_sha"]
            assert mode == "offline" and doc_count == 6
        finally:
            conn.execute("DELETE FROM checks WHERE id = %s", (cid,))
