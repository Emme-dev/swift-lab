// Code generated from contracts/ by contracts/generator. DO NOT EDIT.

package schema

import "bytes"
import "errors"
import "time"

import "encoding/json"

func UnmarshalBlueprint(data []byte) (Blueprint, error) {
	var r Blueprint
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *Blueprint) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalMessageEnvelope(data []byte) (MessageEnvelope, error) {
	var r MessageEnvelope
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *MessageEnvelope) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalIntakeResult(data []byte) (IntakeResult, error) {
	var r IntakeResult
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *IntakeResult) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalAgentTaskCompleted(data []byte) (AgentTaskCompleted, error) {
	var r AgentTaskCompleted
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *AgentTaskCompleted) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalAgentTaskRequested(data []byte) (AgentTaskRequested, error) {
	var r AgentTaskRequested
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *AgentTaskRequested) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalDomainEvent(data []byte) (DomainEvent, error) {
	var r DomainEvent
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *DomainEvent) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalPaymentEvent(data []byte) (PaymentEvent, error) {
	var r PaymentEvent
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *PaymentEvent) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalIntakeJobCancelled(data []byte) (IntakeJobCancelled, error) {
	var r IntakeJobCancelled
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *IntakeJobCancelled) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalIntakeJobCompleted(data []byte) (IntakeJobCompleted, error) {
	var r IntakeJobCompleted
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *IntakeJobCompleted) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalIntakeJobProgress(data []byte) (IntakeJobProgress, error) {
	var r IntakeJobProgress
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *IntakeJobProgress) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalIntakeJobRequested(data []byte) (IntakeJobRequested, error) {
	var r IntakeJobRequested
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *IntakeJobRequested) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalIntakeSubJobRequestedAgain(data []byte) (IntakeSubJobRequestedAgain, error) {
	var r IntakeSubJobRequestedAgain
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *IntakeSubJobRequestedAgain) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalKnowledgeArticleChanged(data []byte) (KnowledgeArticleChanged, error) {
	var r KnowledgeArticleChanged
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *KnowledgeArticleChanged) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalBrowserUpdate(data []byte) (BrowserUpdate, error) {
	var r BrowserUpdate
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *BrowserUpdate) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

func UnmarshalPaymentStatusChanged(data []byte) (PaymentStatusChanged, error) {
	var r PaymentStatusChanged
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *PaymentStatusChanged) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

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
	Agents        []Agent            `json:"agents"`
	Exceptions    []ProcessException `json:"exceptions"`
	Metrics       []Metric           `json:"metrics"`
	Nodes         []Node             `json:"nodes"`
	Process       ProcessClass       `json:"process"`
	RecordTypes   []RecordType       `json:"recordTypes"`
	Roles         []RoleElement      `json:"roles"`
	Rules         []Rule             `json:"rules"`
	SchemaVersion SchemaVersion      `json:"schemaVersion"`
	Sources       []BlueprintSource  `json:"sources"`
	States        []StateElement     `json:"states"`
	Transitions   []Transition       `json:"transitions"`
}

type Agent struct {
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
	IsSuggestion bool          `json:"isSuggestion"`
	IsUnresolved *bool         `json:"isUnresolved,omitempty"`
	Source       *SourceAnchor `json:"source,omitempty"`
}

type SourceAnchor struct {
	DocumentID string  `json:"documentId"`
	FirstBlock int64   `json:"firstBlock"`
	Label      *string `json:"label,omitempty"`
	LastBlock  int64   `json:"lastBlock"`
	Page       *int64  `json:"page,omitempty"`
}

// What happens when a step is still open after a time. The step stays open.
type ProcessException struct {
	After  string     `json:"after"`
	ID     string     `json:"id"`
	Name   string     `json:"name"`
	NodeID string     `json:"nodeId"`
	OnLate Escalation `json:"onLate"`
	Origin *Origin    `json:"origin,omitempty"`
}

// Tells the role, or opens a case for it.
type Escalation struct {
	Action OnLateAction `json:"action"`
	RoleID string       `json:"roleId"`
}

type Metric struct {
	FromNodeID    string  `json:"fromNodeId"`
	ID            string  `json:"id"`
	LowerIsBetter bool    `json:"lowerIsBetter"`
	Name          string  `json:"name"`
	Origin        *Origin `json:"origin,omitempty"`
	Target        *Target `json:"target,omitempty"`
	ToNodeID      *string `json:"toNodeId,omitempty"`
	Unit          Unit    `json:"unit"`
}

type StartNode struct {
	Form     *[]FormField  `json:"form,omitempty"`
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	Origin   *Origin       `json:"origin,omitempty"`
	StateID  *string       `json:"stateId,omitempty"`
	Triggers []Trigger     `json:"triggers"`
	Type     StartNodeType `json:"type"`
}

type FormField struct {
	FieldID    string `json:"fieldId"`
	IsReadOnly *bool  `json:"isReadOnly,omitempty"`
	IsRequired *bool  `json:"isRequired,omitempty"`
}

type Trigger struct {
	Schedule *ScheduleClass `json:"schedule,omitempty"`
	Type     TriggerType    `json:"type"`
}

type ScheduleClass struct {
	Rule     string `json:"rule"`
	TimeZone string `json:"timeZone"`
}

type TaskNode struct {
	Form []FormField `json:"form"`
	ID   string      `json:"id"`
	// The step cannot be undone, such as a delivery. If it has not started, it is held while
	// Finance decides on a cancellation.
	IsIrreversible *bool        `json:"isIrreversible,omitempty"`
	IsPayment      *bool        `json:"isPayment,omitempty"`
	Name           string       `json:"name"`
	Origin         *Origin      `json:"origin,omitempty"`
	RoleID         *string      `json:"roleId,omitempty"`
	StateID        *string      `json:"stateId,omitempty"`
	TimeLimit      *string      `json:"timeLimit,omitempty"`
	Type           TaskNodeType `json:"type"`
}

