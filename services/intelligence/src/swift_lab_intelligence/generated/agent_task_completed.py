# Code generated from contracts/ by contracts/generator. DO NOT EDIT.

from __future__ import annotations

from typing import Annotated, Any, Literal
from uuid import UUID

from pydantic import AwareDatetime, BaseModel, ConfigDict, Field


class AgentTaskCompleted(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: UUID
    type: Literal["agent.task.completed"]
    schemaVersion: Literal[1]
    tenantId: UUID
    occurredAt: AwareDatetime
    correlationId: UUID
    data: Data


class Anchor(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    documentId: UUID
    page: Annotated[int | None, Field(ge=1)] = None
    firstBlock: Annotated[int, Field(ge=0)]
    lastBlock: Annotated[int, Field(ge=0)]


class Data(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    actionId: UUID
    status: Literal["succeeded", "failed"]
    output: dict[str, Any] | None = None
    reasoningSummary: Annotated[str | None, Field(max_length=2000)] = None
    sources: list[Source]
    confidence: Annotated[float | None, Field(ge=0.0, le=1.0)] = None
    errorCode: Annotated[str | None, Field(min_length=1)] = None


class Source(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    title: Annotated[str, Field(min_length=1)]
    quote: Annotated[str, Field(min_length=1)]
    anchor: Anchor | None = None


AgentTaskCompleted.model_rebuild()
Data.model_rebuild()
