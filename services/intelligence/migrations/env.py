"""Runs the migrations as the owner of the intel and analytics schemas: alembic upgrade head"""

import asyncio

from alembic import context
from sqlalchemy import Connection, pool
from sqlalchemy.ext.asyncio import create_async_engine

from swift_lab_intelligence.logs import configure_logs
from swift_lab_intelligence.settings import require_settings


def run(connection: Connection) -> None:
    context.configure(connection=connection, version_table_schema="intel")
    with context.begin_transaction():
        context.run_migrations()


async def main() -> None:
    configure_logs()
    url = require_settings("DATABASE_URL")["DATABASE_URL"]
    engine = create_async_engine(url, poolclass=pool.NullPool)
    async with engine.connect() as connection:
        await connection.run_sync(run)
    await engine.dispose()


if context.is_offline_mode():
    raise SystemExit("Migrations need a database connection.")
asyncio.run(main())