type ApprovalNode struct {
	DelegateRoleID *string `json:"delegateRoleId,omitempty"`
	ID             string  `json:"id"`
	// The step cannot be undone, such as a delivery. If it has not started, it is held while
	// Finance decides on a cancellation.
	IsIrreversible *bool            `json:"isIrreversible,omitempty"`
	IsPayment      *bool            `json:"isPayment,omitempty"`
	Name           string           `json:"name"`
	Origin         *Origin          `json:"origin,omitempty"`
	RoleID         *string          `json:"roleId,omitempty"`
	StateID        *string          `json:"stateId,omitempty"`
	TimeLimit      *string          `json:"timeLimit,omitempty"`
	Type           ApprovalNodeType `json:"type"`
}

type AgentTaskNode struct {
	Action          string   `json:"action"`
	AgentID         *string  `json:"agentId,omitempty"`
	AutonomyLevel   int64    `json:"autonomyLevel"`
	FallbackRoleID  *string  `json:"fallbackRoleId,omitempty"`
	GrantedFieldIDS []string `json:"grantedFieldIds"`
	ID              string   `json:"id"`
	// The step cannot be undone, such as a delivery. If it has not started, it is held while
	// Finance decides on a cancellation.
	IsIrreversible *bool `json:"isIrreversible,omitempty"`
	// An agent can never work on a payment step.
	IsPayment bool              `json:"isPayment"`
	Name      string            `json:"name"`
	Origin    *Origin           `json:"origin,omitempty"`
	StateID   *string           `json:"stateId,omitempty"`
	TimeLimit *string           `json:"timeLimit,omitempty"`
	Type      AgentTaskNodeType `json:"type"`
}

type DecisionNode struct {
	ID      string           `json:"id"`
	Name    string           `json:"name"`
	Origin  *Origin          `json:"origin,omitempty"`
	StateID *string          `json:"stateId,omitempty"`
	Type    DecisionNodeType `json:"type"`
}

type ParallelSplitNode struct {
	ID      string                `json:"id"`
	Name    string                `json:"name"`
	Origin  *Origin               `json:"origin,omitempty"`
	StateID *string               `json:"stateId,omitempty"`
	Type    ParallelSplitNodeType `json:"type"`
}

type ParallelJoinNode struct {
	Count       *int64               `json:"count,omitempty"`
	ID          string               `json:"id"`
	Mode        Mode                 `json:"mode"`
	Name        string               `json:"name"`
	Origin      *Origin              `json:"origin,omitempty"`
	SplitNodeID string               `json:"splitNodeId"`
	StateID     *string              `json:"stateId,omitempty"`
	Type        ParallelJoinNodeType `json:"type"`
}

type WaitNode struct {
	DateFieldID *string      `json:"dateFieldId,omitempty"`
	Duration    *string      `json:"duration,omitempty"`
	EventName   *string      `json:"eventName,omitempty"`
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Origin      *Origin      `json:"origin,omitempty"`
	StateID     *string      `json:"stateId,omitempty"`
	Type        WaitNodeType `json:"type"`
}

type SubprocessNode struct {
	ID           string    `json:"id"`
	InputMapping []Mapping `json:"inputMapping"`
	// The step cannot be undone, such as a delivery. If it has not started, it is held while
	// Finance decides on a cancellation.
	IsIrreversible *bool              `json:"isIrreversible,omitempty"`
	Name           string             `json:"name"`
	Origin         *Origin            `json:"origin,omitempty"`
	OutputMapping  []Mapping          `json:"outputMapping"`
	ProcessKey     string             `json:"processKey"`
	StateID        *string            `json:"stateId,omitempty"`
	Type           SubprocessNodeType `json:"type"`
}

