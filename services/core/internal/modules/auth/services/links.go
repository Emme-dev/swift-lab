package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres/db"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/schema"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/auth/domain"
	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

// Invitation returns the company and email address of an open invitation.
func (a *Accounts) Invitation(ctx context.Context, token string) (companyName, email string, err error) {
	tenantID, hash, ok := domain.ReadToken(token)
	if !ok {
		return "", "", ErrLinkNotValid
	}
	err = a.database.InTenant(ctx, tenantID, func(tx pgx.Tx) error {
		found, err := db.New(tx).GetInvitation(ctx, db.GetInvitationParams{TenantID: tenantID.String(), TokenHash: hash, At: a.clock.Now()})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrLinkNotValid
		}
		if err != nil {
			return fmt.Errorf("find invitation: %w", err)
		}
		companyName, email = found.CompanyName, found.Email
		return nil
	})
	return companyName, email, err
}

// AcceptInvitation sets the person's name and password, and signs them in.
func (a *Accounts) AcceptInvitation(ctx context.Context, token, name, password, userAgent string) (Outcome, error) {
	name, err := domain.NormalizeName(name)
	if err != nil {
		return Outcome{}, err
	}
	if err := domain.CheckNewPassword(password); err != nil {
		return Outcome{}, err
	}
	if _, _, err := a.Invitation(ctx, token); err != nil {
		return Outcome{}, err // Refused before the slow work.
	}
	var outcome Outcome
	hash, err := a.hash(ctx, password)
	if err != nil {
		return Outcome{}, err
	}
	err = a.useLink(ctx, token, invitation, func(tx pgx.Tx, user person) error {
		outcome, err = a.accept(ctx, tx, user, name, &hash, userAgent)
		return err
	})
	if err != nil {
		return Outcome{}, err
	}
	return outcome, nil
}

// accept makes an invited person active. Without a password, they sign in at a provider.
func (a *Accounts) accept(ctx context.Context, tx pgx.Tx, user person, name string, passwordHash *string, userAgent string) (Outcome, error) {
	if user.Status != invited {
		return Outcome{}, ErrLinkNotValid
	}
	err := db.New(tx).ActivateUser(ctx, db.ActivateUserParams{
		TenantID: user.tenantID.String(), ID: user.ID, Name: name, PasswordHash: passwordHash, At: a.clock.Now(),
	})
	if err != nil {
		return Outcome{}, fmt.Errorf("activate user: %w", err)
	}
	if err := a.record(ctx, tx, user.tenantID, &user.userID, schema.User, user.userID, "invitation_accepted"); err != nil {
		return Outcome{}, err
	}
	return a.advance(ctx, tx, user, userAgent)
}

func (a *Accounts) hash(ctx context.Context, password string) (hash string, err error) {
	if err := a.withPasswordCheck(ctx, func() { hash = domain.HashPassword(password) }); err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return hash, nil
}

// RequestPasswordReset always succeeds, and does its work after the answer. Neither the answer nor
// the time it takes shows whether the account exists.
func (a *Accounts) RequestPasswordReset(ctx context.Context, workspace, email string) {
	a.later(ctx, "send password reset", func(ctx context.Context) error {
		email, err := domain.NormalizeEmail(email)
		if err != nil {
			return nil
		}
		tenantID, found, err := a.database.FindTenant(ctx, strings.ToLower(strings.TrimSpace(workspace)))
		if err != nil || !found {
			return err
		}
		var message *ports.Email
		err = a.database.InTenant(ctx, tenantID, func(tx pgx.Tx) error {
			known, err := db.New(tx).GetUserByEmail(ctx, db.GetUserByEmailParams{TenantID: tenantID.String(), Email: email})
			if errors.Is(err, pgx.ErrNoRows) || err == nil && known.Status != active {
				return nil
			}
			if err != nil {
				return fmt.Errorf("find user: %w", err)
			}
			user, err := a.lock(ctx, tx, tenantID, known.ID)
			if err != nil {
				return err
			}
			if err := a.endTokens(ctx, tx, user, passwordReset); err != nil {
				return err
			}
			token, err := a.addToken(ctx, tx, user, passwordReset, domain.PasswordResetLifetime)
			if err != nil {
				return err
			}
			message = &ports.Email{
				To:      user.Email,
				Subject: "Reset your Swift Lab password",
				Text: fmt.Sprintf(`Hello %s,

Open this link to choose a new password:

%s/reset-password#%s

The link works once, for one hour. If you did not ask for it, ignore this email. Your password stays the same.
`, user.Name, a.publicURL, token),
			}
			return a.record(ctx, tx, tenantID, nil, schema.User, user.userID, "password_reset_requested")
		})
		if err != nil || message == nil {
			return err
		}
		return a.mailer.Send(ctx, *message)
	})
}

// ResetPassword sets a new password and ends every session. Two-factor sign-in stays on.
func (a *Accounts) ResetPassword(ctx context.Context, token, password string) error {
	if err := domain.CheckNewPassword(password); err != nil {
		return err
	}
	tenantID, tokenHash, ok := domain.ReadToken(token)
	if !ok {
		return ErrLinkNotValid
	}
	err := a.database.InTenant(ctx, tenantID, func(tx pgx.Tx) error {
		_, found, err := a.openToken(ctx, tx, tenantID, passwordReset, tokenHash)
		if err == nil && !found {
			return ErrLinkNotValid // Refused before the slow work.
		}
		return err
	})
	if err != nil {
		return err
	}
	hash, err := a.hash(ctx, password)
	if err != nil {
		return err
	}
	return a.useLink(ctx, token, passwordReset, func(tx pgx.Tx, user person) error {
		if user.Status != active {
			return ErrLinkNotValid
		}
		err := db.New(tx).SetPassword(ctx, db.SetPasswordParams{TenantID: user.tenantID.String(), ID: user.ID, PasswordHash: &hash, At: a.clock.Now()})
		if err != nil {
			return fmt.Errorf("save password: %w", err)
		}
		if err := a.endSessions(ctx, tx, user); err != nil {
			return err
		}
		if err := a.endTokens(ctx, tx, user, challenge); err != nil {
			return err
		}
		return a.record(ctx, tx, user.tenantID, &user.userID, schema.User, user.userID, "password_reset")
	})
}

// useLink uses the link, and runs work in the same transaction.
func (a *Accounts) useLink(ctx context.Context, token, purpose string, work func(tx pgx.Tx, user person) error) error {
	tenantID, tokenHash, ok := domain.ReadToken(token)
	if !ok {
		return ErrLinkNotValid
	}
	return a.database.InTenant(ctx, tenantID, func(tx pgx.Tx) error {
		found, ok, err := a.openToken(ctx, tx, tenantID, purpose, tokenHash)
		if err != nil {
			return err
		}
		if !ok {
			return ErrLinkNotValid
		}
		user, err := a.lock(ctx, tx, tenantID, found.UserID)
		if err != nil {
			return err
		}
		if used, err := a.useToken(ctx, tx, tenantID, found.ID); err != nil || !used {
			return errors.Join(err, ErrLinkNotValid)
		}
		return work(tx, user)
	})
}
