# Code generated from contracts/ by contracts/generator. DO NOT EDIT.

from __future__ import annotations

from typing import Annotated, Any
from uuid import UUID

from pydantic import AwareDatetime, BaseModel, ConfigDict, Field


class MessageEnvelope(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: UUID
    type: Annotated[str, Field(min_length=1)]
    schemaVersion: Annotated[int, Field(ge=1)]
    tenantId: UUID
    occurredAt: AwareDatetime
    correlationId: UUID
    data: dict[str, Any]
