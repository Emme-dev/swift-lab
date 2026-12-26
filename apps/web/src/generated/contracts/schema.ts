// Code generated from contracts/ by contracts/generator. DO NOT EDIT.

/**
 * Blueprint schema 1.0. It checks structure only, so an unfinished draft can be saved. The
 * rules in PRD section 5.5, such as one start and a default path, are checked by the core
 * before approval.
 */
export interface Blueprint {
    agents:        Agent[];
    exceptions:    ProcessException[];
    metrics:       Metric[];
    nodes:         Node[];
    process:       Process;
    recordTypes:   RecordType[];
    roles:         Role[];
    rules:         Rule[];
    schemaVersion: SchemaVersion;
    sources:       Source[];
    states:        State[];
    transitions:   Transition[];
}

export interface Agent {
    fallbackRoleId: string;
    goal:           string;
    id:             string;
    isLead:         boolean;
    name:           string;
    origin?:        Origin;
    tools:          string[];
}

/**
 * Where the element came from. Missing for elements a person added.
 */
export interface Origin {
    confidence?: number;
    /**
     * True when it is not in the SOP.
     */
    isSuggestion:  boolean;
    isUnresolved?: boolean;
    source?:       SourceAnchor;
}

export interface SourceAnchor {
    documentId: string;
    firstBlock: number;
    label?:     string;
    lastBlock:  number;
    page?:      number;
}

/**
 * What happens when a step is still open after a time. The step stays open.
 */
export interface ProcessException {
    after:   string;
    id:      string;
    name:    string;
    nodeId:  string;
    onLate:  Escalation;
    origin?: Origin;
}

/**
 * Tells the role, or opens a case for it.
 */
export interface Escalation {
    action: OnLateAction;
    roleId: string;
}

export type OnLateAction = "escalate" | "open_case";

export interface Metric {
    fromNodeId:    string;
    id:            string;
    lowerIsBetter: boolean;
    name:          string;
    origin?:       Origin;
    target?:       number | string;
    toNodeId?:     string;
    unit:          Unit;
}

export type Unit = "duration" | "percent" | "count";

/**
 * A step. When the record reaches it and it starts, the record takes the state in stateId.
 * Without stateId the state stays as it is.
 */
export type Node = StartNode | TaskNode | ApprovalNode | AgentTaskNode | DecisionNode | ParallelSplitNode | ParallelJoinNode | WaitNode | SubprocessNode | EndNode;

export interface StartNode {
    form?:    FormField[];
    id:       string;
    name:     string;
    origin?:  Origin;
    stateId?: string;
    triggers: [Trigger, ...Trigger[]];
    type:     "start";
}

export interface FormField {
    fieldId:     string;
    isReadOnly?: boolean;
    isRequired?: boolean;
}

export interface Trigger {
    schedule?: Schedule;
    type:      TriggerType;
}

export interface Schedule {
    rule:     string;
    timeZone: string;
}

export type TriggerType = "form" | "portal_form" | "email" | "api" | "schedule";

export interface TaskNode {
    form: FormField[];
    id:   string;
    /**
     * The step cannot be undone, such as a delivery. If it has not started, it is held while
     * Finance decides on a cancellation.
     */
    isIrreversible?: boolean;
    isPayment?:      boolean;
    name:            string;
    origin?:         Origin;
    roleId?:         string;
    stateId?:        string;
    timeLimit?:      string;
    type:            "task";
}

export interface ApprovalNode {
    delegateRoleId?: string;
    id:              string;
    /**
     * The step cannot be undone, such as a delivery. If it has not started, it is held while
     * Finance decides on a cancellation.
     */
    isIrreversible?: boolean;
    isPayment?:      boolean;
    name:            string;
    origin?:         Origin;
    roleId?:         string;
    stateId?:        string;
    timeLimit?:      string;
    type:            "approval";
}

export interface AgentTaskNode {
    action:          string;
    agentId?:        string;
    autonomyLevel:   number;
    fallbackRoleId?: string;
    grantedFieldIds: string[];
    id:              string;
    /**
     * The step cannot be undone, such as a delivery. If it has not started, it is held while
     * Finance decides on a cancellation.
     */
    isIrreversible?: boolean;
    /**
     * An agent can never work on a payment step.
     */
    isPayment:  boolean;
    name:       string;
    origin?:    Origin;
    stateId?:   string;
    timeLimit?: string;
    type:       "agent_task";
}

export interface DecisionNode {
    id:       string;
    name:     string;
    origin?:  Origin;
    stateId?: string;
    type:     "decision";
}

export interface ParallelSplitNode {
    id:       string;
    name:     string;
    origin?:  Origin;
    stateId?: string;
    type:     "parallel_split";
}

export interface ParallelJoinNode {
    count?:      number;
    id:          string;
    mode:        Mode;
    name:        string;
    origin?:     Origin;
    splitNodeId: string;
    stateId?:    string;
    type:        "parallel_join";
}

export type Mode = "all" | "any" | "count";

