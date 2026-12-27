import asyncio
from uuid import UUID

import pytest

from swift_lab_intelligence.database import create_engine, tenant_transaction


def test_a_transaction_needs_a_tenant() -> None:
    async def run() -> None:
        engine = create_engine("postgresql+asyncpg://user:synthetic@postgres/swiftlab")
        async with tenant_transaction(engine, UUID(int=0)):
            raise AssertionError("the work ran without a tenant")

    with pytest.raises(ValueError, match="no tenant given"):
        asyncio.run(run())
