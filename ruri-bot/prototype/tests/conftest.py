import sys
from pathlib import Path

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))

import app as app_module  # noqa: E402
from fastapi.testclient import TestClient  # noqa: E402


@pytest.fixture(autouse=True)
def _clean_env(monkeypatch):
    for key in ("ANTHROPIC_API_KEY", "DEMO_OFFLINE", "VERCEL_ENV", "DATABASE_URL", "IP_HASH_SALT",
                "LIVE_PROCESSING_APPROVED", "CRON_SECRET", "DAILY_DOC_CAP", "IP_HOURLY_DOC_CAP"):
        monkeypatch.delenv(key, raising=False)


@pytest.fixture
def client():
    return TestClient(app_module.app)


@pytest.fixture
def offline(monkeypatch):
    monkeypatch.setenv("DEMO_OFFLINE", "1")
