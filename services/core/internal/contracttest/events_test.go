package contracttest

import (
	"testing"
	"time"
	"uuid"

	"github.com/swift-lab/swift-lab/services/core/internal/generated/schema"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/events/domain"
)

func TestARecordedEventMatchesItsContract(t *testing.T) {
	event, err := domain.NewEvent(uuid.NewV7(), uuid.NewV7(), uuid.New().String(), time.Now(), schema.DomainEventData{
		Action:      "created",
		ActorType:   schema.System,
		SubjectType: schema.Tenant,
		SubjectID:   uuid.NewV7().String(),
	})
	if err != nil {
		t.Fatal(err)
	}
	message, err := domain.Encode(event)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"envelope", "events.domain"} {
		if err := loadSchema(t, name).Validate(parse(t, message)); err != nil {
			t.Errorf("%s refused %s: %v", name, message, err)
		}
	}
}
