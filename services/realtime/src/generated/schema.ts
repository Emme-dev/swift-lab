// Code generated from contracts/ by contracts/generator. DO NOT EDIT.

/**
 * The envelope of every queue message. See docs/API.md section 19.
 */
export interface MessageEnvelope {
    correlationId: string;
    data:          { [key: string]: unknown };
    id:            string;
    occurredAt:    string;
    schemaVersion: number;
    tenantId:      string;
    type:          string;
}

export interface BrowserUpdate {
    correlationId: string;
    data:          Data;
    id:            string;
    occurredAt:    string;
    schemaVersion: number;
    tenantId:      string;
    type:          Type;
}

export interface Data {
    event:             Event;
    recipientUserIds?: string[];
    subjectId?:        string;
    subjectType?:      string;
    sessionIds?:       string[];
}

export type Event = "intake_job.updated" | "draft.updated" | "task.updated" | "record.updated" | "notification.created" | "session.ended";

export type Type = "notify.user";
