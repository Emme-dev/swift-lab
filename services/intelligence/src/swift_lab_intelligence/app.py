"""Health endpoints for the intelligence service foundation."""

import os
from collections.abc import AsyncIterator
from contextlib import asynccontextmanager

from fastapi import FastAPI, Request
from nats.aio.client import Client as NATS
from starlette.responses import JSONResponse


@asynccontextmanager
async def lifespan(app: FastAPI) -> AsyncIterator[None]:
    client = NATS()
    await client.connect(
        servers=[os.environ.get("NATS_URL", "nats://nats:4222")],
        connect_timeout=5,
        max_reconnect_attempts=-1,
    )
    app.state.nats_client = client
    try:
        yield
    finally:
        await client.drain()


app = FastAPI(title="Swift Lab Intelligence", lifespan=lifespan)


@app.get("/healthz")
def health() -> dict[str, str]:
    return {"status": "ok"}


@app.get("/readyz")
async def ready(request: Request) -> JSONResponse:
    client: NATS | None = getattr(request.app.state, "nats_client", None)
    if client is None or not client.is_connected:
        return JSONResponse(status_code=503, content={"status": "not_ready"})
    return JSONResponse(status_code=200, content={"status": "ready"})
