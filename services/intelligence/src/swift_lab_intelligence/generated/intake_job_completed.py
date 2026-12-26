# Code generated from contracts/ by contracts/generator. DO NOT EDIT.

from __future__ import annotations

from typing import Annotated, Literal
from uuid import UUID

from pydantic import AwareDatetime, BaseModel, ConfigDict, Field


class Data(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    jobId: UUID
    sequence: Annotated[int, Field(ge=0)]
    state: Literal["waiting_for_answers", "ready_for_review", "needs_review"]
    result: Annotated[Result, Field(description="A file that follows intake-result.json.")]


class IntakeJobCompleted(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: UUID
    type: Literal["intake.job.completed"]
    schemaVersion: Literal[1]
    tenantId: UUID
    occurredAt: AwareDatetime
    correlationId: UUID
    data: Data


class Result(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    bucket: Annotated[str, Field(min_length=1)]
    key: Annotated[str, Field(min_length=1)]
    sha256: Annotated[str, Field(pattern="^[0-9a-f]{64}$")]


Data.model_rebuild()
IntakeJobCompleted.model_rebuild()
