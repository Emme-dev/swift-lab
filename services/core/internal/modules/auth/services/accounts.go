package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres/db"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/schema"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/auth/domain"
	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

// What a caller may be told. ErrSignInFailed never says which part was wrong.
// LockedError says that too many attempts were wrong. Only someone whose password was accepted sees it (API-28).
type LockedError struct{ Remaining time.Duration }

func (e *LockedError) Error() string { return "the account is locked" }

var (
	ErrSignInFailed    = errors.New("sign-in failed")
	ErrNotSignedIn     = errors.New("not signed in")
	ErrLinkNotValid    = errors.New("the link is not valid")
	ErrWrongCode       = errors.New("the code is wrong")
	ErrTwoFactorIsOn   = errors.New("two-factor sign-in is already on")
	ErrTwoFactorIsOff  = errors.New("two-factor sign-in is not on")
	ErrNotAllowed      = errors.New("not allowed")
	ErrTwoFactorNeeded = errors.New("a tenant admin needs two-factor sign-in")
	ErrOwnTwoFactor    = errors.New("another admin must reset your two-factor sign-in")
	ErrAnotherAdmin    = errors.New("another admin of this workspace can do this")
	ErrNoSuchUser      = errors.New("no such user")
	ErrEmailTaken      = errors.New("another user has this email address")
	ErrNoDepartment    = errors.New("no such department")
	ErrLastAdmin       = errors.New("this is the last active tenant admin")
	ErrWrongState      = errors.New("not possible in the current state")
	ErrWrongPassword   = errors.New("the current password is wrong")
	ErrTimeZone        = errors.New("unknown time zone")
	ErrRequestRunning  = errors.New("the first request with this key is still running")
	ErrKeyReused       = errors.New("this key was used for another request")
	ErrNoWorkspace     = errors.New("no active workspace has this address")
	ErrNoProvider      = errors.New("this way to sign in is not switched on")
	ErrProviderDown    = errors.New("the provider cannot be used now")
	ErrCancelled       = errors.New("the person cancelled at the provider")
	ErrIdentityTaken   = errors.New("another user of this workspace has this account")
)

// Statuses of a sign-in, as in the contract.
const (
	SignedIn               = "signed_in"
	TwoFactorRequired      = "two_factor_required"
	TwoFactorSetupRequired = "two_factor_setup_required"
)

const (
	passwordReset = "password_reset"
	challenge     = "sign_in_challenge"

	active = "active"

	// Each password check uses 64 MB of memory, so only a few run at once.
	passwordChecks = 4
	backgroundTime = 30 * time.Second
)

// Database runs work for one tenant, and finds a tenant by its workspace address.
type Database interface {
	InTenant(ctx context.Context, tenantID uuid.UUID, work func(pgx.Tx) error) error
	FindTenant(ctx context.Context, address string) (uuid.UUID, bool, error)
}

// Accounts manages people: how they sign in, and what an admin may change about them.
type Accounts struct {
	database  Database
	clock     ports.Clock
	events    Recorder
	mailer    ports.Mailer
	secrets   *domain.SecretBox
	providers map[string]ports.IdentityProvider
	publicURL string
	invites   *Invitations
	logger    *slog.Logger

	checks     chan struct{}
	background sync.WaitGroup
}

// NewAccounts connects the parts. Call Close before the database closes.
func NewAccounts(database Database, clock ports.Clock, events Recorder, mailer ports.Mailer, secrets *domain.SecretBox, providers map[string]ports.IdentityProvider, publicURL string, logger *slog.Logger) *Accounts {
	return &Accounts{
		database: database, clock: clock, events: events, mailer: mailer, secrets: secrets, providers: providers,
		publicURL: strings.TrimRight(publicURL, "/"), logger: logger,
		invites: NewInvitations(clock, events, publicURL),
		checks:  make(chan struct{}, passwordChecks),
	}
}

// PublicURL is the address of the web app, without a slash at the end.
func (a *Accounts) PublicURL() string { return a.publicURL }

// Close waits for work that continues after an answer, such as sending email.
func (a *Accounts) Close() { a.background.Wait() }

