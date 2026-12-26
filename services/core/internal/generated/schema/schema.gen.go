// Code generated from contracts/ by contracts/generator. DO NOT EDIT.

package schema

import "time"

// The envelope of every queue message. See docs/API.md section 19.
type MessageEnvelope struct {
	CorrelationID string                 `json:"correlationId"`
	Data          map[string]interface{} `json:"data"`
	ID            string                 `json:"id"`
	OccurredAt    time.Time              `json:"occurredAt"`
	SchemaVersion int64                  `json:"schemaVersion"`
	TenantID      string                 `json:"tenantId"`
	Type          string                 `json:"type"`
}

// The file that intake.job.completed refers to.
type IntakeResult struct {
	Blueprint Blueprint  `json:"blueprint"`
	Questions []Question `json:"questions"`
}

// Blueprint schema 1.0. It checks structure only, so an unfinished draft can be saved. The
// rules in PRD section 5.5, such as one start and a default path, are checked by the core
// before approval.
type Blueprint struct {
	Agents        []AgentElement      `json:"agents"`
	Exceptions    []ExceptionElement  `json:"exceptions"`
	Metrics       []MetricElement     `json:"metrics"`
	Nodes         []NodeElement       `json:"nodes"`
	Process       ProcessClass        `json:"process"`
	RecordTypes   []RecordTypeElement `json:"recordTypes"`
	Roles         []RoleElement       `json:"roles"`
	Rules         []RuleElement       `json:"rules"`
	SchemaVersion SchemaVersion       `json:"schemaVersion"`
	Sources       []BlueprintSource   `json:"sources"`
	States        []StateElement      `json:"states"`
	Transitions   []TransitionElement `json:"transitions"`
}

type AgentElement struct {
	FallbackRoleID string   `json:"fallbackRoleId"`
	Goal           string   `json:"goal"`
	ID             string   `json:"id"`
	IsLead         bool     `json:"isLead"`
	Name           string   `json:"name"`
	Origin         *Origin  `json:"origin,omitempty"`
	Tools          []string `json:"tools"`
}

// Where the element came from. Missing for elements a person added.
type Origin struct {
	Confidence *float64 `json:"confidence,omitempty"`
	// True when it is not in the SOP.
	IsSuggestion bool               `json:"isSuggestion"`
	IsUnresolved *bool              `json:"isUnresolved,omitempty"`
	Source       *SourceAnchorClass `json:"source,omitempty"`
}

type SourceAnchorClass struct {
	DocumentID string  `json:"documentId"`
	FirstBlock int64   `json:"firstBlock"`
	Label      *string `json:"label,omitempty"`
	LastBlock  int64   `json:"lastBlock"`
	Page       *int64  `json:"page,omitempty"`
}

// What happens when a step is still open after a time. The step stays open.
type ExceptionElement struct {
	After  string  `json:"after"`
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	NodeID string  `json:"nodeId"`
	OnLate OnLate  `json:"onLate"`
	Origin *Origin `json:"origin,omitempty"`
}

// Tells the role, or opens a case for it.
type OnLate struct {
	Action OnLateAction `json:"action"`
	RoleID string       `json:"roleId"`
}

type MetricElement struct {
	FromNodeID    string  `json:"fromNodeId"`
	ID            string  `json:"id"`
	LowerIsBetter bool    `json:"lowerIsBetter"`
	Name          string  `json:"name"`
	Origin        *Origin `json:"origin,omitempty"`
	Target        *Target `json:"target"`
	ToNodeID      *string `json:"toNodeId,omitempty"`
	Unit          Unit    `json:"unit"`
}