type Mapping struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type EndNode struct {
	ID      string      `json:"id"`
	Name    string      `json:"name"`
	Origin  *Origin     `json:"origin,omitempty"`
	Outcome *string     `json:"outcome,omitempty"`
	StateID string      `json:"stateId"`
	Type    EndNodeType `json:"type"`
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

type RecordType struct {
	Fields      []Field `json:"fields"`
	GraphEntity *Entity `json:"graphEntity,omitempty"`
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Origin      *Origin `json:"origin,omitempty"`
}

type Field struct {
	// This field holds the quote or invoice amount. Only a money field can have it.
	AmountKind        *AmountKind `json:"amountKind,omitempty"`
	Currency          *string     `json:"currency,omitempty"`
	HelpText          *string     `json:"helpText,omitempty"`
	HiddenFromRoleIDS *[]string   `json:"hiddenFromRoleIds,omitempty"`
	ID                string      `json:"id"`
	IsClientVisible   *bool       `json:"isClientVisible,omitempty"`
	IsFilterable      *bool       `json:"isFilterable,omitempty"`
	// Payment data is never stored in a record or sent to AI.
	IsPayment  *bool     `json:"isPayment,omitempty"`
	IsRequired bool      `json:"isRequired"`
	ItemFields *[]Field  `json:"itemFields,omitempty"`
	Max        *float64  `json:"max,omitempty"`
	Min        *float64  `json:"min,omitempty"`
	Name       string    `json:"name"`
	Options    *[]Option `json:"options,omitempty"`
	Origin     *Origin   `json:"origin,omitempty"`
	RefEntity  *Entity   `json:"refEntity,omitempty"`
	Type       FieldType `json:"type"`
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

type Rule struct {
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
type Transition struct {
	ApprovalResult *ApprovalResult `json:"approvalResult,omitempty"`
	Condition      *Condition      `json:"condition,omitempty"`
	FromNodeID     string          `json:"fromNodeId"`
	ID             string          `json:"id"`
	IsDefault      *bool           `json:"isDefault,omitempty"`
	Label          *string         `json:"label,omitempty"`
	Loop           *Loop           `json:"loop,omitempty"`
	OnTaken        *OpenCase       `json:"onTaken,omitempty"`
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
	OtherField *string      `json:"otherField,omitempty"`
	Value      *Value       `json:"value,omitempty"`
	All        *[]Condition `json:"all,omitempty"`
	Any        *[]Condition `json:"any,omitempty"`
}

// Whole kobo, never naira. 5 million naira is 500000000.
type Money struct {
	AmountKobo int64  `json:"amountKobo"`
	Currency   string `json:"currency"`
}

type Loop struct {
	Limit   int64      `json:"limit"`
	OnLimit Escalation `json:"onLimit"`
}

// Opens a case for the role. The record moves on along this path when the case is resolved.
type OpenCase struct {
	Action OnTakenAction `json:"action"`
	RoleID string        `json:"roleId"`
}

type Question struct {
	AnswerType   AnswerType    `json:"answerType"`
	ElementID    string        `json:"elementId"`
	GapKind      GapKind       `json:"gapKind"`
	ImpactRank   int64         `json:"impactRank"`
	Options      *[]string     `json:"options,omitempty"`
	Question     string        `json:"question"`
	SourceAnchor *SourceAnchor `json:"sourceAnchor,omitempty"`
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
	ActionID         string                  `json:"actionId"`
	Confidence       *float64                `json:"confidence,omitempty"`
	ErrorCode        *string                 `json:"errorCode,omitempty"`
	Output           *map[string]interface{} `json:"output,omitempty"`
	ReasoningSummary *string                 `json:"reasoningSummary,omitempty"`
	Sources          []DataSource            `json:"sources"`
	Status           PurpleStatus            `json:"status"`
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
	Metadata       map[string]*Metadatum `json:"metadata,omitempty"`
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
	Event            Event     `json:"event"`
	RecipientUserIDS *[]string `json:"recipientUserIds,omitempty"`
	SubjectID        *string   `json:"subjectId,omitempty"`
	SubjectType      *string   `json:"subjectType,omitempty"`
	SessionIDS       *[]string `json:"sessionIds,omitempty"`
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

type invalidOnLateAction string

func (x invalidOnLateAction) Error() string { return "invalid OnLateAction: " + string(x) }

func (x *OnLateAction) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch OnLateAction(value) {
	case Escalate, PurpleOpenCase:
		*x = OnLateAction(value)
		return nil
	}
	return invalidOnLateAction(value)
}

type Unit string

const (
	UnitDuration Unit = "duration"
	UnitPercent  Unit = "percent"
	UnitCount    Unit = "count"
)

type invalidUnit string

func (x invalidUnit) Error() string { return "invalid Unit: " + string(x) }

func (x *Unit) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch Unit(value) {
	case UnitDuration, UnitPercent, UnitCount:
		*x = Unit(value)
		return nil
	}
	return invalidUnit(value)
}

type TriggerType string

const (
	Form       TriggerType = "form"
	PortalForm TriggerType = "portal_form"
	Email      TriggerType = "email"
	API        TriggerType = "api"
	Schedule   TriggerType = "schedule"
)

type invalidTriggerType string

func (x invalidTriggerType) Error() string { return "invalid TriggerType: " + string(x) }

func (x *TriggerType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch TriggerType(value) {
	case Form, PortalForm, Email, API, Schedule:
		*x = TriggerType(value)
		return nil
	}
	return invalidTriggerType(value)
}

type StartNodeType string

const (
	Start StartNodeType = "start"
)

type invalidStartNodeType string

func (x invalidStartNodeType) Error() string { return "invalid StartNodeType: " + string(x) }

func (x *StartNodeType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch StartNodeType(value) {
	case Start:
		*x = StartNodeType(value)
		return nil
	}
	return invalidStartNodeType(value)
}

type TaskNodeType string

const (
	TypeTask TaskNodeType = "task"
)

type invalidTaskNodeType string

func (x invalidTaskNodeType) Error() string { return "invalid TaskNodeType: " + string(x) }

func (x *TaskNodeType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch TaskNodeType(value) {
	case TypeTask:
		*x = TaskNodeType(value)
		return nil
	}
	return invalidTaskNodeType(value)
}

type ApprovalNodeType string

const (
	TypeApproval ApprovalNodeType = "approval"
)

type invalidApprovalNodeType string

func (x invalidApprovalNodeType) Error() string { return "invalid ApprovalNodeType: " + string(x) }

func (x *ApprovalNodeType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch ApprovalNodeType(value) {
	case TypeApproval:
		*x = ApprovalNodeType(value)
		return nil
	}
	return invalidApprovalNodeType(value)
}

type AgentTaskNodeType string

const (
	AgentTask AgentTaskNodeType = "agent_task"
)

type invalidAgentTaskNodeType string

func (x invalidAgentTaskNodeType) Error() string { return "invalid AgentTaskNodeType: " + string(x) }

func (x *AgentTaskNodeType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch AgentTaskNodeType(value) {
	case AgentTask:
		*x = AgentTaskNodeType(value)
		return nil
	}
	return invalidAgentTaskNodeType(value)
}

type DecisionNodeType string

const (
	Decision DecisionNodeType = "decision"
)

type invalidDecisionNodeType string

func (x invalidDecisionNodeType) Error() string { return "invalid DecisionNodeType: " + string(x) }

func (x *DecisionNodeType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch DecisionNodeType(value) {
	case Decision:
		*x = DecisionNodeType(value)
		return nil
	}
	return invalidDecisionNodeType(value)
}

type ParallelSplitNodeType string

const (
	ParallelSplit ParallelSplitNodeType = "parallel_split"
)

type invalidParallelSplitNodeType string

func (x invalidParallelSplitNodeType) Error() string {
	return "invalid ParallelSplitNodeType: " + string(x)
}

func (x *ParallelSplitNodeType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch ParallelSplitNodeType(value) {
	case ParallelSplit:
		*x = ParallelSplitNodeType(value)
		return nil
	}
	return invalidParallelSplitNodeType(value)
}

type Mode string

const (
	All       Mode = "all"
	Any       Mode = "any"
	ModeCount Mode = "count"
)

type invalidMode string

func (x invalidMode) Error() string { return "invalid Mode: " + string(x) }

func (x *Mode) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch Mode(value) {
	case All, Any, ModeCount:
		*x = Mode(value)
		return nil
	}
	return invalidMode(value)
}

type ParallelJoinNodeType string

const (
	ParallelJoin ParallelJoinNodeType = "parallel_join"
)

type invalidParallelJoinNodeType string

func (x invalidParallelJoinNodeType) Error() string {
	return "invalid ParallelJoinNodeType: " + string(x)
}

func (x *ParallelJoinNodeType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch ParallelJoinNodeType(value) {
	case ParallelJoin:
		*x = ParallelJoinNodeType(value)
		return nil
	}
	return invalidParallelJoinNodeType(value)
}

type WaitNodeType string

const (
	Wait WaitNodeType = "wait"
)

type invalidWaitNodeType string

func (x invalidWaitNodeType) Error() string { return "invalid WaitNodeType: " + string(x) }

func (x *WaitNodeType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch WaitNodeType(value) {
	case Wait:
		*x = WaitNodeType(value)
		return nil
	}
	return invalidWaitNodeType(value)
}

type SubprocessNodeType string

const (
	Subprocess SubprocessNodeType = "subprocess"
)

type invalidSubprocessNodeType string

func (x invalidSubprocessNodeType) Error() string { return "invalid SubprocessNodeType: " + string(x) }

func (x *SubprocessNodeType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch SubprocessNodeType(value) {
	case Subprocess:
		*x = SubprocessNodeType(value)
		return nil
	}
	return invalidSubprocessNodeType(value)
}

type EndNodeType string

const (
	End EndNodeType = "end"
)

type invalidEndNodeType string

func (x invalidEndNodeType) Error() string { return "invalid EndNodeType: " + string(x) }

func (x *EndNodeType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch EndNodeType(value) {
	case End:
		*x = EndNodeType(value)
		return nil
	}
	return invalidEndNodeType(value)
}

// This field holds the quote or invoice amount. Only a money field can have it.
type AmountKind string

const (
	Quote   AmountKind = "quote"
	Invoice AmountKind = "invoice"
)

type invalidAmountKind string

func (x invalidAmountKind) Error() string { return "invalid AmountKind: " + string(x) }

func (x *AmountKind) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch AmountKind(value) {
	case Quote, Invoice:
		*x = AmountKind(value)
		return nil
	}
	return invalidAmountKind(value)
}

