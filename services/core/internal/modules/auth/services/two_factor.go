package services

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres/db"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/schema"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/auth/domain"
)

// EnterCode finishes sign-in with a one-time code.
func (a *Accounts) EnterCode(ctx context.Context, token, code, userAgent string) (Outcome, error) {
	return a.finish(ctx, token, userAgent, func(tx pgx.Tx, user person) (bool, error) {
		secret, err := a.secrets.Open(user.TotpSecret, user.tenantID, user.userID)
		if err != nil {
			return false, err
		}
		step, ok := domain.MatchCode(secret, code, a.clock.Now(), user.TotpLastStep)
		if !ok {
			return false, nil
		}
		return true, a.setTwoFactor(ctx, tx, user, db.SetTwoFactorParams{
			TotpSecret: user.TotpSecret, TotpEnabledAt: user.TotpEnabledAt, TotpLastStep: &step,
		})
	})
}

// EnterRecoveryCode finishes sign-in with a recovery code, which then stops working.
func (a *Accounts) EnterRecoveryCode(ctx context.Context, token, code, userAgent string) (Outcome, error) {
	return a.finish(ctx, token, userAgent, func(tx pgx.Tx, user person) (bool, error) {
		rows, err := db.New(tx).UseRecoveryCode(ctx, db.UseRecoveryCodeParams{
			At: a.clock.Now(), TenantID: user.tenantID.String(), UserID: user.ID, CodeHash: domain.HashRecoveryCode(code),
		})
		if err != nil {
			return false, fmt.Errorf("use recovery code: %w", err)
		}
		if rows != 1 {
			return false, nil
		}
		return true, a.record(ctx, tx, user.tenantID, &user.userID, schema.User, user.userID, "recovery_code_used")
	})
}

// finish starts a session when check accepts the second factor, and counts a failure when it does not.
func (a *Accounts) finish(ctx context.Context, token, userAgent string, check func(pgx.Tx, person) (bool, error)) (Outcome, error) {
	var outcome Outcome
	refused, locked := false, false
	var failed person
	err := a.inChallenge(ctx, token, func(tx pgx.Tx, user person, tokenID string) error {
		if user.TotpEnabledAt == nil {
			return ErrSignInFailed
		}
		accepted, err := check(tx, user)
		if err != nil {
			return err
		}
		if !accepted {
			refused, failed = true, user
			locked, err = a.countFailure(ctx, tx, user)
			return err
		}
		if used, err := a.useToken(ctx, tx, user.tenantID, tokenID); err != nil || !used {
			return errors.Join(err, ErrSignInFailed)
		}
		outcome, err = a.startSession(ctx, tx, user, userAgent)
		return err
	})
	if err != nil {
		return Outcome{}, err
	}
	if locked {
		a.sendLocked(ctx, failed.tenantID, failed.ID)
	}
	if refused {
		return Outcome{}, ErrSignInFailed
	}
	return outcome, nil
}

// inChallenge runs work for the person whose password was accepted a moment ago.
func (a *Accounts) inChallenge(ctx context.Context, token string, work func(tx pgx.Tx, user person, tokenID string) error) error {
	tenantID, hash, ok := domain.ReadToken(token)
	if !ok {
		return ErrSignInFailed
	}
	return a.database.InTenant(ctx, tenantID, func(tx pgx.Tx) error {
		found, ok, err := a.openToken(ctx, tx, tenantID, challenge, hash)
		if err != nil {
			return err
		}
		if !ok {
			return ErrSignInFailed
		}
		user, err := a.lock(ctx, tx, tenantID, found.UserID)
		if err != nil {
			return err
		}
		if !user.maySignIn(a.clock.Now()) {
			return ErrSignInFailed
		}
		return work(tx, user, found.ID)
	})
}

// Setup is shown once, to add Swift Lab to an authenticator app.
type Setup struct{ Secret, URI string }

