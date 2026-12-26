# Code generated from contracts/ by contracts/generator. DO NOT EDIT.

from __future__ import annotations

from typing import Annotated, Literal
from uuid import UUID

from pydantic import AwareDatetime, BaseModel, ConfigDict, Field


class Data(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    eventId: UUID
    action: Annotated[str, Field(min_length=1)]
    subjectType: Literal[
        "record",
        "run",
        "task",
        "approval",
        "comment",
        "attachment",
        "case",
        "agent",
        "intake",
        "draft",
        "version",
        "process",
        "kpi",
        "user",
        "person",
        "session",
        "tenant",
        "export",
    ]
    subjectId: UUID
    processId: UUID | None = None
    blueprintVersionId: UUID | None = None
    recordId: UUID | None = None
    runId: UUID | None = None
    stepKey: Annotated[str | None, Field(min_length=1)] = None
    stepVisit: Annotated[int | None, Field(ge=0)] = None
    actorType: Literal["person", "agent", "system", "operator"]
    actorId: UUID | None = None
    roleKey: Annotated[str | None, Field(min_length=1)] = None
    fromState: Annotated[str | None, Field(min_length=1)] = None
    toState: Annotated[str | None, Field(min_length=1)] = None
    startedAt: AwareDatetime | None = None
    endedAt: AwareDatetime | None = None
    outcome: Annotated[str | None, Field(min_length=1)] = None
    departmentId: UUID | None = None
    branchId: UUID | None = None
    organisationId: UUID | None = None
    isTest: bool
    metadata: Annotated[
        dict[str, str | float | bool | list[str]],
        Field(
            description="Only keys allowed for the action. No names, contact details, text, amounts or references."
        ),
    ]


class DomainEvent(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: UUID
    type: Literal[
        "events.domain.record",
        "events.domain.run",
        "events.domain.task",
        "events.domain.approval",
        "events.domain.comment",
        "events.domain.attachment",
        "events.domain.case",
        "events.domain.agent",
        "events.domain.intake",
        "events.domain.draft",
        "events.domain.version",
        "events.domain.process",
        "events.domain.kpi",
        "events.domain.user",
        "events.domain.person",
        "events.domain.session",
        "events.domain.tenant",
        "events.domain.export",
    ]
    schemaVersion: Literal[1]
    tenantId: UUID
    occurredAt: AwareDatetime
    correlationId: UUID
    data: Data
