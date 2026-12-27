package services

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres/db"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/schema"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/auth/domain"
	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

// ProviderSignIn is a sign-in that continues at Google or Microsoft. Only the browser keeps it. It has
// either a workspace or an invitation.
type ProviderSignIn struct {
	Provider, Workspace, Invitation string
	Secrets                         ports.SignInSecrets
}

// Providers names the ones that are switched on.
func (a *Accounts) Providers() []string { return slices.Sorted(maps.Keys(a.providers)) }

// HasProvider reports whether one is switched on.
func (a *Accounts) HasProvider(name string) bool { return a.providers[name] != nil }

// StartAtProvider returns the address to continue at. An unknown workspace is found out only at the
// end, where it looks like any other failure.
func (a *Accounts) StartAtProvider(ctx context.Context, provider, workspace, invitationToken string) (string, ProviderSignIn, error) {
	chosen, ok := a.providers[provider]
	if !ok {
		return "", ProviderSignIn{}, ErrNoProvider
	}
	if invitationToken != "" {
		if _, _, err := a.Invitation(ctx, invitationToken); err != nil {
			return "", ProviderSignIn{}, err
		}
	}
	started := ProviderSignIn{Provider: provider, Workspace: workspace, Invitation: invitationToken, Secrets: domain.NewSignInSecrets()}
	address, err := chosen.Address(ctx, started.Secrets)
	if err != nil {
		return "", ProviderSignIn{}, fmt.Errorf("%w: %w", ErrProviderDown, err)
	}
	return address, started, nil
}

// FinishAtProvider signs the person in, or accepts their invitation, once the provider has confirmed
// who they are.
func (a *Accounts) FinishAtProvider(ctx context.Context, started ProviderSignIn, state, code, userAgent string) (Outcome, error) {
	chosen, ok := a.providers[started.Provider]
	if !ok || !IsSameSignIn(started, state) || code == "" {
		return Outcome{}, ErrSignInFailed
	}
	subject, err := chosen.Identify(ctx, code, started.Secrets)
	if errors.Is(err, ports.ErrIdentityRefused) {
		a.logger.WarnContext(ctx, "sign-in at a provider refused", "provider", started.Provider, "error", err)
		return Outcome{}, ErrSignInFailed
	}
	if err != nil {
		return Outcome{}, fmt.Errorf("%w: %w", ErrProviderDown, err)
	}
	if started.Invitation != "" {
		return a.acceptAtProvider(ctx, started, subject, userAgent)
	}
	return a.signInAtProvider(ctx, started, subject, userAgent)
}

// IsSameSignIn reports whether the browser that comes back is the one that started.
func IsSameSignIn(started ProviderSignIn, state string) bool {
	return started.Secrets.State != "" && subtle.ConstantTimeCompare([]byte(started.Secrets.State), []byte(state)) == 1
}

func (a *Accounts) signInAtProvider(ctx context.Context, started ProviderSignIn, subject, userAgent string) (outcome Outcome, err error) {
	tenantID, found, err := a.database.FindTenant(ctx, strings.ToLower(strings.TrimSpace(started.Workspace)))
	if err != nil {
		return Outcome{}, err
	}
	if !found {
		return Outcome{}, ErrSignInFailed
	}
	err = a.database.InTenant(ctx, tenantID, func(tx pgx.Tx) error {
		userID, err := db.New(tx).FindIdentity(ctx, db.FindIdentityParams{
			TenantID: tenantID.String(), Provider: started.Provider, Subject: subject,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSignInFailed
		}
		if err != nil {
			return fmt.Errorf("find identity: %w", err)
		}
		user, err := a.lock(ctx, tx, tenantID, userID)
		if err != nil {
			return err
		}
		if !user.maySignIn(a.clock.Now()) {
			return ErrSignInFailed
		}
		outcome, err = a.advance(ctx, tx, user, userAgent)
		return err
	})
	if err != nil {
		return Outcome{}, err
	}
	return outcome, nil
}

// acceptAtProvider links the account. This is the only place that does.
func (a *Accounts) acceptAtProvider(ctx context.Context, started ProviderSignIn, subject, userAgent string) (outcome Outcome, err error) {
	if _, _, err := a.Invitation(ctx, started.Invitation); err != nil {
		return Outcome{}, err
	}
	err = a.useLink(ctx, started.Invitation, invitation, func(tx pgx.Tx, user person) error {
		outcome, err = a.accept(ctx, tx, user, user.Name, nil, userAgent)
		if err != nil {
			return err
		}
		err := db.New(tx).AddIdentity(ctx, db.AddIdentityParams{
			TenantID: user.tenantID.String(), ID: uuid.NewV7().String(), UserID: user.ID, Provider: started.Provider, Subject: subject,
		})
		var problem *pgconn.PgError
		if errors.As(err, &problem) && problem.ConstraintName == "external_identities_tenant_id_provider_subject_key" {
			return ErrIdentityTaken
		}
		if err != nil {
			return fmt.Errorf("link identity: %w", err)
		}
		return a.record(ctx, tx, user.tenantID, &user.userID, schema.User, user.userID, "identity_linked")
	})
	if err != nil {
		return Outcome{}, err
	}
	return outcome, nil
}
