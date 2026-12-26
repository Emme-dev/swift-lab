// Code generated from contracts/ by contracts/generator. DO NOT EDIT.

/**
 * Blueprint schema 1.0. It checks structure only, so an unfinished draft can be saved. The
 * rules in PRD section 5.5, such as one start and a default path, are checked by the core
 * before approval.
 */
export interface Blueprint {
    agents:        AgentElement[];
    exceptions:    ExceptionElement[];
    metrics:       MetricElement[];
    nodes:         NodeElement[];
    process:       Process;
    recordTypes:   RecordTypeElement[];
    roles:         RoleElement[];
    rules:         RuleElement[];
    schemaVersion: SchemaVersion;
    sources:       SourceElement[];
    states:        StateElement[];
    transitions:   TransitionElement[];
}

export interface AgentElement {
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
    source?:       OriginSource;
}

export interface OriginSource {
    documentId: string;
    firstBlock: number;
    label?:     string;
    lastBlock:  number;
    page?:      number;
}

/**
 * What happens when a step is still open after a time. The step stays open.
 */
export interface ExceptionElement {
    after:   string;
    id:      string;
    name:    string;
    nodeId:  string;
    onLate:  OnLate;
    origin?: Origin;
}

/**
 * Tells the role, or opens a case for it.
 */
export interface OnLate {
    action: OnLateAction;
    roleId: string;
}

export type OnLateAction = "escalate" | "open_case";

export interface MetricElement {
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
export interface NodeElement {
    form?:     FormElement[];
    id:        string;
    name:      string;
    origin?:   Origin;
    stateId?:  string;
    triggers?: TriggerElement[];
    type:      NodeType;
    /**
     * The step cannot be undone, such as a delivery. If it has not started, it is held while
     * Finance decides on a cancellation.
     */
    isIrreversible?: boolean;
    /**
     * An agent can never work on a payment step.
     */
    isPayment?:       boolean;
    roleId?:          string;
    timeLimit?:       string;
    delegateRoleId?:  string;
    action?:          string;
    agentId?:         string;
    autonomyLevel?:   number;
    fallbackRoleId?:  string;
    grantedFieldIds?: string[];
    count?:           number;
    mode?:            Mode;
    splitNodeId?:     string;
    dateFieldId?:     string;
    duration?:        string;
    eventName?:       string;
    inputMapping?:    InputMappingElement[];
    outputMapping?:   InputMappingElement[];
    processKey?:      string;
    outcome?:         string;
}

export interface FormElement {
    fieldId:     string;
    isReadOnly?: boolean;
    isRequired?: boolean;
}

export interface InputMappingElement {
    from: string;
    to:   string;
}

export type Mode = "all" | "any" | "count";

export interface TriggerElement {
    schedule?: Schedule;
    type:      TriggerType;
}

export interface Schedule {
    rule:     string;
    timeZone: string;
}

export type TriggerType = "form" | "portal_form" | "email" | "api" | "schedule";

export type NodeType = "start" | "task" | "approval" | "agent_task" | "decision" | "parallel_split" | "parallel_join" | "wait" | "subprocess" | "end";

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

export interface RecordTypeElement {
    fields:       FieldElement[];
    graphEntity?: Entity;
    id:           string;
    name:         string;
    origin?:      Origin;
}

export interface FieldElement {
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
    itemFields?: FieldElement[];
    max?:        number;
    min?:        number;
    name:        string;
    options?:    Option[];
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

export interface RoleElement {
    /**
     * People with this role see business amounts and the payment status. Missing means no.
     */
    canSeeAmounts?: boolean;
    id:             string;
    isExternal:     boolean;
    name:           string;
    origin?:        Origin;
}

export interface RuleElement {
    id:   string;
    name: string;
    /**
     * No person may act on more than one of these steps for the same record.
     */
    nodeIds: string[];
    origin?: Origin;
    type:    RuleType;
}

export type RuleType = "segregation";

export type SchemaVersion = "1.0";

export interface SourceElement {
    documentId: string;
    name:       string;
    uploadedAt: string;
}

export interface StateElement {
    id:              string;
    isClientVisible: boolean;
    name:            string;
}

/**
 * A path between two steps. Only a path that leaves a decision may have onTaken.
 */
export interface TransitionElement {
    approvalResult?: ApprovalResult;
    condition?:      Condition;
    fromNodeId:      string;
    id:              string;
    isDefault?:      boolean;
    label?:          string;
    loop?:           Loop;
    onTaken?:        OnTaken;
    origin?:         Origin;
    toNodeId:        string;
}

export type ApprovalResult = "approved" | "rejected";

/**
 * Compares a field with a fixed value or with another field. The core checks that both
 * sides have the same type. Money is compared in whole kobo and in the same currency.
 */
export interface Condition {
    /**
     * A record field, or an output of an earlier step. No other value can be used.
     */
    field?:    string;
    operator?: Operator;
    /**
     * The field to compare with, instead of a fixed value.
     */
    otherField?: string;
    value?:      string[] | boolean | ValueClass | number | string;
    all?:        Condition[];
    any?:        Condition[];
}

export type Operator = "equals" | "not_equals" | "greater_than" | "at_least" | "less_than" | "at_most" | "is_one_of" | "is_empty" | "is_not_empty";

/**
 * Whole kobo, never naira. 5 million naira is 500000000.
 */
export interface ValueClass {
    amountKobo: number;
    currency:   string;
}

export interface Loop {
    limit:   number;
    onLimit: OnLate;
}

/**
 * Opens a case for the role. The record moves on along this path when the case is resolved.
 */
export interface OnTaken {
    action: OnTakenAction;
    roleId: string;
}

export type OnTakenAction = "open_case";