type Entity string

const (
	Person       Entity = "Person"
	Organisation Entity = "Organisation"
	Order        Entity = "Order"
	Case         Entity = "Case"
	Document     Entity = "Document"
)

type invalidEntity string

func (x invalidEntity) Error() string { return "invalid Entity: " + string(x) }

func (x *Entity) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch Entity(value) {
	case Person, Organisation, Order, Case, Document:
		*x = Entity(value)
		return nil
	}
	return invalidEntity(value)
}

type FieldType string

const (
	Text        FieldType = "text"
	LongText    FieldType = "long_text"
	Number      FieldType = "number"
	TypePercent FieldType = "percent"
	TypeMoney   FieldType = "money"
	Date        FieldType = "date"
	DateTime    FieldType = "date_time"
	Boolean     FieldType = "boolean"
	Enum        FieldType = "enum"
	File        FieldType = "file"
	Reference   FieldType = "reference"
	List        FieldType = "list"
)

type invalidFieldType string

func (x invalidFieldType) Error() string { return "invalid FieldType: " + string(x) }

func (x *FieldType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch FieldType(value) {
	case Text, LongText, Number, TypePercent, TypeMoney, Date, DateTime, Boolean, Enum, File, Reference, List:
		*x = FieldType(value)
		return nil
	}
	return invalidFieldType(value)
}

type RuleType string

const (
	Segregation RuleType = "segregation"
)

type invalidRuleType string

func (x invalidRuleType) Error() string { return "invalid RuleType: " + string(x) }

func (x *RuleType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch RuleType(value) {
	case Segregation:
		*x = RuleType(value)
		return nil
	}
	return invalidRuleType(value)
}

type SchemaVersion string

const (
	The10 SchemaVersion = "1.0"
)

type invalidSchemaVersion string

func (x invalidSchemaVersion) Error() string { return "invalid SchemaVersion: " + string(x) }

func (x *SchemaVersion) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch SchemaVersion(value) {
	case The10:
		*x = SchemaVersion(value)
		return nil
	}
	return invalidSchemaVersion(value)
}

type ApprovalResult string

const (
	Approved ApprovalResult = "approved"
	Rejected ApprovalResult = "rejected"
)

type invalidApprovalResult string

func (x invalidApprovalResult) Error() string { return "invalid ApprovalResult: " + string(x) }

func (x *ApprovalResult) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch ApprovalResult(value) {
	case Approved, Rejected:
		*x = ApprovalResult(value)
		return nil
	}
	return invalidApprovalResult(value)
}

type OperatorEnum string

const (
	Equals      OperatorEnum = "equals"
	NotEquals   OperatorEnum = "not_equals"
	GreaterThan OperatorEnum = "greater_than"
	AtLeast     OperatorEnum = "at_least"
	LessThan    OperatorEnum = "less_than"
	AtMost      OperatorEnum = "at_most"
	IsOneOf     OperatorEnum = "is_one_of"
	IsEmpty     OperatorEnum = "is_empty"
	IsNotEmpty  OperatorEnum = "is_not_empty"
)

type invalidOperatorEnum string

func (x invalidOperatorEnum) Error() string { return "invalid OperatorEnum: " + string(x) }

func (x *OperatorEnum) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch OperatorEnum(value) {
	case Equals, NotEquals, GreaterThan, AtLeast, LessThan, AtMost, IsOneOf, IsEmpty, IsNotEmpty:
		*x = OperatorEnum(value)
		return nil
	}
	return invalidOperatorEnum(value)
}

type OnTakenAction string

const (
	FluffyOpenCase OnTakenAction = "open_case"
)

type invalidOnTakenAction string

func (x invalidOnTakenAction) Error() string { return "invalid OnTakenAction: " + string(x) }

func (x *OnTakenAction) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch OnTakenAction(value) {
	case FluffyOpenCase:
		*x = OnTakenAction(value)
		return nil
	}
	return invalidOnTakenAction(value)
}

type AnswerType string

const (
	Role               AnswerType = "role"
	Step               AnswerType = "step"
	AnswerTypeDuration AnswerType = "duration"
	Choice             AnswerType = "choice"
	YesNo              AnswerType = "yes_no"
)

