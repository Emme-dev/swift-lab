"""Structured logs, and the IDs that link them to a request."""

import json
import logging
import sys
import time
from contextvars import ContextVar
from datetime import UTC, datetime
from typing import Any
from uuid import uuid4

from starlette.responses import JSONResponse
from starlette.types import ASGIApp, Message, Receive, Scope, Send

SERVICE_NAME = "intelligence"

request_id: ContextVar[str] = ContextVar("request_id", default="")
correlation_id: ContextVar[str] = ContextVar("correlation_id", default="")

logger = logging.getLogger(__name__)


class JsonFormatter(logging.Formatter):
    """Writes one JSON object per line. Extra values are passed as `extra={"fields": {...}}`."""

    def format(self, record: logging.LogRecord) -> str:
        entry: dict[str, Any] = {
            "time": datetime.fromtimestamp(record.created, UTC).isoformat(),
            "level": "WARN" if record.levelno == logging.WARNING else record.levelname,
            "msg": record.getMessage(),
            "service": SERVICE_NAME,
        }
        entry.update(getattr(record, "fields", {}))
        if request_id.get():
            entry["request_id"] = request_id.get()
        if correlation_id.get():
            entry["correlation_id"] = correlation_id.get()
        if record.exc_info:
            entry["error"] = self.formatException(record.exc_info)
        return json.dumps(entry, default=str)


def configure_logs() -> None:
    handler = logging.StreamHandler(sys.stdout)
    handler.setFormatter(JsonFormatter())
    logging.basicConfig(level=logging.INFO, handlers=[handler], force=True)


class RequestLogs:
    """Gives each request its IDs, logs it, and turns an unexpected error into a 500 answer.

    Only health checks arrive over HTTP, so IDs sent by the caller are ignored.
    """

    def __init__(self, app: ASGIApp) -> None:
        self.app = app

    async def __call__(self, scope: Scope, receive: Receive, send: Send) -> None:
        if scope["type"] != "http":
            await self.app(scope, receive, send)
            return

        started = time.perf_counter()
        status = 0
        current_id = str(uuid4())
        request_token = request_id.set(current_id)
        correlation_token = correlation_id.set(str(uuid4()))

        async def send_with_id(message: Message) -> None:
            nonlocal status
            if message["type"] == "http.response.start":
                status = message["status"]
                header = (b"x-request-id", current_id.encode())
                message = {**message, "headers": [*message.get("headers", []), header]}
            await send(message)

        try:
            try:
                await self.app(scope, receive, send_with_id)
            except Exception:
                logger.exception("request failed unexpectedly")
                if status == 0:
                    await _internal_error(current_id)(scope, receive, send_with_id)
            health_check = scope["path"] in ("/healthz", "/readyz") and status < 400
            logger.log(
                logging.DEBUG if health_check else logging.INFO,
                "http request",
                extra={
                    "fields": {
                        "method": scope["method"],
                        "path": scope["path"],
                        "status": status,
                        "duration_ms": round((time.perf_counter() - started) * 1000),
                    }
                },
            )
        finally:
            request_id.reset(request_token)
            correlation_id.reset(correlation_token)


def _internal_error(current_id: str) -> JSONResponse:
    return JSONResponse(
        status_code=500,
        content={
            "code": "internal_error",
            "message": "Something went wrong. Try again, or contact support with the "
            "reference code.",
            "details": [],
            "requestId": current_id,
        },
    )