// StartSetup makes a new secret for the person signing in. It counts only once a code confirms it.
func (a *Accounts) StartSetup(ctx context.Context, token string) (setup Setup, err error) {
	err = a.inChallenge(ctx, token, func(tx pgx.Tx, user person, _ string) (err error) {
		setup, err = a.newSecret(ctx, tx, user)
		return err
	})
	return setup, err
}

// StartOwnSetup does the same for someone who is signed in.
func (a *Accounts) StartOwnSetup(ctx context.Context, caller Principal) (setup Setup, err error) {
	err = a.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) error {
		user, err := a.lock(ctx, tx, caller.TenantID, caller.UserID.String())
		if err != nil {
			return err
		}
		setup, err = a.newSecret(ctx, tx, user)
		return err
	})
	return setup, err
}

func (a *Accounts) newSecret(ctx context.Context, tx pgx.Tx, user person) (Setup, error) {
	if user.TotpEnabledAt != nil {
		return Setup{}, ErrTwoFactorIsOn
	}
	secret := domain.NewTwoFactorSecret()
	err := a.setTwoFactor(ctx, tx, user, db.SetTwoFactorParams{TotpSecret: a.secrets.Seal(secret, user.tenantID, user.userID)})
	if err != nil {
		return Setup{}, err
	}
	text, uri := domain.ShowSecret(secret, user.Email)
	return Setup{text, uri}, nil
}

// ConfirmSetup switches two-factor sign-in on and starts the session. The recovery codes are
// returned once and never again.
func (a *Accounts) ConfirmSetup(ctx context.Context, token, code, userAgent string) (outcome Outcome, codes []string, err error) {
	err = a.inChallenge(ctx, token, func(tx pgx.Tx, user person, tokenID string) (err error) {
		if codes, err = a.confirm(ctx, tx, user, code); err != nil {
			return err
		}
		if used, err := a.useToken(ctx, tx, user.tenantID, tokenID); err != nil || !used {
			return errors.Join(err, ErrSignInFailed)
		}
		outcome, err = a.startSession(ctx, tx, user, userAgent)
		return err
	})
	if err != nil {
		return Outcome{}, nil, err
	}
	return outcome, codes, nil
}

// ConfirmOwnSetup does the same for someone who is signed in.
func (a *Accounts) ConfirmOwnSetup(ctx context.Context, caller Principal, code string) (codes []string, err error) {
	err = a.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) error {
		user, err := a.lock(ctx, tx, caller.TenantID, caller.UserID.String())
		if err != nil {
			return err
		}
		codes, err = a.confirm(ctx, tx, user, code)
		return err
	})
	if err != nil {
		return nil, err
	}
	return codes, nil
}

func (a *Accounts) confirm(ctx context.Context, tx pgx.Tx, user person, code string) ([]string, error) {
	if user.TotpEnabledAt != nil {
		return nil, ErrTwoFactorIsOn
	}
	if user.TotpSecret == nil {
		return nil, ErrWrongCode
	}
	secret, err := a.secrets.Open(user.TotpSecret, user.tenantID, user.userID)
	if err != nil {
		return nil, err
	}
	now := a.clock.Now()
	step, ok := domain.MatchCode(secret, code, now, nil)
	if !ok {
		return nil, ErrWrongCode
	}
	err = a.setTwoFactor(ctx, tx, user, db.SetTwoFactorParams{TotpSecret: user.TotpSecret, TotpEnabledAt: &now, TotpLastStep: &step})
	if err != nil {
		return nil, err
	}

	queries := db.New(tx)
	err = queries.DeleteRecoveryCodes(ctx, db.DeleteRecoveryCodesParams{TenantID: user.tenantID.String(), UserID: user.ID})
	if err != nil {
		return nil, fmt.Errorf("delete recovery codes: %w", err)
	}
	codes, hashes := domain.NewRecoveryCodes()
	for _, hash := range hashes {
		err := queries.AddRecoveryCode(ctx, db.AddRecoveryCodeParams{
			TenantID: user.tenantID.String(), ID: uuid.NewV7().String(), UserID: user.ID, CodeHash: hash,
		})
		if err != nil {
			return nil, fmt.Errorf("add recovery code: %w", err)
		}
	}
	return codes, a.record(ctx, tx, user.tenantID, &user.userID, schema.User, user.userID, "two_factor_enabled")
}

