"""The HTTP app. Work arrives from NATS, so HTTP answers health checks only."""

import asyncio
import logging
from collections.abc import AsyncIterator
from contextlib import asynccontextmanager

from fastapi import FastAPI, Request
from nats.aio.client import Client as NATS
from sqlalchemy.exc import SQLAlchemyError
from starlette.responses import JSONResponse

from swift_lab_intelligence.database import check_database, create_engine
from swift_lab_intelligence.logs import SERVICE_NAME, RequestLogs
from swift_lab_intelligence.settings import Settings

logger = logging.getLogger(__name__)

START_TIMEOUT_SECONDS = 15


async def connect_nats(settings: Settings) -> NATS:
    """Signs in as this service's own NATS user. Later connection losses are retried without end."""

    async def disconnected() -> None:
        logger.warning("NATS disconnected")

    async def reconnected() -> None:
        logger.info("NATS reconnected")

    async def failed(error: Exception) -> None:
        logger.error("NATS error", extra={"fields": {"error": str(error) or type(error).__name__}})

    client = NATS()
    async with asyncio.timeout(START_TIMEOUT_SECONDS):
        await client.connect(
            servers=[settings.nats_url],
            user=settings.nats_user,
            password=settings.nats_password,
            name=SERVICE_NAME,
            connect_timeout=5,
            max_reconnect_attempts=-1,
            disconnected_cb=disconnected,
            reconnected_cb=reconnected,
            error_cb=failed,
        )
    return client


def create_app(settings: Settings) -> FastAPI:
    @asynccontextmanager
    async def lifespan(app: FastAPI) -> AsyncIterator[None]:
        engine = create_engine(settings.database_url)
        await check_database(engine, START_TIMEOUT_SECONDS)
        client = await connect_nats(settings)
        app.state.engine = engine
        app.state.nats_client = client
        try:
            yield
        finally:
            await client.drain()
            await engine.dispose()

    app = FastAPI(title="Swift Lab Intelligence", lifespan=lifespan)
    app.add_middleware(RequestLogs)
    app.add_api_route("/healthz", health)
    app.add_api_route("/readyz", ready, response_model=None)
    return app


def health() -> dict[str, str]:
    return {"status": "ok"}


async def ready(request: Request) -> JSONResponse:
    client: NATS = request.app.state.nats_client
    problem = "" if client.is_connected else "message bus is disconnected"
    try:
        await check_database(request.app.state.engine)
    except (OSError, SQLAlchemyError) as error:  # TimeoutError is an OSError.
        problem = f"database does not answer: {type(error).__name__}"
    if problem:
        logger.warning("service is not ready", extra={"fields": {"error": problem}})
        return JSONResponse(status_code=503, content={"status": "not_ready"})
    return JSONResponse(status_code=200, content={"status": "ready"})
