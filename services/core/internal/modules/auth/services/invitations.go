// Package services is the public interface of the auth module.
package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres/db"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/schema"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/auth/domain"
	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

// ErrNoOpenInvitation means that no invited tenant admin has this email address.
var ErrNoOpenInvitation = errors.New("no invited admin has this email address")

const (
	invitation  = "invitation"
	tenantAdmin = domain.TenantAdmin
)

// Recorder saves an event in the transaction of the change it describes.
type Recorder interface {
	Record(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, data schema.DomainEventData) error
}

// Invitations invites people to a workspace.
type Invitations struct {
	clock     ports.Clock
	events    Recorder
	publicURL string
}

// NewInvitations needs the public address of Swift Lab, for the links.
func NewInvitations(clock ports.Clock, events Recorder, publicURL string) *Invitations {
	return &Invitations{clock, events, strings.TrimRight(publicURL, "/")}
}

// InviteFirstAdmin adds a workspace's first admin. The caller sends the email after saving.
func (i *Invitations) InviteFirstAdmin(ctx context.Context, tx pgx.Tx, tenantID, operatorID uuid.UUID, companyName, name, email string) (ports.Email, error) {
	name, err := domain.NormalizeName(name)
	if err != nil {
		return ports.Email{}, err
	}
	email, err = domain.NormalizeEmail(email)
	if err != nil {
		return ports.Email{}, err
	}

	userID, queries := uuid.NewV7(), db.New(tx)
	err = queries.AddUser(ctx, db.AddUserParams{
		TenantID: tenantID.String(), ID: userID.String(), Kind: "staff", Email: email, Name: name,
	})
	if err != nil {
		return ports.Email{}, fmt.Errorf("add user: %w", err)
	}
	err = queries.AddRoleAssignment(ctx, db.AddRoleAssignmentParams{
		TenantID: tenantID.String(), ID: uuid.NewV7().String(), UserID: userID.String(), Role: tenantAdmin,
	})
	if err != nil {
		return ports.Email{}, fmt.Errorf("add role: %w", err)
	}

	if err := i.events.Record(ctx, tx, tenantID, operatorEvent(operatorID, userID, "invited", nil)); err != nil {
		return ports.Email{}, err
	}
	roles := map[string]*schema.Metadatum{"addedRoles": {StringArray: []string{tenantAdmin}}}
	if err := i.events.Record(ctx, tx, tenantID, operatorEvent(operatorID, userID, "roles_changed", roles)); err != nil {
		return ports.Email{}, err
	}
	return i.newInvitation(ctx, queries, tenantID, userID, "manage", companyName, name, email)
}

// InviteAdminAgain replaces the link of an admin who has not accepted yet. Earlier links stop working.
func (i *Invitations) InviteAdminAgain(ctx context.Context, tx pgx.Tx, tenantID, operatorID uuid.UUID, companyName, email string) (ports.Email, error) {
	email, err := domain.NormalizeEmail(email)
	if err != nil {
		return ports.Email{}, err
	}
	queries := db.New(tx)
	admin, err := queries.LockInvitedAdmin(ctx, db.LockInvitedAdminParams{TenantID: tenantID.String(), Email: email})
	if errors.Is(err, pgx.ErrNoRows) {
		return ports.Email{}, ErrNoOpenInvitation
	}
	if err != nil {
		return ports.Email{}, fmt.Errorf("find invited admin: %w", err)
	}
	userID, err := uuid.Parse(admin.ID)
	if err != nil {
		return ports.Email{}, fmt.Errorf("read user ID: %w", err)
	}
	if err := i.events.Record(ctx, tx, tenantID, operatorEvent(operatorID, userID, "invited_again", nil)); err != nil {
		return ports.Email{}, err
	}
	return i.newInvitation(ctx, queries, tenantID, userID, "manage", companyName, admin.Name, email)
}

func operatorEvent(operatorID, userID uuid.UUID, action string, metadata map[string]*schema.Metadatum) schema.DomainEventData {
	operator := operatorID.String()
	return schema.DomainEventData{
		Action: action, ActorType: schema.Operator, ActorID: &operator,
		SubjectType: schema.User, SubjectID: userID.String(), Metadata: metadata,
	}
}

// The verb says what the person is invited to do.
func (i *Invitations) newInvitation(ctx context.Context, queries *db.Queries, tenantID, userID uuid.UUID, verb, companyName, name, email string) (ports.Email, error) {
	now := i.clock.Now()
	err := queries.EndOneTimeTokens(ctx, db.EndOneTimeTokensParams{
		At: now, TenantID: tenantID.String(), UserID: userID.String(), Purpose: invitation,
	})
	if err != nil {
		return ports.Email{}, fmt.Errorf("end earlier invitations: %w", err)
	}
	token, hash := domain.NewToken(tenantID)
	expiresAt := now.Add(domain.InvitationLifetime)
	err = queries.AddOneTimeToken(ctx, db.AddOneTimeTokenParams{
		TenantID: tenantID.String(), ID: uuid.NewV7().String(), UserID: userID.String(),
		Purpose: invitation, TokenHash: hash, ExpiresAt: expiresAt,
	})
	if err != nil {
		return ports.Email{}, fmt.Errorf("add invitation: %w", err)
	}
	return ports.Email{
		To:      email,
		Subject: "Your invitation to Swift Lab",
		// Browsers never send the part after "#", so the token stays out of server logs.
		Text: fmt.Sprintf(`Hello %s,

You are invited to %s %s on Swift Lab. Open this link to set up your account:

%s/invitation#%s

The link works once, until %s. If you did not expect this email, ignore it.
`, name, verb, companyName, i.publicURL, token, expiresAt.UTC().Format("2 January 2006, 15:04 UTC")),
	}, nil
}
