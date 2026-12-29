// Package repositories stores events and their messages.
package repositories

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres/db"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/schema"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/events/domain"
)

// AddMessage adds a message that is not an event to the caller's transaction.
func AddMessage(ctx context.Context, tx pgx.Tx, message db.AddOutboxMessageParams) error {
	if err := db.New(tx).AddOutboxMessage(ctx, message); err != nil {
		return fmt.Errorf("add outbox message: %w", err)
	}
	return nil
}

// Save adds the event and its outbox message to the caller's transaction.
func Save(ctx context.Context, tx pgx.Tx, event schema.DomainEvent) error {
	metadata, err := json.Marshal(event.Data.Metadata)
	if err != nil {
		return fmt.Errorf("encode metadata: %w", err)
	}
	payload, err := domain.Encode(event)
	if err != nil {
		return fmt.Errorf("encode message: %w", err)
	}

	queries, data := db.New(tx), event.Data
	err = queries.AddEvent(ctx, db.AddEventParams{
		TenantID:           event.TenantID,
		ID:                 event.ID,
		RecordedAt:         event.OccurredAt,
		ProcessID:          data.ProcessID,
		BlueprintVersionID: data.BlueprintVersionID,
		RecordID:           data.RecordID,
		RunID:              data.RunID,
		StepKey:            data.StepKey,
		StepVisit:          data.StepVisit,
		SubjectType:        string(data.SubjectType),
		SubjectID:          data.SubjectID,
		ActorType:          string(data.ActorType),
		ActorID:            data.ActorID,
		RoleKey:            data.RoleKey,
		Action:             data.Action,
		FromState:          data.FromState,
		ToState:            data.ToState,
		StartedAt:          data.StartedAt,
		EndedAt:            data.EndedAt,
		Outcome:            data.Outcome,
		DepartmentID:       data.DepartmentID,
		BranchID:           data.BranchID,
		OrganisationID:     data.OrganisationID,
		CorrelationID:      event.CorrelationID,
		IsTest:             data.IsTest,
		Metadata:           metadata,
	})
	if err != nil {
		return fmt.Errorf("add event: %w", err)
	}
	return AddMessage(ctx, tx, db.AddOutboxMessageParams{
		TenantID:    event.TenantID,
		ID:          event.ID,
		Subject:     string(event.Type),
		OrderingKey: domain.OrderingKey(event),
		Payload:     payload,
	})
}
