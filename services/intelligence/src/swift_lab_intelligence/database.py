"""The connection to PostgreSQL, as the user that runs the service and owns nothing."""

import asyncio
from collections.abc import AsyncIterator
from contextlib import asynccontextmanager
from uuid import UUID

from sqlalchemy import text
from sqlalchemy.ext.asyncio import AsyncConnection, AsyncEngine, create_async_engine

CHECK_TIMEOUT_SECONDS = 2


def create_engine(url: str) -> AsyncEngine:
    # hide_parameters keeps row content out of error messages, and so out of the logs.
    return create_async_engine(url, pool_pre_ping=True, hide_parameters=True)


@asynccontextmanager
async def tenant_transaction(
    engine: AsyncEngine, tenant_id: UUID
) -> AsyncIterator[AsyncConnection]:
    """One transaction that sees only this tenant's rows. An error saves nothing.

    The tenant ID must come from a verified message, never from document or message text.
    """
    if tenant_id.int == 0:
        raise ValueError("no tenant given")
    async with engine.begin() as connection:
        # "true" ends the setting with the transaction, so a reused connection does not keep it.
        await connection.execute(
            text("SELECT set_config('app.tenant_id', :tenant_id, true)"),
            {"tenant_id": str(tenant_id)},
        )
        yield connection


async def check_database(
    engine: AsyncEngine, timeout_seconds: float = CHECK_TIMEOUT_SECONDS
) -> None:
    """Raises an error when the database does not answer in time."""
    async with asyncio.timeout(timeout_seconds), engine.connect() as connection:
        await connection.execute(text("SELECT 1"))
