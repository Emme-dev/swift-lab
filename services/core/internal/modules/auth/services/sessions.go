package services

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"slices"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres/db"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/schema"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/auth/domain"
)

// Role is a built-in role, and the department that limits it.
type Role = domain.Role

// Principal is the signed-in person behind a request, read from the database each time.
type Principal struct {
	TenantID, UserID, SessionID                 uuid.UUID
	TenantName, Kind, Email, UserName, TimeZone string
	Roles                                       []Role
	HasTwoFactor                                bool
	IdleExpiresAt, ExpiresAt                    time.Time
}

// RoleNames returns each role without its limits.
func (p Principal) RoleNames() []string {
	names := make([]string, len(p.Roles))
	for i, role := range p.Roles {
		names[i] = role.Name
	}
	return names
}

// Has reports whether the person holds a role.
func (p Principal) Has(role string) bool {
	return slices.Contains(p.RoleNames(), role)
}

// RequireAdmin allows a tenant admin who has two-factor sign-in.
func (p Principal) RequireAdmin() error {
	if p.Kind != domain.Staff || !p.Has(domain.TenantAdmin) {
		return ErrNotAllowed
	}
	if !p.HasTwoFactor {
		return ErrTwoFactorNeeded
	}
	return nil
}

// Authenticate finds the person behind an access token. Automatic checks are not activity, or an open
// tab would never sign out.
func (a *Accounts) Authenticate(ctx context.Context, token string, isActivity bool) (Principal, error) {
	tenantID, hash, ok := domain.ReadToken(token)
	if !ok {
		return Principal{}, ErrNotSignedIn
	}
	var caller Principal
	err := a.database.InTenant(ctx, tenantID, func(tx pgx.Tx) (err error) {
		caller, err = a.principal(ctx, tx, tenantID, hash)
		if err != nil || !isActivity {
			return err
		}
		// Writing once a minute is exact enough for a limit of an hour.
		now := a.clock.Now()
		if caller.IdleExpiresAt.Sub(now) > domain.SessionIdleLimit-time.Minute {
			return nil
		}
		err = db.New(tx).TouchSession(ctx, db.TouchSessionParams{At: now, TenantID: tenantID.String(), ID: caller.SessionID.String()})
		if err != nil {
			return fmt.Errorf("note activity: %w", err)
		}
		caller.IdleExpiresAt = now.Add(domain.SessionIdleLimit)
		return nil
	})
	if err != nil {
		return Principal{}, err
	}
	return caller, nil
}

func (a *Accounts) principal(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, accessHash []byte) (Principal, error) {
	now, queries := a.clock.Now(), db.New(tx)
	row, err := queries.GetSessionByAccess(ctx, db.GetSessionByAccessParams{
		TenantID: tenantID.String(), AccessHash: accessHash, At: now, IdleSince: now.Add(-domain.SessionIdleLimit),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Principal{}, ErrNotSignedIn
	}
	if err != nil {
		return Principal{}, fmt.Errorf("read session: %w", err)
	}
	sessionID, sessionErr := uuid.Parse(row.ID)
	userID, userErr := uuid.Parse(row.UserID)
	if err := errors.Join(sessionErr, userErr); err != nil {
		return Principal{}, fmt.Errorf("read session: %w", err)
	}
	held, err := queries.ListRoleAssignments(ctx, db.ListRoleAssignmentsParams{TenantID: tenantID.String(), UserID: row.UserID})
	if err != nil {
		return Principal{}, fmt.Errorf("read roles: %w", err)
	}
	roles := make([]Role, len(held))
	for i, role := range held {
		roles[i] = Role{Name: role.Role, DepartmentID: role.DepartmentID}
	}
	return Principal{
		TenantID: tenantID, UserID: userID, SessionID: sessionID,
		TenantName: row.TenantName, Kind: row.Kind, Email: row.Email, UserName: row.Name, TimeZone: row.TimeZone,
		Roles: roles, HasTwoFactor: row.TotpEnabledAt != nil,
		IdleExpiresAt: row.LastSeenAt.Add(domain.SessionIdleLimit), ExpiresAt: row.ExpiresAt,
	}, nil
}

// Refresh replaces both tokens of a session. An old refresh token means that someone copied it, so
// the session ends for everyone who has it.
func (a *Accounts) Refresh(ctx context.Context, token string) (Tokens, Principal, error) {
	tenantID, hash, ok := domain.ReadToken(token)
	if !ok {
		return Tokens{}, Principal{}, ErrNotSignedIn
	}
	var tokens Tokens
	var caller Principal
	reused := false
	err := a.database.InTenant(ctx, tenantID, func(tx pgx.Tx) error {
		now, queries := a.clock.Now(), db.New(tx)
		session, err := queries.LockSessionByRefresh(ctx, db.LockSessionByRefreshParams{TenantID: tenantID.String(), RefreshHash: hash})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotSignedIn
		}
		if err != nil {
			return fmt.Errorf("find session: %w", err)
		}
		if subtle.ConstantTimeCompare(session.RefreshHash, hash) != 1 {
			reused = true
			return a.endReused(ctx, tx, tenantID, session.ID)
		}
		var accessHash, refreshHash []byte
		tokens.Access, accessHash = domain.NewToken(tenantID)
		tokens.Refresh, refreshHash = domain.NewToken(tenantID)
		err = queries.RenewSession(ctx, db.RenewSessionParams{
			TenantID: tenantID.String(), ID: session.ID, At: now,
			AccessHash: accessHash, AccessExpiresAt: now.Add(domain.AccessLifetime), RefreshHash: refreshHash,
		})
		if err != nil {
			return fmt.Errorf("renew session: %w", err)
		}
		// Refuses a session that is over, and a person who may no longer sign in.
		caller, err = a.principal(ctx, tx, tenantID, accessHash)
		return err
	})
	if err != nil {
		return Tokens{}, Principal{}, err
	}
	if reused {
		return Tokens{}, Principal{}, ErrNotSignedIn
	}
	return tokens, caller, nil
}

func (a *Accounts) endReused(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, id string) error {
	sessionID, err := uuid.Parse(id)
	if err != nil {
		return fmt.Errorf("read session ID: %w", err)
	}
	if err := db.New(tx).EndSession(ctx, db.EndSessionParams{At: a.clock.Now(), TenantID: tenantID.String(), ID: id}); err != nil {
		return fmt.Errorf("end session: %w", err)
	}
	return a.record(ctx, tx, tenantID, nil, schema.Session, sessionID, "ended_after_token_reuse")
}

// SignOut ends this session, or every session of the person.
func (a *Accounts) SignOut(ctx context.Context, caller Principal, everywhere bool) error {
	return a.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) error {
		if everywhere {
			user, err := a.lock(ctx, tx, caller.TenantID, caller.UserID.String())
			if err != nil {
				return err
			}
			if err := a.endSessions(ctx, tx, user); err != nil {
				return err
			}
			return a.record(ctx, tx, caller.TenantID, &caller.UserID, schema.User, caller.UserID, "signed_out_everywhere")
		}
		err := db.New(tx).EndSession(ctx, db.EndSessionParams{At: a.clock.Now(), TenantID: caller.TenantID.String(), ID: caller.SessionID.String()})
		if err != nil {
			return fmt.Errorf("end session: %w", err)
		}
		return a.record(ctx, tx, caller.TenantID, &caller.UserID, schema.Session, caller.SessionID, "signed_out")
	})
}
