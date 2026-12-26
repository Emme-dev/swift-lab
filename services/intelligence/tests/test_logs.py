import asyncio
import json
import logging
from typing import Any
from uuid import UUID

import pytest
from starlette.types import Message, Receive, Scope, Send

from swift_lab_intelligence.logs import JsonFormatter, RequestLogs

SENT_ID = "0f8b1c1e-6f0e-4b0e-9d55-2f6f0c0d9a11"


async def answer(scope: Scope, receive: Receive, send: Send) -> None:
    if scope["path"] == "/fails":
        raise RuntimeError("secret detail")
    await send({"type": "http.response.start", "status": 200, "headers": []})
    await send({"type": "http.response.body", "body": b""})


def call(path: str, caplog: pytest.LogCaptureFixture) -> tuple[list[Message], list[dict[str, Any]]]:
    sent: list[Message] = []

    async def receive() -> Message:
        return {"type": "http.request"}

    async def send(message: Message) -> None:
        sent.append(message)

    headers = [(b"x-request-id", SENT_ID.encode()), (b"x-correlation-id", SENT_ID.encode())]
    scope = {"type": "http", "method": "GET", "path": path, "headers": headers}
    caplog.set_level(logging.INFO)
    caplog.handler.setFormatter(JsonFormatter())
    asyncio.run(RequestLogs(answer)(scope, receive, send))
    return sent, [json.loads(line) for line in caplog.text.splitlines()]


def test_request_is_logged_with_new_ids(caplog: pytest.LogCaptureFixture) -> None:
    sent, lines = call("/work", caplog)
    [entry] = lines
    assert entry["service"] == "intelligence"
    assert entry["status"] == 200
    assert entry["duration_ms"] >= 0
    assert dict(sent[0]["headers"])[b"x-request-id"].decode() == entry["request_id"]
    for name in ("request_id", "correlation_id"):
        assert str(UUID(entry[name])) != SENT_ID


def test_unexpected_error_is_logged_and_hidden(caplog: pytest.LogCaptureFixture) -> None:
    sent, lines = call("/fails", caplog)
    body = json.loads(sent[1]["body"])
    assert sent[0]["status"] == 500
    assert body["code"] == "internal_error"
    assert body["requestId"] == lines[0]["request_id"]
    assert "secret detail" not in json.dumps(body)
    assert [line["msg"] for line in lines] == ["request failed unexpectedly", "http request"]


def test_successful_health_checks_are_not_logged(caplog: pytest.LogCaptureFixture) -> None:
    assert call("/readyz", caplog)[1] == []
