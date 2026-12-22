import os
import threading
from uuid import uuid4

import pytest

pytest.importorskip("psycopg")
TEST_URL = os.environ.get("TEST_DATABASE_URL")
if not TEST_URL:
    pytest.skip("TEST_DATABASE_URL not set", allow_module_level=True)

import db  # noqa: E402
import migrate  # noqa: E402


@pytest.fixture(scope="module", autouse=True)
def _migrated():
    migrate.migrate(TEST_URL)
    assert migrate.migrate(TEST_URL) == []


@pytest.fixture
def conn():
    c = db.connect(TEST_URL)
    yield c
    c.close()


def reserve(conn, client_hash, doc_count=1, mode="live", daily_cap=None, client_cap=None):
    return db.reserve_check(
        conn, mode=mode, model=None, policy_sha="p" * 12, prompt_sha="q" * 12,
        client_hash=client_hash, doc_count=doc_count, applicant="Test Applicant",
        daily_cap=daily_cap, client_cap=client_cap,
    )


def live_used(conn):
    return conn.execute(
        "SELECT COALESCE(SUM(doc_count),0) FROM checks "
        "WHERE mode='live' AND created_at > now() - interval '24 hours'"
    ).fetchone()[0]


def test_reserve_then_finish_round_trips(conn):
    ch = uuid4().hex
    cid = reserve(conn, ch)
    row = conn.execute("SELECT status, result FROM checks WHERE id = %s", (cid,)).fetchone()
    assert row == ("started", None)
    db.finish_check(conn, cid, status="done", result={"ok": True})
    row = conn.execute("SELECT status, result FROM checks WHERE id = %s", (cid,)).fetchone()
    assert row == ("done", {"ok": True})


def test_client_cap_blocks_when_sum_passes_cap(conn):
    ch = uuid4().hex
    reserve(conn, ch, doc_count=3, client_cap=4)
    with pytest.raises(db.CapExceeded) as e:
        reserve(conn, ch, doc_count=2, client_cap=4)
    assert e.value.kind == "client"
    reserve(conn, ch, doc_count=1, client_cap=4)  # exactly at the cap is allowed


def test_daily_cap_raises(conn):
    ch = uuid4().hex
    cap = live_used(conn) + 2
    reserve(conn, ch, doc_count=2, daily_cap=cap)
    with pytest.raises(db.CapExceeded) as e:
        reserve(conn, uuid4().hex, doc_count=1, daily_cap=cap)
    assert e.value.kind == "daily"


def test_offline_rows_skip_daily_but_count_toward_client(conn):
    ch = uuid4().hex
    cap = live_used(conn)
    # An offline row does not count toward the daily cap, even with a cap equal to current live usage.
    reserve(conn, ch, doc_count=1, mode="offline", daily_cap=cap + 1, client_cap=2)
    reserve(conn, ch, doc_count=1, mode="offline", daily_cap=cap + 1, client_cap=2)
    assert live_used(conn) == cap
    with pytest.raises(db.CapExceeded) as e:
        reserve(conn, ch, doc_count=1, mode="offline", client_cap=2)
    assert e.value.kind == "client"


def test_purge_deletes_old_keeps_fresh(conn):
    old = reserve(conn, uuid4().hex)
    fresh = reserve(conn, uuid4().hex)
    conn.execute("UPDATE checks SET created_at = now() - interval '31 days' WHERE id = %s", (old,))
    assert db.purge(conn) >= 1
    ids = {str(r[0]) for r in conn.execute("SELECT id FROM checks WHERE id IN (%s, %s)", (old, fresh))}
    assert ids == {fresh}


def test_concurrent_reserves_cannot_overshoot_client_cap():
    ch = uuid4().hex
    results = []
    barrier = threading.Barrier(2)

    def worker():
        c = db.connect(TEST_URL)
        try:
            barrier.wait()
            reserve(c, ch, doc_count=1, client_cap=1)
            results.append("ok")
        except db.CapExceeded:
            results.append("cap")
        finally:
            c.close()

    threads = [threading.Thread(target=worker) for _ in range(2)]
    [t.start() for t in threads]
    [t.join() for t in threads]
    assert sorted(results) == ["cap", "ok"]
