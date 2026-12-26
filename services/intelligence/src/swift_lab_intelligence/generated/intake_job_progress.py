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
    state: Literal[
        "converting",
        "planning",
        "running",
        "waiting_for_answers",
        "ready_for_review",
        "needs_review",
        "cancelled",
        "error",
    ]
    sectionsDone: Annotated[int, Field(ge=0)]
    sectionsTotal: Annotated[int, Field(ge=0)]
    errorCode: Annotated[str | None, Field(min_length=1)] = None


class IntakeJobProgress(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: UUID
    type: Literal["intake.job.progress"]
    schemaVersion: Literal[1]
    tenantId: UUID
    occurredAt: AwareDatetime
    correlationId: UUID
    data: Data
