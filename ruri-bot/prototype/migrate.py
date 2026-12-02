"""Apply db/*.sql in name order. Usage: DATABASE_URL_UNPOOLED=... python migrate.py"""
import os
import sys
from pathlib import Path

import psycopg

DB_DIR = Path(__file__).resolve().parent / "db"


def migrate(url: str) -> list[str]:
    applied = []
    with psycopg.connect(url, connect_timeout=5, autocommit=True, prepare_threshold=None) as conn:
        conn.execute(
            "CREATE TABLE IF NOT EXISTS schema_migrations ("
            "version text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())"
        )
        done = {r[0] for r in conn.execute("SELECT version FROM schema_migrations")}
        for path in sorted(DB_DIR.glob("*.sql")):
            if path.stem in done:
                continue
            with conn.transaction():
                conn.execute(path.read_text())
                conn.execute("INSERT INTO schema_migrations (version) VALUES (%s)", (path.stem,))
            applied.append(path.stem)
    return applied


if __name__ == "__main__":
    dsn = os.environ.get("DATABASE_URL_UNPOOLED") or os.environ.get("DATABASE_URL")
    if not dsn:
        print("Set DATABASE_URL_UNPOOLED or DATABASE_URL.", file=sys.stderr)
        sys.exit(2)
    stems = migrate(dsn)
    print("\n".join(f"applied {s}" for s in stems) if stems else "up to date")
