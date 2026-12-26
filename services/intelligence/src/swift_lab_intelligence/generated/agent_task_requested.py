# Code generated from contracts/ by contracts/generator. DO NOT EDIT.

from __future__ import annotations

from typing import Annotated, Any, Literal
from uuid import UUID

from pydantic import AwareDatetime, BaseModel, ConfigDict, Field


class AgentTaskRequested(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: UUID
    type: Literal["agent.task.requested"]
    schemaVersion: Literal[1]
    tenantId: UUID
    occurredAt: AwareDatetime
    correlationId: UUID
    data: Data


class Data(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    actionId: UUID
    agentKey: Annotated[str, Field(min_length=1)]
    action: Annotated[str, Field(min_length=1)]
    autonomyLevel: Annotated[int, Field(ge=0, le=3)]
    goal: Annotated[str, Field(min_length=1)]
    input: Annotated[
        dict[str, Any],
        Field(description="Only what the action was granted. Never contains payment data."),
    ]
    files: list[File]
    searchScope: SearchScope
    outputSchema: OutputSchema
    expiresAt: AwareDatetime


class File(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    bucket: Annotated[str, Field(min_length=1)]
    key: Annotated[str, Field(min_length=1)]
    sha256: Annotated[str, Field(pattern="^[0-9a-f]{64}$")]


class OutputSchema(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    name: Annotated[str, Field(min_length=1)]
    version: Annotated[int, Field(ge=1)]


class SearchScope(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    processIds: list[UUID]
    audience: Literal["staff", "external"]


AgentTaskRequested.model_rebuild()
Data.model_rebuild()
