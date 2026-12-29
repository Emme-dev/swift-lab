package domain

import (
	"encoding/json"
	"errors"
	"time"
	"uuid"
)

// ErrNoSubject means that a message does not say what it is.
var ErrNoSubject = errors.New("a message needs a subject")

// NewMessage writes a message that is not an event, in the envelope of docs/API.md section 19.1. The
// data must be the generated type of the subject's contract.
func NewMessage(id, tenantID uuid.UUID, correlationID string, at time.Time, subject string, data any) ([]byte, error) {
	if subject == "" {
		return nil, ErrNoSubject
	}
	return json.Marshal(struct {
		ID            string    `json:"id"`
		Type          string    `json:"type"`
		SchemaVersion int       `json:"schemaVersion"`
		TenantID      string    `json:"tenantId"`
		OccurredAt    time.Time `json:"occurredAt"`
		CorrelationID string    `json:"correlationId"`
		Data          any       `json:"data"`
	}{id.String(), subject, 1, tenantID.String(), at.UTC().Truncate(time.Microsecond), correlationID, data})
}
