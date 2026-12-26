# Code generated from contracts/ by contracts/generator. DO NOT EDIT.

from __future__ import annotations

from typing import Annotated, Literal
from uuid import UUID

from pydantic import AwareDatetime, BaseModel, ConfigDict, Field, RootModel


class Agent(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: Id
    name: Name
    origin: Origin | None = None
    goal: Annotated[str, Field(min_length=1)]
    isLead: bool
    tools: list[Tool]
    fallbackRoleId: Id


class AgentTaskNode(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: Id
    name: Name
    origin: Origin | None = None
    type: Literal["agent_task"]
    isIrreversible: Annotated[
        bool | None,
        Field(
            description="The step cannot be undone, such as a delivery. If it has not started, it is held while Finance decides on a cancellation."
        ),
    ] = None
    agentId: Id | None = None
    action: Annotated[str, Field(min_length=1)]
    autonomyLevel: Annotated[int, Field(ge=0, le=3)]
    fallbackRoleId: Id | None = None
    timeLimit: Duration | None = None
    grantedFieldIds: list[Id]
    isPayment: Annotated[
        Literal[False], Field(description="An agent can never work on a payment step.")
    ]
    stateId: Id | None = None


class ApprovalNode(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: Id
    name: Name
    origin: Origin | None = None
    type: Literal["approval"]
    isIrreversible: Annotated[
        bool | None,
        Field(
            description="The step cannot be undone, such as a delivery. If it has not started, it is held while Finance decides on a cancellation."
        ),
    ] = None
    roleId: Id | None = None
    timeLimit: Duration | None = None
    delegateRoleId: Id | None = None
    isPayment: bool | None = None
    stateId: Id | None = None


class Blueprint(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    schemaVersion: Literal["1.0"]
    process: Process
    roles: list[Role]
    states: list[State]
    recordTypes: list[RecordType]
    agents: list[Agent]
    nodes: list[Node]
    transitions: list[Transition]
    rules: list[Rule]
    exceptions: list[ProcessException]
    metrics: list[Metric]
    sources: list[Source]


class Comparison(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    field: Annotated[
        str,
        Field(
            description="A record field, or an output of an earlier step. No other value can be used.",
            pattern="^(record\\.[a-z][a-z0-9_]*|step\\.[a-z][a-z0-9_]*\\.[a-z][a-z0-9_]*)$",
        ),
    ]
    operator: Literal[
        "equals",
        "not_equals",
        "greater_than",
        "at_least",
        "less_than",
        "at_most",
        "is_one_of",
        "is_empty",
        "is_not_empty",
    ]
    value: Value | None = None
    otherField: Annotated[
        str | None,
        Field(
            description="The field to compare with, instead of a fixed value.",
            pattern="^(record\\.[a-z][a-z0-9_]*|step\\.[a-z][a-z0-9_]*\\.[a-z][a-z0-9_]*)$",
        ),
    ] = None


class Condition1(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    all: Annotated[list[Condition], Field(min_length=1)]


class Condition2(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    any: Annotated[list[Condition], Field(min_length=1)]


class Condition(RootModel[Comparison | Condition1 | Condition2]):
    root: Comparison | Condition1 | Condition2


class DecisionNode(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: Id
    name: Name
    origin: Origin | None = None
    type: Literal["decision"]
    stateId: Id | None = None


class Duration(RootModel[str]):
    root: Annotated[
        str,
        Field(
            pattern="^P(\\d+D(T(\\d+H(\\d+M)?(\\d+S)?|\\d+M(\\d+S)?|\\d+S))?|T(\\d+H(\\d+M)?(\\d+S)?|\\d+M(\\d+S)?|\\d+S))$"
        ),
    ]


class EndNode(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: Id
    name: Name
    origin: Origin | None = None
    type: Literal["end"]
    stateId: Id
    outcome: Annotated[str | None, Field(min_length=1)] = None


class Escalation(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    action: Literal["escalate", "open_case"]
    roleId: Id


class FieldModel(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: Id
    name: Name
    origin: Origin | None = None
    type: Literal[
        "text",
        "long_text",
        "number",
        "percent",
        "money",
        "date",
        "date_time",
        "boolean",
        "enum",
        "file",
        "reference",
        "list",
    ]
    isRequired: bool
    options: Annotated[list[Option1] | None, Field(min_length=1)] = None
    currency: Annotated[str | None, Field(pattern="^[A-Z]{3}$")] = None
    refEntity: Literal["Person", "Organisation", "Order", "Case", "Document"] | None = None
    itemFields: Annotated[list[FieldModel] | None, Field(min_length=1)] = None
    min: float | None = None
    max: float | None = None
    helpText: Annotated[str | None, Field(min_length=1)] = None
    isFilterable: bool | None = None
    isClientVisible: bool | None = None
    hiddenFromRoleIds: list[Id] | None = None
    isPayment: Annotated[
        bool | None,
        Field(description="Payment data is never stored in a record or sent to AI."),
    ] = None
    amountKind: Annotated[
        Literal["quote", "invoice"] | None,
        Field(
            description="This field holds the quote or invoice amount. Only a money field can have it."
        ),
    ] = None


class FormField(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    fieldId: Id
    isRequired: bool | None = None
    isReadOnly: bool | None = None


class Id(RootModel[str]):
    root: Annotated[str, Field(pattern="^[a-z][a-z0-9_]{0,63}$")]


class IntakeResult(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    blueprint: Blueprint
    questions: list[Question]


class Loop(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    limit: Annotated[int, Field(ge=1, le=100)]
    onLimit: Escalation


class MappingItem(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    from_: Annotated[Id, Field(alias="from")]
    to: Id


class Mapping(RootModel[list[MappingItem]]):
    root: list[MappingItem]


class Metric(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: Id
    name: Name
    origin: Origin | None = None
    unit: Literal["duration", "percent", "count"]
    fromNodeId: Id
    toNodeId: Id | None = None
    target: Duration | float | None = None
    lowerIsBetter: bool


class Money(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    amountKobo: int
    currency: Annotated[str, Field(pattern="^[A-Z]{3}$")]


class Name(RootModel[str]):
    root: Annotated[str, Field(max_length=200, min_length=1)]


class OpenCase(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    action: Literal["open_case"]
    roleId: Id


class Option(RootModel[str]):
    root: Annotated[str, Field(min_length=1)]


class Option1(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: Id
    name: Name


class Origin(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    source: SourceAnchor | None = None
    confidence: Annotated[float | None, Field(ge=0.0, le=1.0)] = None
    isSuggestion: Annotated[bool, Field(description="True when it is not in the SOP.")]
    isUnresolved: bool | None = None


class ParallelJoinNode(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: Id
    name: Name
    origin: Origin | None = None
    type: Literal["parallel_join"]
    splitNodeId: Id
    mode: Literal["all", "any", "count"]
    count: Annotated[int | None, Field(ge=1)] = None
    stateId: Id | None = None


class ParallelSplitNode(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: Id
    name: Name
    origin: Origin | None = None
    type: Literal["parallel_split"]
    stateId: Id | None = None


class Process(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: Id
    name: Name
    department: Name
    cancellationEscalationRoleId: Annotated[
        Id | None,
        Field(
            description="Role told when Finance has not decided on a cancellation within 24 business hours. Needed when the process has a payment step."
        ),
    ] = None
    cancellationFinalEscalationRoleId: Annotated[
        Id | None,
        Field(
            description="Role told when Finance has not decided within 48 business hours. Needed when the process has a payment step."
        ),
    ] = None


class ProcessException(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: Id
    name: Name
    origin: Origin | None = None
    nodeId: Id
    after: Duration
    onLate: Escalation


class Question(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    elementId: Annotated[str, Field(min_length=1)]
    question: Annotated[str, Field(min_length=1)]
    gapKind: Literal[
        "missing_approver",
        "missing_exception",
        "missing_end",
        "missing_time_limit",
        "conflict",
    ]
    answerType: Literal["role", "step", "duration", "choice", "yes_no"]
    options: Annotated[list[Option] | None, Field(min_length=2)] = None
    impactRank: Annotated[int, Field(ge=1)]
    sourceAnchor: SourceAnchor | None = None


class RecordType(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: Id
    name: Name
    origin: Origin | None = None
    graphEntity: Literal["Person", "Organisation", "Order", "Case", "Document"] | None = None
    fields: list[FieldModel]


class Role(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: Id
    name: Name
    origin: Origin | None = None
    isExternal: bool
    canSeeAmounts: Annotated[
        bool | None,
        Field(
            description="People with this role see business amounts and the payment status. Missing means no."
        ),
    ] = None


class Rule(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: Id
    name: Name
    origin: Origin | None = None
    type: Literal["segregation"]
    nodeIds: Annotated[
        list[Id],
        Field(
            description="No person may act on more than one of these steps for the same record.",
            min_length=2,
        ),
    ]


class Schedule(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    rule: Annotated[str, Field(min_length=1)]
    timeZone: Annotated[str, Field(min_length=1)]


class Source(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    documentId: UUID
    name: Annotated[str, Field(min_length=1)]
    uploadedAt: AwareDatetime


class SourceAnchor(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    documentId: UUID
    page: Annotated[int | None, Field(ge=1)] = None
    firstBlock: Annotated[int, Field(ge=0)]
    lastBlock: Annotated[int, Field(ge=0)]
    label: Annotated[str | None, Field(min_length=1)] = None


class StartNode(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: Id
    name: Name
    origin: Origin | None = None
    type: Literal["start"]
    triggers: Annotated[list[Trigger], Field(min_length=1)]
    form: list[FormField] | None = None
    stateId: Id | None = None


class State(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: Id
    name: Name
    isClientVisible: bool


class SubprocessNode(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: Id
    name: Name
    origin: Origin | None = None
    type: Literal["subprocess"]
    isIrreversible: Annotated[
        bool | None,
        Field(
            description="The step cannot be undone, such as a delivery. If it has not started, it is held while Finance decides on a cancellation."
        ),
    ] = None
    processKey: Id
    inputMapping: Mapping
    outputMapping: Mapping
    stateId: Id | None = None


class TaskNode(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: Id
    name: Name
    origin: Origin | None = None
    type: Literal["task"]
    isIrreversible: Annotated[
        bool | None,
        Field(
            description="The step cannot be undone, such as a delivery. If it has not started, it is held while Finance decides on a cancellation."
        ),
    ] = None
    roleId: Id | None = None
    form: list[FormField]
    timeLimit: Duration | None = None
    isPayment: bool | None = None
    stateId: Id | None = None


class Tool(RootModel[str]):
    root: Annotated[str, Field(min_length=1)]


class Transition(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: Id
    fromNodeId: Id
    toNodeId: Id
    condition: Condition | None = None
    approvalResult: Literal["approved", "rejected"] | None = None
    isDefault: bool | None = None
    label: Name | None = None
    onTaken: OpenCase | None = None
    loop: Loop | None = None
    origin: Origin | None = None


class Trigger(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    type: Literal["form", "portal_form", "email", "api", "schedule"]
    schedule: Schedule | None = None


class Value1(RootModel[list[str]]):
    root: Annotated[list[str], Field(min_length=1)]


class Value(RootModel[str | float | bool | Money | Value1]):
    root: str | float | bool | Money | Value1


class WaitNode1(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: Id
    name: Name
    origin: Origin | None = None
    type: Literal["wait"]
    duration: Duration
    dateFieldId: Id | None = None
    eventName: Annotated[str | None, Field(min_length=1)] = None
    stateId: Id | None = None


class WaitNode2(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: Id
    name: Name
    origin: Origin | None = None
    type: Literal["wait"]
    duration: Duration | None = None
    dateFieldId: Id
    eventName: Annotated[str | None, Field(min_length=1)] = None
    stateId: Id | None = None


class WaitNode3(BaseModel):
    model_config = ConfigDict(
        extra="forbid",
    )
    id: Id
    name: Name
    origin: Origin | None = None
    type: Literal["wait"]
    duration: Duration | None = None
    dateFieldId: Id | None = None
    eventName: Annotated[str, Field(min_length=1)]
    stateId: Id | None = None


class WaitNode(RootModel[WaitNode1 | WaitNode2 | WaitNode3]):
    root: WaitNode1 | WaitNode2 | WaitNode3


class Node(
    RootModel[
        StartNode
        | TaskNode
        | ApprovalNode
        | AgentTaskNode
        | DecisionNode
        | ParallelSplitNode
        | ParallelJoinNode
        | WaitNode
        | SubprocessNode
        | EndNode
    ]
):
    root: Annotated[
        StartNode
        | TaskNode
        | ApprovalNode
        | AgentTaskNode
        | DecisionNode
        | ParallelSplitNode
        | ParallelJoinNode
        | WaitNode
        | SubprocessNode
        | EndNode,
        Field(
            description="A step. When the record reaches it and it starts, the record takes the state in stateId. Without stateId the state stays as it is."
        ),
    ]


Agent.model_rebuild()
AgentTaskNode.model_rebuild()
ApprovalNode.model_rebuild()
Blueprint.model_rebuild()
Comparison.model_rebuild()
Condition1.model_rebuild()
Condition2.model_rebuild()
Condition.model_rebuild()
DecisionNode.model_rebuild()
EndNode.model_rebuild()
Escalation.model_rebuild()
FieldModel.model_rebuild()
FormField.model_rebuild()
IntakeResult.model_rebuild()
Metric.model_rebuild()
Origin.model_rebuild()
ParallelJoinNode.model_rebuild()
ParallelSplitNode.model_rebuild()
ProcessException.model_rebuild()
Question.model_rebuild()
RecordType.model_rebuild()
Role.model_rebuild()
Rule.model_rebuild()
StartNode.model_rebuild()
Transition.model_rebuild()