// A step. When the record reaches it and it starts, the record takes the state in stateId.
// Without stateId the state stays as it is.
type NodeElement struct {
	Form     []FormElement    `json:"form,omitempty"`
	ID       string           `json:"id"`
	Name     string           `json:"name"`
	Origin   *Origin          `json:"origin,omitempty"`
	StateID  *string          `json:"stateId,omitempty"`
	Triggers []TriggerElement `json:"triggers,omitempty"`
	Type     NodeType         `json:"type"`
	// The step cannot be undone, such as a delivery. If it has not started, it is held while
	// Finance decides on a cancellation.
	IsIrreversible *bool `json:"isIrreversible,omitempty"`
	// An agent can never work on a payment step.
	IsPayment       *bool                 `json:"isPayment,omitempty"`
	RoleID          *string               `json:"roleId,omitempty"`
	TimeLimit       *string               `json:"timeLimit,omitempty"`
	DelegateRoleID  *string               `json:"delegateRoleId,omitempty"`
	Action          *string               `json:"action,omitempty"`
	AgentID         *string               `json:"agentId,omitempty"`
	AutonomyLevel   *int64                `json:"autonomyLevel,omitempty"`
	FallbackRoleID  *string               `json:"fallbackRoleId,omitempty"`
	GrantedFieldIDS []string              `json:"grantedFieldIds,omitempty"`
	Count           *int64                `json:"count,omitempty"`
	Mode            *Mode                 `json:"mode,omitempty"`
	SplitNodeID     *string               `json:"splitNodeId,omitempty"`
	DateFieldID     *string               `json:"dateFieldId,omitempty"`
	Duration        *string               `json:"duration,omitempty"`
	EventName       *string               `json:"eventName,omitempty"`
	InputMapping    []InputMappingElement `json:"inputMapping,omitempty"`
	OutputMapping   []InputMappingElement `json:"outputMapping,omitempty"`
	ProcessKey      *string               `json:"processKey,omitempty"`
	Outcome         *string               `json:"outcome,omitempty"`
}

type FormElement struct {
	FieldID    string `json:"fieldId"`
	IsReadOnly *bool  `json:"isReadOnly,omitempty"`
	IsRequired *bool  `json:"isRequired,omitempty"`
}

type InputMappingElement struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type TriggerElement struct {
	Schedule *ScheduleClass `json:"schedule,omitempty"`
	Type     TriggerType    `json:"type"`
}

type ScheduleClass struct {
	Rule     string `json:"rule"`
	TimeZone string `json:"timeZone"`
}

type ProcessClass struct {
	// Role told when Finance has not decided on a cancellation within 24 business hours. Needed
	// when the process has a payment step.
	CancellationEscalationRoleID *string `json:"cancellationEscalationRoleId,omitempty"`
	// Role told when Finance has not decided within 48 business hours. Needed when the process
	// has a payment step.
	CancellationFinalEscalationRoleID *string `json:"cancellationFinalEscalationRoleId,omitempty"`
	Department                        string  `json:"department"`
	ID                                string  `json:"id"`
	Name                              string  `json:"name"`
}

type RecordTypeElement struct {
	Fields      []FieldElement `json:"fields"`
	GraphEntity *Entity        `json:"graphEntity,omitempty"`
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Origin      *Origin        `json:"origin,omitempty"`
}

type FieldElement struct {
	// This field holds the quote or invoice amount. Only a money field can have it.
	AmountKind        *AmountKind `json:"amountKind,omitempty"`
	Currency          *string     `json:"currency,omitempty"`
	HelpText          *string     `json:"helpText,omitempty"`
	HiddenFromRoleIDS []string    `json:"hiddenFromRoleIds,omitempty"`
	ID                string      `json:"id"`
	IsClientVisible   *bool       `json:"isClientVisible,omitempty"`
	IsFilterable      *bool       `json:"isFilterable,omitempty"`
	// Payment data is never stored in a record or sent to AI.
	IsPayment  *bool          `json:"isPayment,omitempty"`
	IsRequired bool           `json:"isRequired"`
	ItemFields []FieldElement `json:"itemFields,omitempty"`
	Max        *float64       `json:"max,omitempty"`
	Min        *float64       `json:"min,omitempty"`
	Name       string         `json:"name"`
	Options    []Option       `json:"options,omitempty"`
	Origin     *Origin        `json:"origin,omitempty"`
	RefEntity  *Entity        `json:"refEntity,omitempty"`
	Type       FieldType      `json:"type"`
}

type Option struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type RoleElement struct {
	// People with this role see business amounts and the payment status. Missing means no.
	CanSeeAmounts *bool   `json:"canSeeAmounts,omitempty"`
	ID            string  `json:"id"`
	IsExternal    bool    `json:"isExternal"`
	Name          string  `json:"name"`
	Origin        *Origin `json:"origin,omitempty"`
}

