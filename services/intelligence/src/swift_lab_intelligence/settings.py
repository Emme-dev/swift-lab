"""Start-up settings, read from environment variables."""

import os
from dataclasses import dataclass, field


class SettingsError(Exception):
    """A setting is missing or malformed. The message names settings and never shows a value."""


@dataclass(frozen=True)
class Settings:
    host: str
    port: int
    nats_url: str
    nats_user: str
    nats_password: str = field(repr=False)


def load_settings() -> Settings:
    names = ("HTTP_ADDR", "NATS_URL", "NATS_USER", "NATS_PASSWORD")
    values = {name: os.environ.get(name, "").strip() for name in names}
    missing = [name for name, value in values.items() if not value]
    if missing:
        raise SettingsError(f"missing settings: {', '.join(missing)}")

    host, separator, port = values["HTTP_ADDR"].rpartition(":")
    if not separator or not port.isdecimal() or not 0 < int(port) < 65536:
        raise SettingsError("HTTP_ADDR must look like host:port or :port")
    return Settings(
        host=host or "0.0.0.0",
        port=int(port),
        nats_url=values["NATS_URL"],
        nats_user=values["NATS_USER"],
        nats_password=values["NATS_PASSWORD"],
    )
