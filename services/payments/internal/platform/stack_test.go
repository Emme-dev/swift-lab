//go:build integration

package platform_test

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"testing"
	"time"
	"uuid"

	"github.com/swift-lab/swift-lab/services/payments/internal/generated/schema"
	"github.com/swift-lab/swift-lab/services/payments/internal/platform"
)

// Sends a synthetic status until "npm run test:stack" stops it. The core's test receives it.
func TestPublishStatus(t *testing.T) {
	settings, err := platform.RequireSettings(platform.NATSSettings...)
	if err != nil {
		t.Fatal(err)
	}
	bus, err := platform.ConnectNATS(settings, "test-payments", slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer bus.Close()
	fmt.Println("sending") // The script waits for this line.

	for sequence := int64(1); sequence <= 1500; sequence++ {
		body, err := json.Marshal(schema.PaymentStatusChanged{
			ID:            uuid.New().String(),
			Type:          "payment.status.changed",
			SchemaVersion: 1,
			TenantID:      uuid.New().String(),
			OccurredAt:    time.Now().UTC(),
			CorrelationID: uuid.New().String(),
			Data: schema.Data{
				PaymentRequestID: uuid.New().String(),
				RecordID:         uuid.New().String(),
				Sequence:         sequence,
				Status:           "checking",
			},
		})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		if err := bus.Publish("payment.status.changed", body); err != nil {
			t.Fatalf("publish: %v", err)
		}
		time.Sleep(300 * time.Millisecond)
	}
}
