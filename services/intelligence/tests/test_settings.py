import pytest

from swift_lab_intelligence.settings import SettingsError, load_settings

VALUES = {
    "HTTP_ADDR": ":8000",
    "DATABASE_URL": "postgresql+asyncpg://user:synthetic@postgres/swiftlab",
    "NATS_URL": "nats://nats:4222",
    "NATS_USER": "intelligence",
    "NATS_PASSWORD": "synthetic",
}


@pytest.fixture(autouse=True)
def environment(monkeypatch: pytest.MonkeyPatch) -> None:
    for name, value in VALUES.items():
        monkeypatch.setenv(name, value)


def test_settings_are_read() -> None:
    settings = load_settings()
    assert (settings.host, settings.port) == ("0.0.0.0", 8000)
    assert "synthetic" not in repr(settings)


def test_every_missing_setting_is_named(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.delenv("NATS_URL")
    monkeypatch.setenv("NATS_PASSWORD", " ")
    with pytest.raises(SettingsError, match="^missing settings: NATS_URL, NATS_PASSWORD$"):
        load_settings()


@pytest.mark.parametrize("address", ["8000", "host:", ":port", ":70000"])
def test_malformed_address_is_refused(monkeypatch: pytest.MonkeyPatch, address: str) -> None:
    monkeypatch.setenv("HTTP_ADDR", address)
    with pytest.raises(SettingsError, match="HTTP_ADDR"):
        load_settings()