type RuleElement struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// No person may act on more than one of these steps for the same record.
	NodeIDS []string `json:"nodeIds"`
	Origin  *Origin  `json:"origin,omitempty"`
	Type    RuleType `json:"type"`
}

type BlueprintSource struct {
	DocumentID string    `json:"documentId"`
	Name       string    `json:"name"`
	UploadedAt time.Time `json:"uploadedAt"`
}

type StateElement struct {
	ID              string `json:"id"`
	IsClientVisible bool   `json:"isClientVisible"`
	Name            string `json:"name"`
}

// A path between two steps. Only a path that leaves a decision may have onTaken.
type TransitionElement struct {
	ApprovalResult *ApprovalResult `json:"approvalResult,omitempty"`
	Condition      *Condition      `json:"condition,omitempty"`
	FromNodeID     string          `json:"fromNodeId"`
	ID             string          `json:"id"`
	IsDefault      *bool           `json:"isDefault,omitempty"`
	Label          *string         `json:"label,omitempty"`
	Loop           *Loop           `json:"loop,omitempty"`
	OnTaken        *OnTaken        `json:"onTaken,omitempty"`
	Origin         *Origin         `json:"origin,omitempty"`
	ToNodeID       string          `json:"toNodeId"`
}

// Compares a field with a fixed value or with another field. The core checks that both
// sides have the same type. Money is compared in whole kobo and in the same currency.
type Condition struct {
	// A record field, or an output of an earlier step. No other value can be used.
	Field    *string       `json:"field,omitempty"`
	Operator *OperatorEnum `json:"operator,omitempty"`
	// The field to compare with, instead of a fixed value.
	OtherField *string     `json:"otherField,omitempty"`
	Value      *Value      `json:"value"`
	All        []Condition `json:"all,omitempty"`
	Any        []Condition `json:"any,omitempty"`
}

// Whole kobo, never naira. 5 million naira is 500000000.
type ValueClass struct {
	AmountKobo int64  `json:"amountKobo"`
	Currency   string `json:"currency"`
}

type Loop struct {
	Limit   int64  `json:"limit"`
	OnLimit OnLate `json:"onLimit"`
}

// Opens a case for the role. The record moves on along this path when the case is resolved.
type OnTaken struct {
	Action OnTakenAction `json:"action"`
	RoleID string        `json:"roleId"`
}

type Question struct {
	AnswerType   AnswerType         `json:"answerType"`
	ElementID    string             `json:"elementId"`
	GapKind      GapKind            `json:"gapKind"`
	ImpactRank   int64              `json:"impactRank"`
	Options      []string           `json:"options,omitempty"`
	Question     string             `json:"question"`
	SourceAnchor *SourceAnchorClass `json:"sourceAnchor,omitempty"`
}

type AgentTaskCompleted struct {
	CorrelationID string                 `json:"correlationId"`
	Data          AgentTaskCompletedData `json:"data"`
	ID            string                 `json:"id"`
	OccurredAt    time.Time              `json:"occurredAt"`
	SchemaVersion int64                  `json:"schemaVersion"`
	TenantID      string                 `json:"tenantId"`
	Type          AgentTaskCompletedType `json:"type"`
}

type AgentTaskCompletedData struct {
	ActionID         string                 `json:"actionId"`
	Confidence       *float64               `json:"confidence,omitempty"`
	ErrorCode        *string                `json:"errorCode,omitempty"`
	Output           map[string]interface{} `json:"output,omitempty"`
	ReasoningSummary *string                `json:"reasoningSummary,omitempty"`
	Sources          []DataSource           `json:"sources"`
	Status           PurpleStatus           `json:"status"`
}

type DataSource struct {
	Anchor *Anchor `json:"anchor,omitempty"`
	Quote  string  `json:"quote"`
	Title  string  `json:"title"`
}

type Anchor struct {
	DocumentID string `json:"documentId"`
	FirstBlock int64  `json:"firstBlock"`
	LastBlock  int64  `json:"lastBlock"`
	Page       *int64 `json:"page,omitempty"`
}

type AgentTaskRequested struct {
	CorrelationID string                 `json:"correlationId"`
	Data          AgentTaskRequestedData `json:"data"`
	ID            string                 `json:"id"`
	OccurredAt    time.Time              `json:"occurredAt"`
	SchemaVersion int64                  `json:"schemaVersion"`
	TenantID      string                 `json:"tenantId"`
	Type          AgentTaskRequestedType `json:"type"`
}