// later runs work after the answer, so that the time an answer takes does not show what was done.
func (a *Accounts) later(ctx context.Context, what string, work func(context.Context) error) {
	a.background.Go(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), backgroundTime)
		defer cancel()
		if err := work(ctx); err != nil {
			a.logger.ErrorContext(ctx, what, "error", err)
		}
	})
}

// Runs the slow password work while holding neither a database connection nor a lock.
func (a *Accounts) withPasswordCheck(ctx context.Context, work func()) error {
	select {
	case a.checks <- struct{}{}:
		defer func() { <-a.checks }()
		work()
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// person is a user whose row is locked for this transaction.
type person struct {
	db.LockUserRow
	tenantID, userID uuid.UUID
}

func (a *Accounts) lock(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, userID string) (person, error) {
	row, err := db.New(tx).LockUser(ctx, db.LockUserParams{TenantID: tenantID.String(), ID: userID})
	if err != nil {
		return person{}, fmt.Errorf("lock user: %w", err)
	}
	id, err := uuid.Parse(row.ID)
	if err != nil {
		return person{}, fmt.Errorf("read user ID: %w", err)
	}
	return person{row, tenantID, id}, nil
}

func (p person) maySignIn(now time.Time) bool {
	return p.Status == active && !domain.IsLocked(p.LockedUntil, now)
}

// record saves an event about a person's account. With no actor, the system is the actor.
func (a *Accounts) record(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, actor *uuid.UUID, subject schema.PurpleSubjectType, id uuid.UUID, action string) error {
	data := schema.DomainEventData{Action: action, ActorType: schema.System, SubjectType: subject, SubjectID: id.String()}
	if actor != nil {
		text := actor.String()
		data.ActorType, data.ActorID = schema.ActorTypePerson, &text
	}
	return a.events.Record(ctx, tx, tenantID, data)
}

func (a *Accounts) endTokens(ctx context.Context, tx pgx.Tx, user person, purpose string) error {
	err := db.New(tx).EndOneTimeTokens(ctx, db.EndOneTimeTokensParams{
		At: a.clock.Now(), TenantID: user.tenantID.String(), UserID: user.ID, Purpose: purpose,
	})
	if err != nil {
		return fmt.Errorf("end %s tokens: %w", purpose, err)
	}
	return nil
}

func (a *Accounts) endSessions(ctx context.Context, tx pgx.Tx, user person) error {
	err := db.New(tx).EndSessionsOfUser(ctx, db.EndSessionsOfUserParams{At: a.clock.Now(), TenantID: user.tenantID.String(), UserID: user.ID})
	if err != nil {
		return fmt.Errorf("end sessions: %w", err)
	}
	return nil
}

// useToken marks a token as used. Only one caller can succeed.
func (a *Accounts) useToken(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, id string) (bool, error) {
	rows, err := db.New(tx).UseToken(ctx, db.UseTokenParams{At: a.clock.Now(), TenantID: tenantID.String(), ID: id})
	if err != nil {
		return false, fmt.Errorf("use token: %w", err)
	}
	return rows == 1, nil
}

// openToken finds a token that can still be used.
func (a *Accounts) openToken(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, purpose string, hash []byte) (db.GetOpenTokenRow, bool, error) {
	token, err := db.New(tx).GetOpenToken(ctx, db.GetOpenTokenParams{
		TenantID: tenantID.String(), Purpose: purpose, TokenHash: hash, At: a.clock.Now(),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return db.GetOpenTokenRow{}, false, nil
	}
	if err != nil {
		return db.GetOpenTokenRow{}, false, fmt.Errorf("find token: %w", err)
	}
	return token, true, nil
}

func (a *Accounts) addToken(ctx context.Context, tx pgx.Tx, user person, purpose string, lifetime time.Duration) (string, error) {
	token, hash := domain.NewToken(user.tenantID)
	err := db.New(tx).AddOneTimeToken(ctx, db.AddOneTimeTokenParams{
		TenantID: user.tenantID.String(), ID: uuid.NewV7().String(), UserID: user.ID,
		Purpose: purpose, TokenHash: hash, ExpiresAt: a.clock.Now().Add(lifetime),
	})
	if err != nil {
		return "", fmt.Errorf("add token: %w", err)
	}
	return token, nil
}
