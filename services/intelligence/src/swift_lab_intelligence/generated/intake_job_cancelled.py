# Code generated from contracts/ by contracts/generator. DO NOT EDIT.

from __future__ import annotations

from typing import Literal
from uuid import UUID

from pydantic import AwareDatetime, BaseModel, ConfigDict


class Data(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    jobId: UUID


class IntakeJobCancelled(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: UUID
    type: Literal["intake.job.cancelled"]
    schemaVersion: Literal[1]
    tenantId: UUID
    occurredAt: AwareDatetime
    correlationId: UUID
    data: Data