type AgentTaskRequestedData struct {
	Action        string        `json:"action"`
	ActionID      string        `json:"actionId"`
	AgentKey      string        `json:"agentKey"`
	AutonomyLevel int64         `json:"autonomyLevel"`
	ExpiresAt     time.Time     `json:"expiresAt"`
	Files         []FileElement `json:"files"`
	Goal          string        `json:"goal"`
	// Only what the action was granted. Never contains payment data.
	Input        map[string]interface{} `json:"input"`
	OutputSchema OutputSchema           `json:"outputSchema"`
	SearchScope  SearchScope            `json:"searchScope"`
}

// A file in object storage. Its key starts with the tenant ID.
type FileElement struct {
	Bucket string `json:"bucket"`
	Key    string `json:"key"`
	Sha256 string `json:"sha256"`
}

type OutputSchema struct {
	Name    string `json:"name"`
	Version int64  `json:"version"`
}

type SearchScope struct {
	Audience   Audience `json:"audience"`
	ProcessIDS []string `json:"processIds"`
}

// One subject per kind of item. Payment events have their own contract. See docs/API.md
// section 24.
type DomainEvent struct {
	CorrelationID string          `json:"correlationId"`
	Data          DomainEventData `json:"data"`
	ID            string          `json:"id"`
	OccurredAt    time.Time       `json:"occurredAt"`
	SchemaVersion int64           `json:"schemaVersion"`
	TenantID      string          `json:"tenantId"`
	Type          DomainEventType `json:"type"`
}

type DomainEventData struct {
	Action             string     `json:"action"`
	ActorID            *string    `json:"actorId,omitempty"`
	ActorType          ActorType  `json:"actorType"`
	BlueprintVersionID *string    `json:"blueprintVersionId,omitempty"`
	BranchID           *string    `json:"branchId,omitempty"`
	DepartmentID       *string    `json:"departmentId,omitempty"`
	EndedAt            *time.Time `json:"endedAt,omitempty"`
	EventID            string     `json:"eventId"`
	FromState          *string    `json:"fromState,omitempty"`
	IsTest             bool       `json:"isTest"`
	// Only keys allowed for the action. No names, contact details, text, amounts or references.
	Metadata       map[string]*Metadatum `json:"metadata"`
	OrganisationID *string               `json:"organisationId,omitempty"`
	Outcome        *string               `json:"outcome,omitempty"`
	ProcessID      *string               `json:"processId,omitempty"`
	RecordID       *string               `json:"recordId,omitempty"`
	RoleKey        *string               `json:"roleKey,omitempty"`
	RunID          *string               `json:"runId,omitempty"`
	StartedAt      *time.Time            `json:"startedAt,omitempty"`
	StepKey        *string               `json:"stepKey,omitempty"`
	StepVisit      *int64                `json:"stepVisit,omitempty"`
	SubjectID      string                `json:"subjectId"`
	SubjectType    PurpleSubjectType     `json:"subjectType"`
	ToState        *string               `json:"toState,omitempty"`
}

// Core only. Says that a status changed or was confirmed, never an amount or a reference.
type PaymentEvent struct {
	CorrelationID string           `json:"correlationId"`
	Data          PaymentEventData `json:"data"`
	ID            string           `json:"id"`
	OccurredAt    time.Time        `json:"occurredAt"`
	SchemaVersion int64            `json:"schemaVersion"`
	TenantID      string           `json:"tenantId"`
	Type          PaymentEventType `json:"type"`
}