export interface WaitNode {
    dateFieldId?: string;
    duration?:    string;
    eventName?:   string;
    id:           string;
    name:         string;
    origin?:      Origin;
    stateId?:     string;
    type:         "wait";
}

export interface SubprocessNode {
    id:           string;
    inputMapping: Mapping[];
    /**
     * The step cannot be undone, such as a delivery. If it has not started, it is held while
     * Finance decides on a cancellation.
     */
    isIrreversible?: boolean;
    name:            string;
    origin?:         Origin;
    outputMapping:   Mapping[];
    processKey:      string;
    stateId?:        string;
    type:            "subprocess";
}

export interface Mapping {
    from: string;
    to:   string;
}

export interface EndNode {
    id:       string;
    name:     string;
    origin?:  Origin;
    outcome?: string;
    stateId:  string;
    type:     "end";
}

export interface Process {
    /**
     * Role told when Finance has not decided on a cancellation within 24 business hours. Needed
     * when the process has a payment step.
     */
    cancellationEscalationRoleId?: string;
    /**
     * Role told when Finance has not decided within 48 business hours. Needed when the process
     * has a payment step.
     */
    cancellationFinalEscalationRoleId?: string;
    department:                         string;
    id:                                 string;
    name:                               string;
}

export interface RecordType {
    fields:       Field[];
    graphEntity?: Entity;
    id:           string;
    name:         string;
    origin?:      Origin;
}

export interface Field {
    /**
     * This field holds the quote or invoice amount. Only a money field can have it.
     */
    amountKind?:        AmountKind;
    currency?:          string;
    helpText?:          string;
    hiddenFromRoleIds?: string[];
    id:                 string;
    isClientVisible?:   boolean;
    isFilterable?:      boolean;
    /**
     * Payment data is never stored in a record or sent to AI.
     */
    isPayment?:  boolean;
    isRequired:  boolean;
    itemFields?: [Field, ...Field[]];
    max?:        number;
    min?:        number;
    name:        string;
    options?:    [Option, ...Option[]];
    origin?:     Origin;
    refEntity?:  Entity;
    type:        FieldType;
}

/**
 * This field holds the quote or invoice amount. Only a money field can have it.
 */
export type AmountKind = "quote" | "invoice";

export interface Option {
    id:   string;
    name: string;
}

export type Entity = "Person" | "Organisation" | "Order" | "Case" | "Document";

export type FieldType = "text" | "long_text" | "number" | "percent" | "money" | "date" | "date_time" | "boolean" | "enum" | "file" | "reference" | "list";

export interface Role {
    /**
     * People with this role see business amounts and the payment status. Missing means no.
     */
    canSeeAmounts?: boolean;
    id:             string;
    isExternal:     boolean;
    name:           string;
    origin?:        Origin;
}

export interface Rule {
    id:   string;
    name: string;
    /**
     * No person may act on more than one of these steps for the same record.
     */
    nodeIds: [string, string, ...string[]];
    origin?: Origin;
    type:    RuleType;
}

export type RuleType = "segregation";

export type SchemaVersion = "1.0";

export interface Source {
    documentId: string;
    name:       string;
    uploadedAt: string;
}

export interface State {
    id:              string;
    isClientVisible: boolean;
    name:            string;
}

/**
 * A path between two steps. Only a path that leaves a decision may have onTaken.
 */
export interface Transition {
    approvalResult?: ApprovalResult;
    condition?:      Condition;
    fromNodeId:      string;
    id:              string;
    isDefault?:      boolean;
    label?:          string;
    loop?:           Loop;
    onTaken?:        OpenCase;
    origin?:         Origin;
    toNodeId:        string;
}

export type ApprovalResult = "approved" | "rejected";

export interface AnyCondition {
    any: [Condition, ...Condition[]];
}

export interface AllCondition {
    all: [Condition, ...Condition[]];
}

/**
 * Compares a field with a fixed value or with another field. The core checks that both
 * sides have the same type. Money is compared in whole kobo and in the same currency.
 */
export type Condition = Comparison | AllCondition | AnyCondition;

/**
 * Compares a field with a fixed value or with another field. The core checks that both
 * sides have the same type. Money is compared in whole kobo and in the same currency.
 */
export interface Comparison {
    /**
     * A record field, or an output of an earlier step. No other value can be used.
     */
    field:    string;
    operator: Operator;
    /**
     * The field to compare with, instead of a fixed value.
     */
    otherField?: string;
    value?:      [string, ...string[]] | boolean | Money | number | string;
}

export type Operator = "equals" | "not_equals" | "greater_than" | "at_least" | "less_than" | "at_most" | "is_one_of" | "is_empty" | "is_not_empty";

/**
 * Whole kobo, never naira. 5 million naira is 500000000.
 */
export interface Money {
    amountKobo: number;
    currency:   string;
}

export interface Loop {
    limit:   number;
    onLimit: Escalation;
}

/**
 * Opens a case for the role. The record moves on along this path when the case is resolved.
 */
export interface OpenCase {
    action: OnTakenAction;
    roleId: string;
}

export type OnTakenAction = "open_case";