type invalidAnswerType string

func (x invalidAnswerType) Error() string { return "invalid AnswerType: " + string(x) }

func (x *AnswerType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch AnswerType(value) {
	case Role, Step, AnswerTypeDuration, Choice, YesNo:
		*x = AnswerType(value)
		return nil
	}
	return invalidAnswerType(value)
}

type GapKind string

const (
	MissingApprover  GapKind = "missing_approver"
	MissingException GapKind = "missing_exception"
	MissingEnd       GapKind = "missing_end"
	MissingTimeLimit GapKind = "missing_time_limit"
	Conflict         GapKind = "conflict"
)

type invalidGapKind string

func (x invalidGapKind) Error() string { return "invalid GapKind: " + string(x) }

func (x *GapKind) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch GapKind(value) {
	case MissingApprover, MissingException, MissingEnd, MissingTimeLimit, Conflict:
		*x = GapKind(value)
		return nil
	}
	return invalidGapKind(value)
}

type PurpleStatus string

const (
	Succeeded    PurpleStatus = "succeeded"
	PurpleFailed PurpleStatus = "failed"
)

type invalidPurpleStatus string

func (x invalidPurpleStatus) Error() string { return "invalid PurpleStatus: " + string(x) }

func (x *PurpleStatus) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch PurpleStatus(value) {
	case Succeeded, PurpleFailed:
		*x = PurpleStatus(value)
		return nil
	}
	return invalidPurpleStatus(value)
}

type AgentTaskCompletedType string

const (
	TypeAgentTaskCompleted AgentTaskCompletedType = "agent.task.completed"
)

type invalidAgentTaskCompletedType string

func (x invalidAgentTaskCompletedType) Error() string {
	return "invalid AgentTaskCompletedType: " + string(x)
}

func (x *AgentTaskCompletedType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch AgentTaskCompletedType(value) {
	case TypeAgentTaskCompleted:
		*x = AgentTaskCompletedType(value)
		return nil
	}
	return invalidAgentTaskCompletedType(value)
}

type Audience string

const (
	Staff    Audience = "staff"
	External Audience = "external"
)

type invalidAudience string

func (x invalidAudience) Error() string { return "invalid Audience: " + string(x) }

func (x *Audience) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch Audience(value) {
	case Staff, External:
		*x = Audience(value)
		return nil
	}
	return invalidAudience(value)
}

type AgentTaskRequestedType string

const (
	TypeAgentTaskRequested AgentTaskRequestedType = "agent.task.requested"
)

type invalidAgentTaskRequestedType string

func (x invalidAgentTaskRequestedType) Error() string {
	return "invalid AgentTaskRequestedType: " + string(x)
}

func (x *AgentTaskRequestedType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch AgentTaskRequestedType(value) {
	case TypeAgentTaskRequested:
		*x = AgentTaskRequestedType(value)
		return nil
	}
	return invalidAgentTaskRequestedType(value)
}

type ActorType string

const (
	ActorTypePerson ActorType = "person"
	ActorTypeAgent  ActorType = "agent"
	System          ActorType = "system"
	Operator        ActorType = "operator"
)

type invalidActorType string

func (x invalidActorType) Error() string { return "invalid ActorType: " + string(x) }

func (x *ActorType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch ActorType(value) {
	case ActorTypePerson, ActorTypeAgent, System, Operator:
		*x = ActorType(value)
		return nil
	}
	return invalidActorType(value)
}

type PurpleSubjectType string

const (
	Record              PurpleSubjectType = "record"
	Run                 PurpleSubjectType = "run"
	SubjectTypeTask     PurpleSubjectType = "task"
	SubjectTypeApproval PurpleSubjectType = "approval"
	Comment             PurpleSubjectType = "comment"
	Attachment          PurpleSubjectType = "attachment"
	SubjectTypeCase     PurpleSubjectType = "case"
	SubjectTypeAgent    PurpleSubjectType = "agent"
	Intake              PurpleSubjectType = "intake"
	SubjectTypeDraft    PurpleSubjectType = "draft"
	Version             PurpleSubjectType = "version"
	Process             PurpleSubjectType = "process"
	Kpi                 PurpleSubjectType = "kpi"
	User                PurpleSubjectType = "user"
	SubjectTypePerson   PurpleSubjectType = "person"
	Session             PurpleSubjectType = "session"
	Tenant              PurpleSubjectType = "tenant"
	Export              PurpleSubjectType = "export"
)

type invalidPurpleSubjectType string

func (x invalidPurpleSubjectType) Error() string { return "invalid PurpleSubjectType: " + string(x) }

func (x *PurpleSubjectType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch PurpleSubjectType(value) {
	case Record, Run, SubjectTypeTask, SubjectTypeApproval, Comment, Attachment, SubjectTypeCase, SubjectTypeAgent, Intake, SubjectTypeDraft, Version, Process, Kpi, User, SubjectTypePerson, Session, Tenant, Export:
		*x = PurpleSubjectType(value)
		return nil
	}
	return invalidPurpleSubjectType(value)
}

type DomainEventType string

const (
	EventsDomainRecord     DomainEventType = "events.domain.record"
	EventsDomainRun        DomainEventType = "events.domain.run"
	EventsDomainTask       DomainEventType = "events.domain.task"
	EventsDomainApproval   DomainEventType = "events.domain.approval"
	EventsDomainComment    DomainEventType = "events.domain.comment"
	EventsDomainAttachment DomainEventType = "events.domain.attachment"
	EventsDomainCase       DomainEventType = "events.domain.case"
	EventsDomainAgent      DomainEventType = "events.domain.agent"
	EventsDomainIntake     DomainEventType = "events.domain.intake"
	EventsDomainDraft      DomainEventType = "events.domain.draft"
	EventsDomainVersion    DomainEventType = "events.domain.version"
	EventsDomainProcess    DomainEventType = "events.domain.process"
	EventsDomainKpi        DomainEventType = "events.domain.kpi"
	EventsDomainUser       DomainEventType = "events.domain.user"
	EventsDomainPerson     DomainEventType = "events.domain.person"
	EventsDomainSession    DomainEventType = "events.domain.session"
	EventsDomainTenant     DomainEventType = "events.domain.tenant"
	EventsDomainExport     DomainEventType = "events.domain.export"
)

