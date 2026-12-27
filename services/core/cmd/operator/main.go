// Command operator is for Swift Lab staff. It runs inside the core's container, has no public
// endpoint, and records every action with the operator's ID.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"
	_ "time/tzdata" // The container has no time zone files.
	"uuid"

	"github.com/swift-lab/swift-lab/services/core/internal/adapters/email"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres"
	authdomain "github.com/swift-lab/swift-lab/services/core/internal/modules/auth/domain"
	authservices "github.com/swift-lab/swift-lab/services/core/internal/modules/auth/services"
	eventservices "github.com/swift-lab/swift-lab/services/core/internal/modules/events/services"
	tenantservices "github.com/swift-lab/swift-lab/services/core/internal/modules/tenants/services"
	"github.com/swift-lab/swift-lab/services/core/internal/platform"
)

const usage = `Usage:
  operator create-workspace   Create a workspace and invite its first admin
  operator invite-admin-again Send a new link to an admin who has not accepted
  operator reset-two-factor   Reset two-factor sign-in of a workspace's only admin
Add -h to a command to see its options.`

type modules struct {
	workspaces *tenantservices.Workspaces
	accounts   *authservices.Accounts
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stderr, "Failed:", err)
		}
		os.Exit(1)
	}
}

func run(arguments []string, output io.Writer) error {
	if len(arguments) == 0 {
		return errors.New(usage)
	}
	flags := flag.NewFlagSet(arguments[0], flag.ContinueOnError)
	operator := flags.String("operator", "", "your operator ID")
	var workspace tenantservices.NewWorkspace
	var tenant string
	var act func(context.Context, modules, uuid.UUID) error
	done := "Done. The invitation was sent."

	switch arguments[0] {
	case "create-workspace":
		flags.StringVar(&workspace.Name, "name", "", "company name")
		flags.StringVar(&workspace.Address, "address", "", "workspace address, such as acme-foods")
		flags.StringVar(&workspace.Industry, "industry", "", "industry")
		flags.StringVar(&workspace.Country, "country", "", "two-letter country code, such as NG")
		flags.StringVar(&workspace.TimeZone, "time-zone", "Africa/Lagos", "time zone")
		flags.StringVar(&workspace.DataRegion, "data-region", "", "where the data is kept")
		flags.Int64Var(&workspace.MonthlyTokens, "monthly-tokens", 0, "AI token budget per month")
		flags.StringVar(&workspace.AdminName, "admin-name", "", "name of the first admin")
		flags.StringVar(&workspace.AdminEmail, "admin-email", "", "email of the first admin")
		act = func(ctx context.Context, in modules, operatorID uuid.UUID) error {
			id, err := in.workspaces.Create(ctx, operatorID, workspace)
			if id != uuid.Nil() {
				_, _ = fmt.Fprintln(output, "Workspace ID:", id)
			}
			return err
		}
	case "invite-admin-again":
		flags.StringVar(&tenant, "workspace", "", "workspace ID")
		flags.StringVar(&workspace.AdminEmail, "admin-email", "", "email of the admin")
		act = func(ctx context.Context, in modules, operatorID uuid.UUID) error {
			id, err := uuid.Parse(tenant)
			if err != nil {
				return errors.New("-workspace needs a workspace ID")
			}
			return in.workspaces.InviteAdminAgain(ctx, operatorID, id, workspace.AdminEmail)
		}
	case "reset-two-factor":
		flags.StringVar(&tenant, "workspace", "", "workspace ID")
		flags.StringVar(&workspace.AdminEmail, "admin-email", "", "email of the admin")
		identityChecked := flags.Bool("identity-checked", false, "you have checked who is asking")
		done = "Done. The admin sets up two-factor sign-in again at the next sign-in."
		act = func(ctx context.Context, in modules, operatorID uuid.UUID) error {
			id, err := uuid.Parse(tenant)
			if err != nil {
				return errors.New("-workspace needs a workspace ID")
			}
			if !*identityChecked {
				return errors.New("check the person's identity first, then add -identity-checked")
			}
			return in.accounts.ResetLastAdmin(ctx, operatorID, id, workspace.AdminEmail)
		}
	default:
		return errors.New(usage)
	}
	if err := flags.Parse(arguments[1:]); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected %q", flags.Arg(0))
	}

	settings, err := platform.RequireSettings("APP_ENV", "DATABASE_URL", "PUBLIC_URL", "OPERATOR_IDS", "DEV_SMTP_ADDR", "TOTP_ENCRYPTION_KEY")
	if err != nil {
		return err
	}
	operatorID, err := findOperator(settings["OPERATOR_IDS"], *operator)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	ctx = platform.WithCorrelationID(ctx, uuid.New().String())

	mailer, err := email.NewDevelopment(settings["APP_ENV"], settings["DEV_SMTP_ADDR"])
	if err != nil {
		return err
	}
	secrets, err := authdomain.NewSecretBox(settings["TOTP_ENCRYPTION_KEY"])
	if err != nil {
		return fmt.Errorf("read TOTP_ENCRYPTION_KEY: %w", err)
	}
	database, err := postgres.Open(ctx, settings["DATABASE_URL"])
	if err != nil {
		return err
	}
	defer database.Close()

	clock := platform.SystemClock{}
	events := eventservices.NewRecorder(clock)
	invitations := authservices.NewInvitations(clock, events, settings["PUBLIC_URL"])
	accounts := authservices.NewAccounts(database, clock, events, mailer, secrets, nil, settings["PUBLIC_URL"], platform.NewLogger(os.Stderr, "operator"))
	defer accounts.Close()
	workspaces := tenantservices.NewWorkspaces(database, events, invitations, mailer)
	if err := act(ctx, modules{workspaces, accounts}, operatorID); err != nil {
		return err
	}
	_, _ = fmt.Fprintln(output, done)
	return nil
}

// findOperator accepts only an ID from the configured list. A mistake in the list stops everyone,
// so that it is noticed.
func findOperator(configured, given string) (uuid.UUID, error) {
	var allowed []uuid.UUID
	for one := range strings.SplitSeq(configured, ",") {
		id, err := uuid.Parse(strings.TrimSpace(one))
		if err != nil || id == uuid.Nil() {
			return uuid.Nil(), errors.New("OPERATOR_IDS must be a list of IDs with commas between them")
		}
		allowed = append(allowed, id)
	}
	id, err := uuid.Parse(given)
	if err != nil || !slices.Contains(allowed, id) {
		return uuid.Nil(), errors.New("-operator needs an ID from OPERATOR_IDS")
	}
	return id, nil
}
