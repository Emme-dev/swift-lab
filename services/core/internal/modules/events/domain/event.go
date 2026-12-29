// Package domain builds events and decides what they may contain.
package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"
	"uuid"

	"github.com/swift-lab/swift-lab/services/core/internal/generated/schema"
)

// ErrMetadataNotAllowed means that an event had a metadata key that is not on the list.
var ErrMetadataNotAllowed = errors.New("metadata key not allowed")

// Metadata keys per "subject.action". A key is added by the phase that needs it. It must never hold a
// name, contact detail, text, amount or reference (docs/API.md section 19.4).
var allowedMetadata = map[string][]string{
	"user.roles_changed":    {"addedRoles", "removedRoles", "departmentId"},
	"process.owner_changed": {"ownerUserId"},
	"intake.job_requested":  {"sopDocumentId"},
}

// NewEvent completes an event. The ID also identifies its message, so a consumer that skips an ID it
// has handled skips a repeated event.
func NewEvent(id, tenantID uuid.UUID, correlationID string, at time.Time, data schema.DomainEventData) (schema.DomainEvent, error) {
	name := string(data.SubjectType) + "." + data.Action
	for key := range data.Metadata {
		if !slices.Contains(allowedMetadata[name], key) {
			return schema.DomainEvent{}, fmt.Errorf("%w: %q in %s", ErrMetadataNotAllowed, key, name)
		}
	}
	if data.Metadata == nil {
		data.Metadata = map[string]*schema.Metadatum{}
	}
	data.EventID = id.String()
	return schema.DomainEvent{
		ID:            id.String(),
		Type:          schema.DomainEventType("events.domain." + string(data.SubjectType)),
		SchemaVersion: 1,
		TenantID:      tenantID.String(),
		OccurredAt:    at.UTC().Truncate(time.Microsecond), // The precision that PostgreSQL keeps.
		CorrelationID: correlationID,
		Data:          data,
	}, nil
}

// OrderingKey names the item whose messages must stay in order: the record, if there is one.
func OrderingKey(event schema.DomainEvent) string {
	if event.Data.RecordID != nil {
		return *event.Data.RecordID
	}
	return event.Data.SubjectID
}

// Encode writes the message. The contract requires metadata, but the generated type leaves it out
// when it is empty, so it is put back here.
func Encode(event schema.DomainEvent) ([]byte, error) {
	type data struct {
		schema.DomainEventData
		Metadata map[string]*schema.Metadatum `json:"metadata"`
	}
	return json.Marshal(struct {
		schema.DomainEvent
		Data data `json:"data"`
	}{event, data{event.Data, event.Data.Metadata}})
}