type invalidDomainEventType string

func (x invalidDomainEventType) Error() string { return "invalid DomainEventType: " + string(x) }

func (x *DomainEventType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch DomainEventType(value) {
	case EventsDomainRecord, EventsDomainRun, EventsDomainTask, EventsDomainApproval, EventsDomainComment, EventsDomainAttachment, EventsDomainCase, EventsDomainAgent, EventsDomainIntake, EventsDomainDraft, EventsDomainVersion, EventsDomainProcess, EventsDomainKpi, EventsDomainUser, EventsDomainPerson, EventsDomainSession, EventsDomainTenant, EventsDomainExport:
		*x = DomainEventType(value)
		return nil
	}
	return invalidDomainEventType(value)
}

type DataAction string

const (
	StatusChanged         DataAction = "status_changed"
	Confirmed             DataAction = "confirmed"
	ManualPaymentRecorded DataAction = "manual_payment_recorded"
)

type invalidDataAction string

func (x invalidDataAction) Error() string { return "invalid DataAction: " + string(x) }

func (x *DataAction) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch DataAction(value) {
	case StatusChanged, Confirmed, ManualPaymentRecorded:
		*x = DataAction(value)
		return nil
	}
	return invalidDataAction(value)
}

type Method string

const (
	Checkout     Method = "checkout"
	BankTransfer Method = "bank_transfer"
	Cash         Method = "cash"
)

type invalidMethod string

func (x invalidMethod) Error() string { return "invalid Method: " + string(x) }

func (x *Method) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch Method(value) {
	case Checkout, BankTransfer, Cash:
		*x = Method(value)
		return nil
	}
	return invalidMethod(value)
}

type FluffySubjectType string

const (
	Payment FluffySubjectType = "payment"
)

type invalidFluffySubjectType string

func (x invalidFluffySubjectType) Error() string { return "invalid FluffySubjectType: " + string(x) }

func (x *FluffySubjectType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch FluffySubjectType(value) {
	case Payment:
		*x = FluffySubjectType(value)
		return nil
	}
	return invalidFluffySubjectType(value)
}

type PaymentEventType string

const (
	EventsDomainPayment PaymentEventType = "events.domain.payment"
)

type invalidPaymentEventType string

func (x invalidPaymentEventType) Error() string { return "invalid PaymentEventType: " + string(x) }

func (x *PaymentEventType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch PaymentEventType(value) {
	case EventsDomainPayment:
		*x = PaymentEventType(value)
		return nil
	}
	return invalidPaymentEventType(value)
}

type IntakeJobCancelledType string

const (
	TypeIntakeJobCancelled IntakeJobCancelledType = "intake.job.cancelled"
)

type invalidIntakeJobCancelledType string

func (x invalidIntakeJobCancelledType) Error() string {
	return "invalid IntakeJobCancelledType: " + string(x)
}

func (x *IntakeJobCancelledType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch IntakeJobCancelledType(value) {
	case TypeIntakeJobCancelled:
		*x = IntakeJobCancelledType(value)
		return nil
	}
	return invalidIntakeJobCancelledType(value)
}

type PurpleState string

const (
	PurpleWaitingForAnswers PurpleState = "waiting_for_answers"
	PurpleReadyForReview    PurpleState = "ready_for_review"
	PurpleNeedsReview       PurpleState = "needs_review"
)

type invalidPurpleState string

func (x invalidPurpleState) Error() string { return "invalid PurpleState: " + string(x) }

func (x *PurpleState) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch PurpleState(value) {
	case PurpleWaitingForAnswers, PurpleReadyForReview, PurpleNeedsReview:
		*x = PurpleState(value)
		return nil
	}
	return invalidPurpleState(value)
}

type IntakeJobCompletedType string

const (
	TypeIntakeJobCompleted IntakeJobCompletedType = "intake.job.completed"
)

type invalidIntakeJobCompletedType string

func (x invalidIntakeJobCompletedType) Error() string {
	return "invalid IntakeJobCompletedType: " + string(x)
}

func (x *IntakeJobCompletedType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch IntakeJobCompletedType(value) {
	case TypeIntakeJobCompleted:
		*x = IntakeJobCompletedType(value)
		return nil
	}
	return invalidIntakeJobCompletedType(value)
}

type FluffyState string

const (
	Converting              FluffyState = "converting"
	Planning                FluffyState = "planning"
	Running                 FluffyState = "running"
	FluffyWaitingForAnswers FluffyState = "waiting_for_answers"
	FluffyReadyForReview    FluffyState = "ready_for_review"
	FluffyNeedsReview       FluffyState = "needs_review"
	Cancelled               FluffyState = "cancelled"
	Error                   FluffyState = "error"
)

type invalidFluffyState string

func (x invalidFluffyState) Error() string { return "invalid FluffyState: " + string(x) }

func (x *FluffyState) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch FluffyState(value) {
	case Converting, Planning, Running, FluffyWaitingForAnswers, FluffyReadyForReview, FluffyNeedsReview, Cancelled, Error:
		*x = FluffyState(value)
		return nil
	}
	return invalidFluffyState(value)
}

type IntakeJobProgressType string

const (
	TypeIntakeJobProgress IntakeJobProgressType = "intake.job.progress"
)

type invalidIntakeJobProgressType string

func (x invalidIntakeJobProgressType) Error() string {
	return "invalid IntakeJobProgressType: " + string(x)
}

func (x *IntakeJobProgressType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch IntakeJobProgressType(value) {
	case TypeIntakeJobProgress:
		*x = IntakeJobProgressType(value)
		return nil
	}
	return invalidIntakeJobProgressType(value)
}

type ContentType string

const (
	ApplicationPDF                                                     ContentType = "application/pdf"
	ApplicationVndOpenxmlformatsOfficedocumentWordprocessingmlDocument ContentType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	TextPlain                                                          ContentType = "text/plain"
)

type invalidContentType string

