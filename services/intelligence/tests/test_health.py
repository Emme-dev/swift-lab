import asyncio
from types import SimpleNamespace

import pytest
from sqlalchemy.exc import OperationalError

from swift_lab_intelligence import app


def test_health_endpoint_payload() -> None:
    assert app.health() == {"status": "ok"}


@pytest.mark.parametrize(
    ("connected", "database_error", "status"),
    [
        (True, None, 200),
        (False, None, 503),
        (True, TimeoutError(), 503),
        (True, OperationalError("SELECT 1", None, Exception()), 503),
    ],
)
def test_readiness_follows_nats_and_the_database(
    monkeypatch: pytest.MonkeyPatch,
    connected: bool,
    database_error: Exception | None,
    status: int,
) -> None:
    async def check_database(_engine: object) -> None:
        if database_error:
            raise database_error

    monkeypatch.setattr(app, "check_database", check_database)
    state = SimpleNamespace(nats_client=SimpleNamespace(is_connected=connected), engine=None)
    request = SimpleNamespace(app=SimpleNamespace(state=state))
    assert asyncio.run(app.ready(request)).status_code == status