func (a *Accounts) setTwoFactor(ctx context.Context, tx pgx.Tx, user person, values db.SetTwoFactorParams) error {
	values.TenantID, values.ID, values.At = user.tenantID.String(), user.ID, a.clock.Now()
	if err := db.New(tx).SetTwoFactor(ctx, values); err != nil {
		return fmt.Errorf("save two-factor settings: %w", err)
	}
	return nil
}

// ResetTwoFactor removes another person's lost device and ends their sessions. An admin cannot do
// this for themselves, so the last admin always needs an operator.
func (a *Accounts) ResetTwoFactor(ctx context.Context, caller Principal, userID uuid.UUID) error {
	if err := caller.RequireAdmin(); err != nil {
		return err
	}
	if userID == caller.UserID {
		return ErrOwnTwoFactor
	}
	return a.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) error {
		// Two admins who reset each other at the same moment must not both succeed.
		admins, err := db.New(tx).LockAdmins(ctx, caller.TenantID.String())
		if err != nil {
			return fmt.Errorf("read admins: %w", err)
		}
		if !slices.ContainsFunc(admins, func(admin db.LockAdminsRow) bool {
			return admin.ID == caller.UserID.String() && admin.Status == active && admin.TotpEnabledAt != nil
		}) {
			return ErrNotAllowed
		}
		user, err := a.lock(ctx, tx, caller.TenantID, userID.String())
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNoSuchUser
		}
		if err != nil {
			return err
		}
		actor := caller.UserID.String()
		return a.removeTwoFactor(ctx, tx, user, schema.ActorTypePerson, actor)
	})
}

// ResetLastAdmin is for operators. It works only when no other admin could do it, and the caller
// must have checked the person's identity.
func (a *Accounts) ResetLastAdmin(ctx context.Context, operatorID, tenantID uuid.UUID, email string) error {
	email, err := domain.NormalizeEmail(email)
	if err != nil {
		return err
	}
	return a.database.InTenant(ctx, tenantID, func(tx pgx.Tx) error {
		admins, err := db.New(tx).LockAdmins(ctx, tenantID.String())
		if err != nil {
			return fmt.Errorf("read admins: %w", err)
		}
		target := slices.IndexFunc(admins, func(admin db.LockAdminsRow) bool { return admin.Email == email && admin.Status == active })
		if target < 0 {
			return ErrNoSuchUser
		}
		for i, admin := range admins {
			if i != target && admin.Status == active && admin.TotpEnabledAt != nil {
				return ErrAnotherAdmin
			}
		}
		user, err := a.lock(ctx, tx, tenantID, admins[target].ID)
		if err != nil {
			return err
		}
		return a.removeTwoFactor(ctx, tx, user, schema.Operator, operatorID.String())
	})
}

func (a *Accounts) removeTwoFactor(ctx context.Context, tx pgx.Tx, user person, actorType schema.ActorType, actorID string) error {
	if user.TotpEnabledAt == nil {
		return ErrTwoFactorIsOff
	}
	if err := a.setTwoFactor(ctx, tx, user, db.SetTwoFactorParams{}); err != nil {
		return err
	}
	err := db.New(tx).DeleteRecoveryCodes(ctx, db.DeleteRecoveryCodesParams{TenantID: user.tenantID.String(), UserID: user.ID})
	if err != nil {
		return fmt.Errorf("delete recovery codes: %w", err)
	}
	if err := a.endSessions(ctx, tx, user); err != nil {
		return err
	}
	if err := a.endTokens(ctx, tx, user, challenge); err != nil {
		return err
	}
	return a.events.Record(ctx, tx, user.tenantID, schema.DomainEventData{
		Action: "two_factor_reset", ActorType: actorType, ActorID: &actorID,
		SubjectType: schema.User, SubjectID: user.ID,
	})
}
