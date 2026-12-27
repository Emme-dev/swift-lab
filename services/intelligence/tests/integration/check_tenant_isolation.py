"""Tests the tenant transaction on the running database. Started by "npm run test:database".

Intelligence has no tables yet, so the owner user creates a synthetic one with the usual policy.
"""

import asyncio
import os
from collections.abc import Awaitable, Callable, Sequence
from uuid import UUID, uuid4

import pytest
from sqlalchemy import text
from sqlalchemy.exc import DBAPIError
from sqlalchemy.ext.asyncio import AsyncConnection, AsyncEngine

from swift_lab_intelligence.database import create_engine, tenant_transaction

TABLE = "intel.synthetic_isolation"
SET_UP = f"""
CREATE TABLE {TABLE} (tenant_id uuid NOT NULL, note text NOT NULL);
ALTER TABLE {TABLE} ENABLE ROW LEVEL SECURITY;
ALTER TABLE {TABLE} FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON {TABLE}
  USING (tenant_id = intel.current_tenant_id()) WITH CHECK (tenant_id = intel.current_tenant_id());
GRANT SELECT, INSERT, UPDATE ON {TABLE} TO swiftlab_intelligence
"""

Work = Callable[[AsyncEngine, UUID, UUID], Awaitable[None]]


async def add(connection: AsyncConnection, tenant: UUID, note: str = "SYNTHETIC") -> None:
    statement = text(f"INSERT INTO {TABLE} VALUES (:tenant, :note)")
    await connection.execute(statement, {"tenant": tenant, "note": note})


async def tenants(connection: AsyncConnection) -> Sequence[UUID]:
    return (await connection.execute(text(f"SELECT tenant_id FROM {TABLE}"))).scalars().all()


def with_two_tenants(work: Work) -> None:
    """Gives work two tenants with one equal row each."""

    async def run() -> None:
        owner = create_engine(os.environ["OWNER_DATABASE_URL"])
        service = create_engine(os.environ["DATABASE_URL"])
        try:
            async with owner.begin() as connection:
                for statement in SET_UP.split(";"):
                    await connection.execute(text(statement))
            first, second = uuid4(), uuid4()
            for tenant in (first, second):
                async with tenant_transaction(service, tenant) as connection:
                    await add(connection, tenant)
            await work(service, first, second)
        finally:
            await service.dispose()
            async with owner.begin() as connection:
                await connection.execute(text(f"DROP TABLE IF EXISTS {TABLE}"))
            await owner.dispose()

    asyncio.run(run())


def test_a_tenant_reaches_only_its_own_rows() -> None:
    async def work(service: AsyncEngine, first: UUID, second: UUID) -> None:
        async with tenant_transaction(service, first) as connection:
            assert await tenants(connection) == [first]
            changed = await connection.execute(
                text(f"UPDATE {TABLE} SET note = 'changed' WHERE tenant_id = :tenant"),
                {"tenant": second},
            )
            assert changed.rowcount == 0
        with pytest.raises(DBAPIError, match="row-level security"):
            async with tenant_transaction(service, first) as connection:
                await add(connection, second)

    with_two_tenants(work)


def test_nothing_is_visible_without_a_tenant() -> None:
    async def work(service: AsyncEngine, first: UUID, _second: UUID) -> None:
        async with service.begin() as connection:
            assert await tenants(connection) == []
        with pytest.raises(DBAPIError, match="row-level security"):
            async with service.begin() as connection:
                await add(connection, first)

    with_two_tenants(work)


def test_failed_work_saves_nothing() -> None:
    async def work(service: AsyncEngine, first: UUID, _second: UUID) -> None:
        with pytest.raises(RuntimeError):
            async with tenant_transaction(service, first) as connection:
                await add(connection, first)
                raise RuntimeError("synthetic failure")
        async with tenant_transaction(service, first) as connection:
            assert len(await tenants(connection)) == 1

    with_two_tenants(work)


def test_reused_connections_keep_no_tenant() -> None:
    async def work(service: AsyncEngine, first: UUID, second: UUID) -> None:
        async def read(tenant: UUID) -> None:
            async with tenant_transaction(service, tenant) as connection:
                assert await tenants(connection) == [tenant]

        await asyncio.gather(*(read(tenant) for tenant in [first, second] * 50))

    with_two_tenants(work)
