package contracttest

import (
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/swift-lab/swift-lab/services/core/internal/generated/schema"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/events/domain"
)

func TestAJobRequestMatchesItsContract(t *testing.T) {
	id := func() string { return uuid.NewV7().String() }
	message, err := domain.NewMessage(uuid.NewV7(), uuid.NewV7(), id(), time.Now(), string(schema.TypeIntakeJobRequested), schema.IntakeJobRequestedData{
		JobID: id(), ProcessID: id(), SopDocumentID: id(), ContentType: "text/plain",
		File: schema.PurpleFile{Bucket: "sop-uploads", Key: "tenant/sops/file", Sha256: strings.Repeat("0a", 32)},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"envelope", "intake.job.requested"} {
		if err := loadSchema(t, name).Validate(parse(t, message)); err != nil {
			t.Errorf("%s refused %s: %v", name, message, err)
		}
	}
}
