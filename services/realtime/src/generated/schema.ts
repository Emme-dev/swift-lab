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

export type Data = RecipientUserIDSData | SessionIDSData;

export interface RecipientUserIDSData {
    event:            RecipientUserIDSDataEvent;
    recipientUserIds: [string, ...string[]];
    subjectId:        string;
    subjectType:      string;
}

export type RecipientUserIDSDataEvent = "intake_job.updated" | "draft.updated" | "task.updated" | "record.updated" | "notification.created";

export interface SessionIDSData {
    event:      SessionIDSDataEvent;
    sessionIds: [string, ...string[]];
}

export type SessionIDSDataEvent = "session.ended";

export type Type = "notify.user";