type PaymentEventData struct {
	Action             DataAction        `json:"action"`
	ActorID            *string           `json:"actorId,omitempty"`
	ActorType          ActorType         `json:"actorType"`
	BlueprintVersionID *string           `json:"blueprintVersionId,omitempty"`
	BranchID           *string           `json:"branchId,omitempty"`
	DepartmentID       *string           `json:"departmentId,omitempty"`
	EndedAt            *time.Time        `json:"endedAt,omitempty"`
	EventID            string            `json:"eventId"`
	FromState          *string           `json:"fromState,omitempty"`
	IsTest             bool              `json:"isTest"`
	Metadata           Metadata          `json:"metadata"`
	OrganisationID     *string           `json:"organisationId,omitempty"`
	Outcome            *string           `json:"outcome,omitempty"`
	ProcessID          *string           `json:"processId,omitempty"`
	RecordID           *string           `json:"recordId,omitempty"`
	RoleKey            *string           `json:"roleKey,omitempty"`
	RunID              *string           `json:"runId,omitempty"`
	StartedAt          *time.Time        `json:"startedAt,omitempty"`
	StepKey            *string           `json:"stepKey,omitempty"`
	StepVisit          *int64            `json:"stepVisit,omitempty"`
	SubjectID          string            `json:"subjectId"`
	SubjectType        FluffySubjectType `json:"subjectType"`
	ToState            *string           `json:"toState,omitempty"`
}

type Metadata struct {
	Method *Method `json:"method,omitempty"`
}

type IntakeJobCancelled struct {
	CorrelationID string                 `json:"correlationId"`
	Data          IntakeJobCancelledData `json:"data"`
	ID            string                 `json:"id"`
	OccurredAt    time.Time              `json:"occurredAt"`
	SchemaVersion int64                  `json:"schemaVersion"`
	TenantID      string                 `json:"tenantId"`
	Type          IntakeJobCancelledType `json:"type"`
}

type IntakeJobCancelledData struct {
	JobID string `json:"jobId"`
}

type IntakeJobCompleted struct {
	CorrelationID string                 `json:"correlationId"`
	Data          IntakeJobCompletedData `json:"data"`
	ID            string                 `json:"id"`
	OccurredAt    time.Time              `json:"occurredAt"`
	SchemaVersion int64                  `json:"schemaVersion"`
	TenantID      string                 `json:"tenantId"`
	Type          IntakeJobCompletedType `json:"type"`
}

type IntakeJobCompletedData struct {
	JobID string `json:"jobId"`
	// A file that follows intake-result.json.
	Result   Result      `json:"result"`
	Sequence int64       `json:"sequence"`
	State    PurpleState `json:"state"`
}

// A file that follows intake-result.json.
type Result struct {
	Bucket string `json:"bucket"`
	Key    string `json:"key"`
	Sha256 string `json:"sha256"`
}

type IntakeJobProgress struct {
	CorrelationID string                `json:"correlationId"`
	Data          IntakeJobProgressData `json:"data"`
	ID            string                `json:"id"`
	OccurredAt    time.Time             `json:"occurredAt"`
	SchemaVersion int64                 `json:"schemaVersion"`
	TenantID      string                `json:"tenantId"`
	Type          IntakeJobProgressType `json:"type"`
}

type IntakeJobProgressData struct {
	ErrorCode     *string     `json:"errorCode,omitempty"`
	JobID         string      `json:"jobId"`
	SectionsDone  int64       `json:"sectionsDone"`
	SectionsTotal int64       `json:"sectionsTotal"`
	Sequence      int64       `json:"sequence"`
	State         FluffyState `json:"state"`
}

type IntakeJobRequested struct {
	CorrelationID string                 `json:"correlationId"`
	Data          IntakeJobRequestedData `json:"data"`
	ID            string                 `json:"id"`
	OccurredAt    time.Time              `json:"occurredAt"`
	SchemaVersion int64                  `json:"schemaVersion"`
	TenantID      string                 `json:"tenantId"`
	Type          IntakeJobRequestedType `json:"type"`
}

type IntakeJobRequestedData struct {
	ContentType ContentType `json:"contentType"`
	// A file in object storage. Its key starts with the tenant ID.
	File          PurpleFile `json:"file"`
	JobID         string     `json:"jobId"`
	ProcessID     string     `json:"processId"`
	SopDocumentID string     `json:"sopDocumentId"`
}

// A file in object storage. Its key starts with the tenant ID.
type PurpleFile struct {
	Bucket string `json:"bucket"`
	Key    string `json:"key"`
	Sha256 string `json:"sha256"`
}

type IntakeSubJobRequestedAgain struct {
	CorrelationID string                         `json:"correlationId"`
	Data          IntakeSubJobRequestedAgainData `json:"data"`
	ID            string                         `json:"id"`
	OccurredAt    time.Time                      `json:"occurredAt"`
	SchemaVersion int64                          `json:"schemaVersion"`
	TenantID      string                         `json:"tenantId"`
	Type          IntakeSubJobRequestedAgainType `json:"type"`
}

