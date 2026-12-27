// Package services is the public interface of the events module.
package services

import (
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/schema"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/events/domain"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/events/repositories"
	"github.com/swift-lab/swift-lab/services/core/internal/platform"
	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

// ErrNoCorrelationID means that the context does not say which action the event belongs to.
var ErrNoCorrelationID = errors.New("no correlation ID in the context")

// Recorder writes events.
type Recorder struct{ clock ports.Clock }

// NewRecorder returns a recorder that takes the time of each event from the clock.
func NewRecorder(clock ports.Clock) *Recorder { return &Recorder{clock} }

// Record saves an event and its outbox message in the transaction of the change that they describe,
// so either all of them are saved or none. It sets the event's ID. The caller must return any error
// from its own work, so that the change is undone too.
func (r *Recorder) Record(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, data schema.DomainEventData) error {
	correlationID := platform.CorrelationID(ctx)
	if correlationID == "" {
		return ErrNoCorrelationID
	}
	event, err := domain.NewEvent(uuid.NewV7(), tenantID, correlationID, r.clock.Now(), data)
	if err != nil {
		return err
	}
	return repositories.Save(ctx, tx, event)
}
