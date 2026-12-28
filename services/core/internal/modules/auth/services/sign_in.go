package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres/db"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/schema"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/auth/domain"
	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

// Outcome says what comes next. It holds new cookies: a session, or a challenge for the next step.
type Outcome struct {
	Status    string
	Session   *Tokens
	Challenge string
}

// Tokens are a session's two secrets. Only the browser keeps them.
type Tokens struct{ Access, Refresh string }

// CompanyName shows whose workspace has this address, before anyone signs in (API-27).
func (a *Accounts) CompanyName(ctx context.Context, address string) (name string, err error) {
	tenantID, found, err := a.database.FindTenant(ctx, strings.ToLower(strings.TrimSpace(address)))
	if err != nil {
		return "", err
	}
	if !found {
		return "", ErrNoWorkspace
	}
	err = a.database.InTenant(ctx, tenantID, func(tx pgx.Tx) (err error) {
		name, err = db.New(tx).GetTenantName(ctx, tenantID.String())
		return err
	})
	if err != nil {
		return "", fmt.Errorf("read company name: %w", err)
	}
	return name, nil
}

// SignIn checks a password. An unknown workspace, an unknown email, a wrong password and a locked
// account do the same slow work and give the same error.
func (a *Accounts) SignIn(ctx context.Context, workspace, email, password, userAgent string) (Outcome, error) {
	tenantID, found, err := a.database.FindTenant(ctx, strings.ToLower(strings.TrimSpace(workspace)))
	if err != nil {
		return Outcome{}, err
	}
	var user db.GetUserByEmailRow
	if email, invalid := domain.NormalizeEmail(email); found && invalid == nil {
		err := a.database.InTenant(ctx, tenantID, func(tx pgx.Tx) (err error) {
			user, err = db.New(tx).GetUserByEmail(ctx, db.GetUserByEmailParams{TenantID: tenantID.String(), Email: email})
			return err
		})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return Outcome{}, fmt.Errorf("find user: %w", err)
		}
	}
	if user.Status != active || domain.IsLocked(user.LockedUntil, a.clock.Now()) {
		user.PasswordHash = nil
	}

	var matches bool
	var broken error
	err = a.withPasswordCheck(ctx, func() { matches, broken = domain.PasswordMatches(user.PasswordHash, password) })
	if err := errors.Join(err, broken); err != nil {
		return Outcome{}, fmt.Errorf("check password: %w", err)
	}
	if user.PasswordHash == nil {
		return Outcome{}, ErrSignInFailed
	}

	var outcome Outcome
	refused, locked := false, false
	err = a.database.InTenant(ctx, tenantID, func(tx pgx.Tx) error {
		person, err := a.lock(ctx, tx, tenantID, user.ID)
		if err != nil {
			return err
		}
		// Things may have changed during the check: a lock, a new password or a deactivation.
		if !person.maySignIn(a.clock.Now()) || person.PasswordHash == nil || *person.PasswordHash != *user.PasswordHash {
			refused = true
			return nil
		}
		if !matches {
			refused = true
			locked, _, err = a.countFailure(ctx, tx, person)
			return err
		}
		outcome, err = a.advance(ctx, tx, person, userAgent)
		return err
	})
	if err != nil {
		return Outcome{}, err
	}
	if locked {
		a.sendLocked(ctx, tenantID, user.ID)
	}
	if refused {
		return Outcome{}, ErrSignInFailed
	}
	return outcome, nil
}

// countFailure must be saved, so the caller may not undo its transaction afterwards.
func (a *Accounts) countFailure(ctx context.Context, tx pgx.Tx, user person) (locked bool, until *time.Time, err error) {
	now := a.clock.Now()
	failures, until, locked := domain.AddFailure(user.FailedSignIns, user.LockedUntil, now)
	err = db.New(tx).SetSignInFailures(ctx, db.SetSignInFailuresParams{
		TenantID: user.tenantID.String(), ID: user.ID, FailedSignIns: failures, LockedUntil: until, At: now,
	})
	if err != nil {
		return false, nil, fmt.Errorf("count failure: %w", err)
	}
	if err := a.record(ctx, tx, user.tenantID, nil, schema.User, user.userID, "sign_in_failed"); err != nil {
		return false, nil, err
	}
	if locked {
		err = a.record(ctx, tx, user.tenantID, nil, schema.User, user.userID, "locked")
	}
	return locked, until, err
}

// sendLocked tells the person, once the lock is saved.
func (a *Accounts) sendLocked(ctx context.Context, tenantID uuid.UUID, userID string) {
	a.later(ctx, "send lockout email", func(ctx context.Context) error {
		var user person
		err := a.database.InTenant(ctx, tenantID, func(tx pgx.Tx) (err error) {
			user, err = a.lock(ctx, tx, tenantID, userID)
			return err
		})
		if err != nil {
			return err
		}
		return a.mailer.Send(ctx, ports.Email{
			To:      user.Email,
			Subject: "Your Swift Lab account is locked for 15 minutes",
			Text: fmt.Sprintf(`Hello %s,

Someone entered a wrong password or code ten times, so nobody can sign in to your account for the next 15 minutes.

If it was not you, reset your password.
`, user.Name),
		})
	})
}

// advance continues after a correct password or an accepted invitation.
func (a *Accounts) advance(ctx context.Context, tx pgx.Tx, user person, userAgent string) (Outcome, error) {
	status := TwoFactorRequired
	if user.TotpEnabledAt == nil {
		isAdmin, err := db.New(tx).HasRole(ctx, db.HasRoleParams{TenantID: user.tenantID.String(), UserID: user.ID, Role: domain.TenantAdmin})
		if err != nil {
			return Outcome{}, fmt.Errorf("read role: %w", err)
		}
		if !isAdmin {
			return a.startSession(ctx, tx, user, userAgent)
		}
		status = TwoFactorSetupRequired
	}
	token, err := a.addToken(ctx, tx, user, challenge, domain.ChallengeLifetime)
	return Outcome{Status: status, Challenge: token}, err
}

func (a *Accounts) startSession(ctx context.Context, tx pgx.Tx, user person, userAgent string) (Outcome, error) {
	now, id, queries := a.clock.Now(), uuid.NewV7(), db.New(tx)
	access, accessHash := domain.NewToken(user.tenantID)
	refresh, refreshHash := domain.NewToken(user.tenantID)
	var agent *string
	if userAgent = strings.ToValidUTF8(strings.ReplaceAll(userAgent, "\x00", ""), ""); userAgent != "" {
		agent = &userAgent
	}
	err := queries.AddSession(ctx, db.AddSessionParams{
		TenantID: user.tenantID.String(), ID: id.String(), UserID: user.ID,
		AccessHash: accessHash, AccessExpiresAt: now.Add(domain.AccessLifetime), RefreshHash: refreshHash,
		LastSeenAt: now, ExpiresAt: now.Add(domain.SessionLifetime), UserAgent: agent,
	})
	if err != nil {
		return Outcome{}, fmt.Errorf("add session: %w", err)
	}
	err = queries.SetSignInFailures(ctx, db.SetSignInFailuresParams{TenantID: user.tenantID.String(), ID: user.ID, At: now})
	if err != nil {
		return Outcome{}, fmt.Errorf("clear failures: %w", err)
	}
	if err := a.record(ctx, tx, user.tenantID, &user.userID, schema.Session, id, "signed_in"); err != nil {
		return Outcome{}, err
	}
	return Outcome{Status: SignedIn, Session: &Tokens{access, refresh}}, nil
}
