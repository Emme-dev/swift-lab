package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/swift-lab/swift-lab/services/core/internal/generated/schema"
)

func TestMetadataIsRefusedUnlessListed(t *testing.T) {
	text := "SYNTHETIC-SECRET"
	_, err := NewEvent(uuid.NewV7(), uuid.NewV7(), uuid.New().String(), time.Now(), schema.DomainEventData{
		Action: "created", SubjectType: schema.Tenant, Metadata: map[string]*schema.Metadatum{"note": {String: &text}},
	})
	if !errors.Is(err, ErrMetadataNotAllowed) {
		t.Fatalf("error = %v", err)
	}
	if strings.Contains(err.Error(), text) {
		t.Error("the error shows the refused value")
	}
}

func TestMessagesOfARecordShareItsOrder(t *testing.T) {
	record := uuid.NewV7().String()
	event := schema.DomainEvent{Data: schema.DomainEventData{SubjectID: uuid.NewV7().String()}}
	if got := OrderingKey(event); got != event.Data.SubjectID {
		t.Errorf("key without a record = %s", got)
	}
	event.Data.RecordID = &record
	if got := OrderingKey(event); got != record {
		t.Errorf("key with a record = %s", got)
	}
}
