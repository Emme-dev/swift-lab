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

// Payments tells the core. Status only, never an amount or a reference.
type PaymentStatusChanged struct {
	CorrelationID string    `json:"correlationId"`
	Data          Data      `json:"data"`
	ID            string    `json:"id"`
	OccurredAt    time.Time `json:"occurredAt"`
	SchemaVersion int64     `json:"schemaVersion"`
	TenantID      string    `json:"tenantId"`
	Type          Type      `json:"type"`
}

type Data struct {
	PaymentRequestID string `json:"paymentRequestId"`
	RecordID         string `json:"recordId"`
	// Rises with each message for the same request.
	Sequence int64  `json:"sequence"`
	Status   Status `json:"status"`
}

type Status string

const (
	Checking Status = "checking"
	Failed   Status = "failed"
	Paid     Status = "paid"
	PartPaid Status = "part_paid"
	Reversed Status = "reversed"
)

type Type string

const (
	TypePaymentStatusChanged Type = "payment.status.changed"
)