func (x invalidContentType) Error() string { return "invalid ContentType: " + string(x) }

func (x *ContentType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch ContentType(value) {
	case ApplicationPDF, ApplicationVndOpenxmlformatsOfficedocumentWordprocessingmlDocument, TextPlain:
		*x = ContentType(value)
		return nil
	}
	return invalidContentType(value)
}

type IntakeJobRequestedType string

const (
	TypeIntakeJobRequested IntakeJobRequestedType = "intake.job.requested"
)

type invalidIntakeJobRequestedType string

func (x invalidIntakeJobRequestedType) Error() string {
	return "invalid IntakeJobRequestedType: " + string(x)
}

func (x *IntakeJobRequestedType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch IntakeJobRequestedType(value) {
	case TypeIntakeJobRequested:
		*x = IntakeJobRequestedType(value)
		return nil
	}
	return invalidIntakeJobRequestedType(value)
}

type IntakeSubJobRequestedAgainType string

const (
	IntakeSubjobRequested IntakeSubJobRequestedAgainType = "intake.subjob.requested"
)

type invalidIntakeSubJobRequestedAgainType string

func (x invalidIntakeSubJobRequestedAgainType) Error() string {
	return "invalid IntakeSubJobRequestedAgainType: " + string(x)
}

func (x *IntakeSubJobRequestedAgainType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch IntakeSubJobRequestedAgainType(value) {
	case IntakeSubjobRequested:
		*x = IntakeSubJobRequestedAgainType(value)
		return nil
	}
	return invalidIntakeSubJobRequestedAgainType(value)
}

type FluffyStatus string

const (
	StatusDraft FluffyStatus = "draft"
	Published   FluffyStatus = "published"
	Archived    FluffyStatus = "archived"
)

type invalidFluffyStatus string

func (x invalidFluffyStatus) Error() string { return "invalid FluffyStatus: " + string(x) }

func (x *FluffyStatus) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch FluffyStatus(value) {
	case StatusDraft, Published, Archived:
		*x = FluffyStatus(value)
		return nil
	}
	return invalidFluffyStatus(value)
}

type KnowledgeArticleChangedType string

const (
	TypeKnowledgeArticleChanged KnowledgeArticleChangedType = "knowledge.article.changed"
)

type invalidKnowledgeArticleChangedType string

func (x invalidKnowledgeArticleChangedType) Error() string {
	return "invalid KnowledgeArticleChangedType: " + string(x)
}

func (x *KnowledgeArticleChangedType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch KnowledgeArticleChangedType(value) {
	case TypeKnowledgeArticleChanged:
		*x = KnowledgeArticleChangedType(value)
		return nil
	}
	return invalidKnowledgeArticleChangedType(value)
}

type Event string

const (
	IntakeJobUpdated    Event = "intake_job.updated"
	DraftUpdated        Event = "draft.updated"
	TaskUpdated         Event = "task.updated"
	RecordUpdated       Event = "record.updated"
	NotificationCreated Event = "notification.created"
	SessionEnded        Event = "session.ended"
)

type invalidEvent string

func (x invalidEvent) Error() string { return "invalid Event: " + string(x) }

func (x *Event) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch Event(value) {
	case IntakeJobUpdated, DraftUpdated, TaskUpdated, RecordUpdated, NotificationCreated, SessionEnded:
		*x = Event(value)
		return nil
	}
	return invalidEvent(value)
}

type BrowserUpdateType string

const (
	NotifyUser BrowserUpdateType = "notify.user"
)

type invalidBrowserUpdateType string

func (x invalidBrowserUpdateType) Error() string { return "invalid BrowserUpdateType: " + string(x) }

func (x *BrowserUpdateType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch BrowserUpdateType(value) {
	case NotifyUser:
		*x = BrowserUpdateType(value)
		return nil
	}
	return invalidBrowserUpdateType(value)
}

type TentacledStatus string

const (
	Checking     TentacledStatus = "checking"
	PartPaid     TentacledStatus = "part_paid"
	Paid         TentacledStatus = "paid"
	FluffyFailed TentacledStatus = "failed"
	Reversed     TentacledStatus = "reversed"
)

type invalidTentacledStatus string

func (x invalidTentacledStatus) Error() string { return "invalid TentacledStatus: " + string(x) }

func (x *TentacledStatus) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch TentacledStatus(value) {
	case Checking, PartPaid, Paid, FluffyFailed, Reversed:
		*x = TentacledStatus(value)
		return nil
	}
	return invalidTentacledStatus(value)
}

type PaymentStatusChangedType string

const (
	TypePaymentStatusChanged PaymentStatusChangedType = "payment.status.changed"
)

type invalidPaymentStatusChangedType string

func (x invalidPaymentStatusChangedType) Error() string {
	return "invalid PaymentStatusChangedType: " + string(x)
}

func (x *PaymentStatusChangedType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch PaymentStatusChangedType(value) {
	case TypePaymentStatusChanged:
		*x = PaymentStatusChangedType(value)
		return nil
	}
	return invalidPaymentStatusChangedType(value)
}

type Target struct {
	Double *float64
	String *string
}

func (x *Target) UnmarshalJSON(data []byte) error {
	object, err := unmarshalUnion(data, nil, &x.Double, nil, &x.String, false, nil, false, nil, false, nil, false, nil, false)
	if err != nil {
		return err
	}
	if object {
	}
	return nil
}

func (x *Target) MarshalJSON() ([]byte, error) {
	return marshalUnion(nil, x.Double, nil, x.String, false, nil, false, nil, false, nil, false, nil, false)
}

// A step. When the record reaches it and it starts, the record takes the state in stateId.
// Without stateId the state stays as it is.
type Node struct {
	AgentTask     *AgentTaskNode
	Approval      *ApprovalNode
	Decision      *DecisionNode
	End           *EndNode
	ParallelJoin  *ParallelJoinNode
	ParallelSplit *ParallelSplitNode
	Start         *StartNode
	Subprocess    *SubprocessNode
	Task          *TaskNode
	Wait          *WaitNode
}

