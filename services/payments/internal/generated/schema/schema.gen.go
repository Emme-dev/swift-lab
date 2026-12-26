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
