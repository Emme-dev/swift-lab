// Package services is the public interface of the tenants module.
package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres/db"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/schema"
	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

// Problems that the operator can solve.
var (
	ErrInvalidWorkspace = errors.New("invalid workspace")
	ErrNoWorkspace      = errors.New("no workspace has this ID")
	ErrEmailNotSent     = errors.New("saved, but the email was not sent. Send the invitation again")
)

// Transactions runs work for one tenant.
type Transactions interface {
	InTenant(ctx context.Context, tenantID uuid.UUID, work func(pgx.Tx) error) error
}

// Recorder saves an event in the transaction of the change it describes.
type Recorder interface {
	Record(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, data schema.DomainEventData) error
}

// Invitations is what this module needs from the auth module.
type Invitations interface {
	InviteFirstAdmin(ctx context.Context, tx pgx.Tx, tenantID, operatorID uuid.UUID, companyName, name, email string) (ports.Email, error)
	InviteAdminAgain(ctx context.Context, tx pgx.Tx, tenantID, operatorID uuid.UUID, companyName, email string) (ports.Email, error)
}

// NewWorkspace holds what an operator says about a new customer.
type NewWorkspace struct {
	Name, Address, Industry, Country, TimeZone, DataRegion string
	MonthlyTokens                                          int64
	AdminName, AdminEmail                                  string
}

// Workspaces creates workspaces for operators. It checks no permission: the operator command does.
type Workspaces struct {
	database    Transactions
	events      Recorder
	invitations Invitations
	mailer      ports.Mailer
}

// NewWorkspaces connects the parts.
func NewWorkspaces(database Transactions, events Recorder, invitations Invitations, mailer ports.Mailer) *Workspaces {
	return &Workspaces{database, events, invitations, mailer}
}

// Create adds a workspace on the pilot plan and invites its first admin. When only the email fails,
// it returns the ID together with ErrEmailNotSent.
func (w *Workspaces) Create(ctx context.Context, operatorID uuid.UUID, workspace NewWorkspace) (uuid.UUID, error) {
	if err := normalize(&workspace); err != nil {
		return uuid.Nil(), err
	}
	tenantID := uuid.NewV7()
	var email ports.Email
	err := w.database.InTenant(ctx, tenantID, func(tx pgx.Tx) error {
		err := db.New(tx).AddTenant(ctx, db.AddTenantParams{
			ID:                 tenantID.String(),
			Name:               workspace.Name,
			Slug:               workspace.Address,
			Industry:           workspace.Industry,
			Country:            workspace.Country,
			TimeZone:           workspace.TimeZone,
			DataRegion:         workspace.DataRegion,
			MonthlyTokenBudget: workspace.MonthlyTokens,
		})
		if err != nil {
			return explain(err)
		}
		operator := operatorID.String()
		err = w.events.Record(ctx, tx, tenantID, schema.DomainEventData{
			Action: "created", ActorType: schema.Operator, ActorID: &operator,
			SubjectType: schema.Tenant, SubjectID: tenantID.String(),
		})
		if err != nil {
			return err
		}
		email, err = w.invitations.InviteFirstAdmin(ctx, tx, tenantID, operatorID, workspace.Name, workspace.AdminName, workspace.AdminEmail)
		return err
	})
	if err != nil {
		return uuid.Nil(), err
	}
	return tenantID, w.send(ctx, email)
}

// InviteAdminAgain sends a new link to an admin who has not accepted yet.
func (w *Workspaces) InviteAdminAgain(ctx context.Context, operatorID, tenantID uuid.UUID, adminEmail string) error {
	var email ports.Email
	err := w.database.InTenant(ctx, tenantID, func(tx pgx.Tx) error {
		name, err := db.New(tx).GetTenantName(ctx, tenantID.String())
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNoWorkspace
		}
		if err != nil {
			return fmt.Errorf("read workspace: %w", err)
		}
		email, err = w.invitations.InviteAdminAgain(ctx, tx, tenantID, operatorID, name, adminEmail)
		return err
	})
	if err != nil {
		return err
	}
	return w.send(ctx, email)
}

func (w *Workspaces) send(ctx context.Context, email ports.Email) error {
	if err := w.mailer.Send(ctx, email); err != nil {
		return fmt.Errorf("%w: %w", ErrEmailNotSent, err)
	}
	return nil
}

// The database checks the address, so its rule is written down once.
func normalize(workspace *NewWorkspace) error {
	for name, field := range map[string]*string{
		"company name": &workspace.Name,
		"address":      &workspace.Address,
		"industry":     &workspace.Industry,
		"country":      &workspace.Country,
		"time zone":    &workspace.TimeZone,
		"data region":  &workspace.DataRegion,
	} {
		*field = strings.TrimSpace(*field)
		if *field == "" || len(*field) > 200 || strings.ContainsFunc(*field, unicode.IsControl) {
			return fmt.Errorf("%w: the %s must have 1 to 200 characters on one line", ErrInvalidWorkspace, name)
		}
	}
	// "Local" would mean the time zone of the server.
	if _, err := time.LoadLocation(workspace.TimeZone); err != nil || workspace.TimeZone == "Local" {
		return fmt.Errorf("%w: unknown time zone", ErrInvalidWorkspace)
	}
	if workspace.MonthlyTokens <= 0 {
		return fmt.Errorf("%w: the monthly token budget must be above zero", ErrInvalidWorkspace)
	}
	return nil
}

func explain(err error) error {
	const invalidAddress = "the address needs 3 to 40 lowercase letters, digits and single hyphens"
	messages := map[string]string{
		"tenants_slug_key":      "this address is taken",
		"tenants_slug_reserved": "this address is reserved for Swift Lab",
		"tenants_slug_check":    invalidAddress,
		"tenants_slug_length":   invalidAddress,
		"tenants_country_check": "the country must be a two-letter code such as NG",
	}
	var problem *pgconn.PgError
	if errors.As(err, &problem) {
		if message, ok := messages[problem.ConstraintName]; ok {
			return fmt.Errorf("%w: %s", ErrInvalidWorkspace, message)
		}
	}
	return fmt.Errorf("add workspace: %w", err)
}
