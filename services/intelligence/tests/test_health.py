from swift_lab_intelligence.app import health


def test_health_endpoint_payload() -> None:
    assert health() == {"status": "ok"}
