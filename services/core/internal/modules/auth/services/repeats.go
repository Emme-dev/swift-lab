package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres/db"
)

const (
	keepAnswers = 24 * time.Hour
	// Most requests may take 15 seconds, so one that has not finished after a minute was cut off. The
	// few that may take longer are safe to run twice.
	abandonedAfter = time.Minute
)

// StoredAnswer is the result of an earlier request.
type StoredAnswer struct {
	Status int
	Body   []byte
}

// StartRequest remembers an idempotency key. It returns the first answer if the request is a repeat,
// and otherwise an ID for FinishRequest.
func (a *Accounts) StartRequest(ctx context.Context, caller Principal, key string, request []byte) (id string, earlier *StoredAnswer, err error) {
	id, hash := uuid.NewV7().String(), a.secrets.Fingerprint(request)
	err = a.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) error {
		queries, now := db.New(tx), a.clock.Now()
		tenant, actor := caller.TenantID.String(), caller.UserID.String()
		err := queries.DeleteOldRequests(ctx, db.DeleteOldRequestsParams{
			TenantID: tenant, ActorID: actor, IdempotencyKey: key, At: now, Abandoned: now.Add(-abandonedAfter),
		})
		if err != nil {
			return fmt.Errorf("delete old requests: %w", err)
		}
		added, err := queries.AddRequest(ctx, db.AddRequestParams{
			TenantID: tenant, ID: id, ActorID: actor, IdempotencyKey: key, RequestHash: hash, At: now, ExpiresAt: now.Add(keepAnswers),
		})
		if err != nil {
			return fmt.Errorf("remember request: %w", err)
		}
		if added == 1 {
			return nil
		}
		first, err := queries.GetRequest(ctx, db.GetRequestParams{TenantID: tenant, ActorID: actor, IdempotencyKey: key})
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return ErrRequestRunning // It ended a moment ago without an answer to keep.
		case err != nil:
			return fmt.Errorf("read first request: %w", err)
		case !bytes.Equal(first.RequestHash, hash):
			return ErrKeyReused
		case first.ResponseStatus == nil:
			return ErrRequestRunning
		}
		earlier = &StoredAnswer{int(*first.ResponseStatus), first.ResponseBody}
		return nil
	})
	return id, earlier, err
}

// FinishRequest keeps the answer for a repeat, or forgets the request so that it can be tried again.
func (a *Accounts) FinishRequest(ctx context.Context, caller Principal, id string, answer StoredAnswer, keep bool) error {
	return a.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) error {
		queries, tenant := db.New(tx), caller.TenantID.String()
		if !keep {
			return queries.ForgetRequest(ctx, db.ForgetRequestParams{TenantID: tenant, ID: id})
		}
		return queries.FinishRequest(ctx, db.FinishRequestParams{
			TenantID: tenant, ID: id, ResponseStatus: int16(answer.Status), ResponseBody: answer.Body, At: a.clock.Now(),
		})
	})
}
