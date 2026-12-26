# Code generated from contracts/ by contracts/generator. DO NOT EDIT.

from __future__ import annotations

from typing import Annotated, Literal
from uuid import UUID

from pydantic import AwareDatetime, BaseModel, ConfigDict, Field


class Data(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    articleId: UUID
    processId: UUID | None = None
    audience: Literal["staff", "external"]
    status: Literal["draft", "published", "archived"]
    file: Annotated[
        File | None,
        Field(description="A file in object storage. Its key starts with the tenant ID."),
    ] = None


class File(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    bucket: Annotated[str, Field(min_length=1)]
    key: Annotated[str, Field(min_length=1)]
    sha256: Annotated[str, Field(pattern="^[0-9a-f]{64}$")]


class KnowledgeArticleChanged(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: UUID
    type: Literal["knowledge.article.changed"]
    schemaVersion: Literal[1]
    tenantId: UUID
    occurredAt: AwareDatetime
    correlationId: UUID
    data: Data


Data.model_rebuild()
