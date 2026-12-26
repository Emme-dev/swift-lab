"""The connection to PostgreSQL, as the user that runs the service and owns nothing."""

import asyncio

from sqlalchemy import text
from sqlalchemy.ext.asyncio import AsyncEngine, create_async_engine

CHECK_TIMEOUT_SECONDS = 2


def create_engine(url: str) -> AsyncEngine:
    # hide_parameters keeps row content out of error messages, and so out of the logs.
    return create_async_engine(url, pool_pre_ping=True, hide_parameters=True)


async def check_database(
    engine: AsyncEngine, timeout_seconds: float = CHECK_TIMEOUT_SECONDS
) -> None:
    """Raises an error when the database does not answer in time."""
    async with asyncio.timeout(timeout_seconds), engine.connect() as connection:
        await connection.execute(text("SELECT 1"))