type IntakeSubJobRequestedAgainData struct {
	JobID    string `json:"jobId"`
	SubJobID string `json:"subJobId"`
}

type KnowledgeArticleChanged struct {
	CorrelationID string                      `json:"correlationId"`
	Data          KnowledgeArticleChangedData `json:"data"`
	ID            string                      `json:"id"`
	OccurredAt    time.Time                   `json:"occurredAt"`
	SchemaVersion int64                       `json:"schemaVersion"`
	TenantID      string                      `json:"tenantId"`
	Type          KnowledgeArticleChangedType `json:"type"`
}

type KnowledgeArticleChangedData struct {
	ArticleID string   `json:"articleId"`
	Audience  Audience `json:"audience"`
	// A file in object storage. Its key starts with the tenant ID.
	File      *FluffyFile  `json:"file,omitempty"`
	ProcessID *string      `json:"processId,omitempty"`
	Status    FluffyStatus `json:"status"`
}

// A file in object storage. Its key starts with the tenant ID.
type FluffyFile struct {
	Bucket string `json:"bucket"`
	Key    string `json:"key"`
	Sha256 string `json:"sha256"`
}

type BrowserUpdate struct {
	CorrelationID string            `json:"correlationId"`
	Data          BrowserUpdateData `json:"data"`
	ID            string            `json:"id"`
	OccurredAt    time.Time         `json:"occurredAt"`
	SchemaVersion int64             `json:"schemaVersion"`
	TenantID      string            `json:"tenantId"`
	Type          BrowserUpdateType `json:"type"`
}

type BrowserUpdateData struct {
	Event            Event    `json:"event"`
	RecipientUserIDS []string `json:"recipientUserIds,omitempty"`
	SubjectID        *string  `json:"subjectId,omitempty"`
	SubjectType      *string  `json:"subjectType,omitempty"`
	SessionIDS       []string `json:"sessionIds,omitempty"`
}

// Payments tells the core. Status only, never an amount or a reference.
type PaymentStatusChanged struct {
	CorrelationID string                   `json:"correlationId"`
	Data          PaymentStatusChangedData `json:"data"`
	ID            string                   `json:"id"`
	OccurredAt    time.Time                `json:"occurredAt"`
	SchemaVersion int64                    `json:"schemaVersion"`
	TenantID      string                   `json:"tenantId"`
	Type          PaymentStatusChangedType `json:"type"`
}

type PaymentStatusChangedData struct {
	PaymentRequestID string `json:"paymentRequestId"`
	RecordID         string `json:"recordId"`
	// Rises with each message for the same request.
	Sequence int64           `json:"sequence"`
	Status   TentacledStatus `json:"status"`
}

type OnLateAction string

const (
	Escalate       OnLateAction = "escalate"
	PurpleOpenCase OnLateAction = "open_case"
)

type Unit string

const (
	UnitCount    Unit = "count"
	UnitDuration Unit = "duration"
	UnitPercent  Unit = "percent"
)

type Mode string

const (
	All       Mode = "all"
	Any       Mode = "any"
	ModeCount Mode = "count"
)

type TriggerType string

const (
	API        TriggerType = "api"
	Email      TriggerType = "email"
	Form       TriggerType = "form"
	PortalForm TriggerType = "portal_form"
	Schedule   TriggerType = "schedule"
)

type NodeType string

const (
	AgentTask     NodeType = "agent_task"
	Decision      NodeType = "decision"
	End           NodeType = "end"
	ParallelJoin  NodeType = "parallel_join"
	ParallelSplit NodeType = "parallel_split"
	Start         NodeType = "start"
	Subprocess    NodeType = "subprocess"
	TypeApproval  NodeType = "approval"
	TypeTask      NodeType = "task"
	Wait          NodeType = "wait"
)

// This field holds the quote or invoice amount. Only a money field can have it.
type AmountKind string

const (
	Invoice AmountKind = "invoice"
	Quote   AmountKind = "quote"
)

type Entity string

const (
	Case         Entity = "Case"
	Document     Entity = "Document"
	Order        Entity = "Order"
	Organisation Entity = "Organisation"
	Person       Entity = "Person"
)

type FieldType string

