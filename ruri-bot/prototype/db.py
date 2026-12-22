"""Audit log and cost caps on Postgres (Neon). Sync, parameterized SQL only."""
import os

import psycopg
from psycopg.types.json import Jsonb

CAP_LOCK_ID = 727001  # advisory lock for "checks cap"


class CapExceeded(Exception):
    def __init__(self, kind: str):
        super().__init__(kind)
        self.kind = kind  # "daily" | "client"


def url() -> str | None:
    return os.environ.get("DATABASE_URL") or None


def connect(dsn: str | None = None):
    # No server-side prepared statements: Neon's pooler (PgBouncer) runs in transaction mode.
    return psycopg.connect(dsn or url(), connect_timeout=5, autocommit=True, prepare_threshold=None)


def reserve_check(conn, *, mode: str, model: str | None, policy_sha: str, prompt_sha: str,
                  client_hash: str, doc_count: int, applicant: str,
                  daily_cap: int | None, client_cap: int | None) -> str:
    """Check the caps and insert the row in one transaction, behind an advisory lock."""
    with conn.transaction():
        conn.execute("SELECT pg_advisory_xact_lock(%s)", (CAP_LOCK_ID,))
        if daily_cap is not None:
            used = conn.execute(
                "SELECT COALESCE(SUM(doc_count),0) FROM checks "
                "WHERE mode = 'live' AND created_at > now() - interval '24 hours'"
            ).fetchone()[0]
            if used + doc_count > daily_cap:
                raise CapExceeded("daily")
        if client_cap is not None:
            used = conn.execute(
                "SELECT COALESCE(SUM(doc_count),0) FROM checks "
                "WHERE client_hash = %s AND created_at > now() - interval '1 hour'",
                (client_hash,),
            ).fetchone()[0]
            if used + doc_count > client_cap:
                raise CapExceeded("client")
        row = conn.execute(
            "INSERT INTO checks (mode, model, policy_sha, prompt_sha, client_hash, doc_count, applicant) "
            "VALUES (%s, %s, %s, %s, %s, %s, %s) RETURNING id",
            (mode, model, policy_sha, prompt_sha, client_hash, doc_count, applicant),
        ).fetchone()
    return str(row[0])


def finish_check(conn, check_id: str, *, status: str, result: dict | None) -> None:
    conn.execute(
        "UPDATE checks SET status = %s, result = %s WHERE id = %s",
        (status, Jsonb(result) if result is not None else None, check_id),
    )


def purge(conn, days: int = 30) -> int:
    cur = conn.execute(
        "DELETE FROM checks WHERE created_at < now() - make_interval(days => %s)", (days,)
    )
    return cur.rowcount