func (x *Node) UnmarshalJSON(data []byte) error {
	*x = Node{}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil {
		return err
	}
	var discriminator string
	if err := json.Unmarshal(object["type"], &discriminator); err != nil {
		return err
	}
	switch discriminator {
	case "start":
		return json.Unmarshal(data, &x.Start)
	case "task":
		return json.Unmarshal(data, &x.Task)
	case "approval":
		return json.Unmarshal(data, &x.Approval)
	case "agent_task":
		return json.Unmarshal(data, &x.AgentTask)
	case "decision":
		return json.Unmarshal(data, &x.Decision)
	case "parallel_split":
		return json.Unmarshal(data, &x.ParallelSplit)
	case "parallel_join":
		return json.Unmarshal(data, &x.ParallelJoin)
	case "wait":
		return json.Unmarshal(data, &x.Wait)
	case "subprocess":
		return json.Unmarshal(data, &x.Subprocess)
	case "end":
		return json.Unmarshal(data, &x.End)
	}
	return errors.New("Invalid Node: " + discriminator)
}

func (x *Node) MarshalJSON() ([]byte, error) {
	if x.Start != nil {
		return json.Marshal(x.Start)
	}
	if x.Task != nil {
		return json.Marshal(x.Task)
	}
	if x.Approval != nil {
		return json.Marshal(x.Approval)
	}
	if x.AgentTask != nil {
		return json.Marshal(x.AgentTask)
	}
	if x.Decision != nil {
		return json.Marshal(x.Decision)
	}
	if x.ParallelSplit != nil {
		return json.Marshal(x.ParallelSplit)
	}
	if x.ParallelJoin != nil {
		return json.Marshal(x.ParallelJoin)
	}
	if x.Wait != nil {
		return json.Marshal(x.Wait)
	}
	if x.Subprocess != nil {
		return json.Marshal(x.Subprocess)
	}
	if x.End != nil {
		return json.Marshal(x.End)
	}
	return nil, errors.New("Node must not be null")
}

type Value struct {
	Bool        *bool
	Double      *float64
	Money       *Money
	String      *string
	StringArray []string
}

func (x *Value) UnmarshalJSON(data []byte) error {
	x.StringArray = nil
	x.Money = nil
	var c Money
	object, err := unmarshalUnion(data, nil, &x.Double, &x.Bool, &x.String, true, &x.StringArray, true, &c, false, nil, false, nil, false)
	if err != nil {
		return err
	}
	if object {
		x.Money = &c
	}
	return nil
}

func (x *Value) MarshalJSON() ([]byte, error) {
	return marshalUnion(nil, x.Double, x.Bool, x.String, x.StringArray != nil, x.StringArray, x.Money != nil, x.Money, false, nil, false, nil, false)
}

type Metadatum struct {
	Bool        *bool
	Double      *float64
	String      *string
	StringArray []string
}

func (x *Metadatum) UnmarshalJSON(data []byte) error {
	x.StringArray = nil
	object, err := unmarshalUnion(data, nil, &x.Double, &x.Bool, &x.String, true, &x.StringArray, false, nil, false, nil, false, nil, false)
	if err != nil {
		return err
	}
	if object {
	}
	return nil
}

func (x *Metadatum) MarshalJSON() ([]byte, error) {
	return marshalUnion(nil, x.Double, x.Bool, x.String, x.StringArray != nil, x.StringArray, false, nil, false, nil, false, nil, false)
}

func unmarshalUnion(data []byte, pi **int64, pf **float64, pb **bool, ps **string, haveArray bool, pa interface{}, haveObject bool, pc interface{}, haveMap bool, pm interface{}, haveEnum bool, pe interface{}, nullable bool) (bool, error) {
	if pi != nil {
		*pi = nil
	}
	if pf != nil {
		*pf = nil
	}
	if pb != nil {
		*pb = nil
	}
	if ps != nil {
		*ps = nil
	}

	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		return false, err
	}

	switch v := tok.(type) {
	case json.Number:
		if pi != nil {
			i, err := v.Int64()
			if err == nil {
				*pi = &i
				return false, nil
			}
		}
		if pf != nil {
			f, err := v.Float64()
			if err == nil {
				*pf = &f
				return false, nil
			}
			return false, errors.New("Unparsable number")
		}
		return false, errors.New("Union does not contain number")
	case float64:
		return false, errors.New("Decoder should not return float64")
	case bool:
		if pb != nil {
			*pb = &v
			return false, nil
		}
		return false, errors.New("Union does not contain bool")
	case string:
		if haveEnum {
			return false, json.Unmarshal(data, pe)
		}
		if ps != nil {
			*ps = &v
			return false, nil
		}
		return false, errors.New("Union does not contain string")
	case nil:
		if nullable {
			return false, nil
		}
		return false, errors.New("Union does not contain null")
	case json.Delim:
		if v == '{' {
			if haveObject {
				return true, json.Unmarshal(data, pc)
			}
			if haveMap {
				return false, json.Unmarshal(data, pm)
			}
			return false, errors.New("Union does not contain object")
		}
		if v == '[' {
			if haveArray {
				return false, json.Unmarshal(data, pa)
			}
			return false, errors.New("Union does not contain array")
		}
		return false, errors.New("Cannot handle delimiter")
	}
	return false, errors.New("Cannot unmarshal union")
}

func marshalUnion(pi *int64, pf *float64, pb *bool, ps *string, haveArray bool, pa interface{}, haveObject bool, pc interface{}, haveMap bool, pm interface{}, haveEnum bool, pe interface{}, nullable bool) ([]byte, error) {
	if pi != nil {
		return json.Marshal(*pi)
	}
	if pf != nil {
		return json.Marshal(*pf)
	}
	if pb != nil {
		return json.Marshal(*pb)
	}
	if ps != nil {
		return json.Marshal(*ps)
	}
	if haveArray {
		return json.Marshal(pa)
	}
	if haveObject {
		return json.Marshal(pc)
	}
	if haveMap {
		return json.Marshal(pm)
	}
	if haveEnum {
		return json.Marshal(pe)
	}
	if nullable {
		return json.Marshal(nil)
	}
	return nil, errors.New("Union must not be null")
}

// Generated by https://quicktype.io