const (
	Boolean     FieldType = "boolean"
	Date        FieldType = "date"
	DateTime    FieldType = "date_time"
	Enum        FieldType = "enum"
	File        FieldType = "file"
	List        FieldType = "list"
	LongText    FieldType = "long_text"
	Money       FieldType = "money"
	Number      FieldType = "number"
	Reference   FieldType = "reference"
	Text        FieldType = "text"
	TypePercent FieldType = "percent"
)

type RuleType string

const (
	Segregation RuleType = "segregation"
)

type SchemaVersion string

const (
	The10 SchemaVersion = "1.0"
)

type ApprovalResult string

const (
	Approved ApprovalResult = "approved"
	Rejected ApprovalResult = "rejected"
)

type OperatorEnum string

const (
	AtLeast     OperatorEnum = "at_least"
	AtMost      OperatorEnum = "at_most"
	Equals      OperatorEnum = "equals"
	GreaterThan OperatorEnum = "greater_than"
	IsEmpty     OperatorEnum = "is_empty"
	IsNotEmpty  OperatorEnum = "is_not_empty"
	IsOneOf     OperatorEnum = "is_one_of"
	LessThan    OperatorEnum = "less_than"
	NotEquals   OperatorEnum = "not_equals"
)

type OnTakenAction string

const (
	FluffyOpenCase OnTakenAction = "open_case"
)

type AnswerType string

const (
	AnswerTypeDuration AnswerType = "duration"
	Choice             AnswerType = "choice"
	Role               AnswerType = "role"
	Step               AnswerType = "step"
	YesNo              AnswerType = "yes_no"
)

type GapKind string

const (
	Conflict         GapKind = "conflict"
	MissingApprover  GapKind = "missing_approver"
	MissingEnd       GapKind = "missing_end"
	MissingException GapKind = "missing_exception"
	MissingTimeLimit GapKind = "missing_time_limit"
)

type PurpleStatus string

const (
	PurpleFailed PurpleStatus = "failed"
	Succeeded    PurpleStatus = "succeeded"
)

type AgentTaskCompletedType string

const (
	TypeAgentTaskCompleted AgentTaskCompletedType = "agent.task.completed"
)

type Audience string

const (
	External Audience = "external"
	Staff    Audience = "staff"
)

type AgentTaskRequestedType string

const (
	TypeAgentTaskRequested AgentTaskRequestedType = "agent.task.requested"
)

type ActorType string

const (
	ActorTypeAgent  ActorType = "agent"
	ActorTypePerson ActorType = "person"
	Operator        ActorType = "operator"
	System          ActorType = "system"
)

type PurpleSubjectType string

const (
	Attachment          PurpleSubjectType = "attachment"
	Comment             PurpleSubjectType = "comment"
	Export              PurpleSubjectType = "export"
	Intake              PurpleSubjectType = "intake"
	Kpi                 PurpleSubjectType = "kpi"
	Process             PurpleSubjectType = "process"
	Record              PurpleSubjectType = "record"
	Run                 PurpleSubjectType = "run"
	Session             PurpleSubjectType = "session"
	SubjectTypeAgent    PurpleSubjectType = "agent"
	SubjectTypeApproval PurpleSubjectType = "approval"
	SubjectTypeCase     PurpleSubjectType = "case"
	SubjectTypeDraft    PurpleSubjectType = "draft"
	SubjectTypePerson   PurpleSubjectType = "person"
	SubjectTypeTask     PurpleSubjectType = "task"
	Tenant              PurpleSubjectType = "tenant"
	User                PurpleSubjectType = "user"
	Version             PurpleSubjectType = "version"
)

type DomainEventType string

const (
	EventsDomainAgent      DomainEventType = "events.domain.agent"
	EventsDomainApproval   DomainEventType = "events.domain.approval"
	EventsDomainAttachment DomainEventType = "events.domain.attachment"
	EventsDomainCase       DomainEventType = "events.domain.case"
	EventsDomainComment    DomainEventType = "events.domain.comment"
	EventsDomainDraft      DomainEventType = "events.domain.draft"
	EventsDomainExport     DomainEventType = "events.domain.export"
	EventsDomainIntake     DomainEventType = "events.domain.intake"
	EventsDomainKpi        DomainEventType = "events.domain.kpi"
	EventsDomainPerson     DomainEventType = "events.domain.person"
	EventsDomainProcess    DomainEventType = "events.domain.process"
	EventsDomainRecord     DomainEventType = "events.domain.record"
	EventsDomainRun        DomainEventType = "events.domain.run"
	EventsDomainSession    DomainEventType = "events.domain.session"
	EventsDomainTask       DomainEventType = "events.domain.task"
	EventsDomainTenant     DomainEventType = "events.domain.tenant"
	EventsDomainUser       DomainEventType = "events.domain.user"
	EventsDomainVersion    DomainEventType = "events.domain.version"
)

