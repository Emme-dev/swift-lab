import asyncio
from types import SimpleNamespace

import pytest

from swift_lab_intelligence.app import health, ready


def test_health_endpoint_payload() -> None:
    assert health() == {"status": "ok"}


@pytest.mark.parametrize(("connected", "status"), [(True, 200), (False, 503)])
def test_readiness_follows_the_nats_connection(connected: bool, status: int) -> None:
    client = SimpleNamespace(is_connected=connected)
    request = SimpleNamespace(app=SimpleNamespace(state=SimpleNamespace(nats_client=client)))
    assert asyncio.run(ready(request)).status_code == status