type DataAction string

const (
	Confirmed             DataAction = "confirmed"
	ManualPaymentRecorded DataAction = "manual_payment_recorded"
	StatusChanged         DataAction = "status_changed"
)

type Method string

const (
	BankTransfer Method = "bank_transfer"
	Cash         Method = "cash"
	Checkout     Method = "checkout"
)

type FluffySubjectType string

const (
	Payment FluffySubjectType = "payment"
)

type PaymentEventType string

const (
	EventsDomainPayment PaymentEventType = "events.domain.payment"
)

type IntakeJobCancelledType string

const (
	TypeIntakeJobCancelled IntakeJobCancelledType = "intake.job.cancelled"
)

type PurpleState string

const (
	PurpleNeedsReview       PurpleState = "needs_review"
	PurpleReadyForReview    PurpleState = "ready_for_review"
	PurpleWaitingForAnswers PurpleState = "waiting_for_answers"
)

type IntakeJobCompletedType string

const (
	TypeIntakeJobCompleted IntakeJobCompletedType = "intake.job.completed"
)

type FluffyState string

const (
	Cancelled               FluffyState = "cancelled"
	Converting              FluffyState = "converting"
	Error                   FluffyState = "error"
	FluffyNeedsReview       FluffyState = "needs_review"
	FluffyReadyForReview    FluffyState = "ready_for_review"
	FluffyWaitingForAnswers FluffyState = "waiting_for_answers"
	Planning                FluffyState = "planning"
	Running                 FluffyState = "running"
)

type IntakeJobProgressType string

const (
	TypeIntakeJobProgress IntakeJobProgressType = "intake.job.progress"
)

type ContentType string

const (
	ApplicationPDF                                                     ContentType = "application/pdf"
	ApplicationVndOpenxmlformatsOfficedocumentWordprocessingmlDocument ContentType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	TextPlain                                                          ContentType = "text/plain"
)

type IntakeJobRequestedType string

const (
	TypeIntakeJobRequested IntakeJobRequestedType = "intake.job.requested"
)

type IntakeSubJobRequestedAgainType string

const (
	IntakeSubjobRequested IntakeSubJobRequestedAgainType = "intake.subjob.requested"
)

type FluffyStatus string

const (
	Archived    FluffyStatus = "archived"
	Published   FluffyStatus = "published"
	StatusDraft FluffyStatus = "draft"
)

type KnowledgeArticleChangedType string

const (
	TypeKnowledgeArticleChanged KnowledgeArticleChangedType = "knowledge.article.changed"
)

type Event string

const (
	DraftUpdated        Event = "draft.updated"
	IntakeJobUpdated    Event = "intake_job.updated"
	NotificationCreated Event = "notification.created"
	RecordUpdated       Event = "record.updated"
	SessionEnded        Event = "session.ended"
	TaskUpdated         Event = "task.updated"
)

type BrowserUpdateType string

const (
	NotifyUser BrowserUpdateType = "notify.user"
)

type TentacledStatus string

const (
	Checking     TentacledStatus = "checking"
	FluffyFailed TentacledStatus = "failed"
	Paid         TentacledStatus = "paid"
	PartPaid     TentacledStatus = "part_paid"
	Reversed     TentacledStatus = "reversed"
)

type PaymentStatusChangedType string

const (
	TypePaymentStatusChanged PaymentStatusChangedType = "payment.status.changed"
)

type Target struct {
	Double *float64
	String *string
}

type Value struct {
	Bool        *bool
	Double      *float64
	String      *string
	StringArray []string
	ValueClass  *ValueClass
}

type Metadatum struct {
	Bool        *bool
	Double      *float64
	String      *string
	StringArray []string
}
