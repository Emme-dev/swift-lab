package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres/db"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/schema"
	auth "github.com/swift-lab/swift-lab/services/core/internal/modules/auth/services"
)

// Problems with a department.
var (
	ErrNoDepartment   = errors.New("no such department")
	ErrDepartmentName = errors.New("a department name needs 1 to 200 characters on one line")
	ErrNameTaken      = errors.New("another department has this name")
	ErrNoOwner        = errors.New("the owner is not a current member of staff")
)

// People is what this module needs from the auth module.
type People interface {
	Staff(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, ids ...string) (map[string]auth.StaffMember, error)
}

// Department holds processes.
type Department = db.ListDepartmentsRow

// Departments manages the departments of a workspace.
type Departments struct {
	database Transactions
	events   Recorder
	people   People
}

// NewDepartments connects the parts.
func NewDepartments(database Transactions, events Recorder, people People) *Departments {
	return &Departments{database, events, people}
}

// List returns one page, sorted by name.
func (d *Departments) List(ctx context.Context, caller auth.Principal, after *string, size int) (found []Department, err error) {
	err = d.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) (err error) {
		found, err = db.New(tx).ListDepartments(ctx, db.ListDepartmentsParams{TenantID: caller.TenantID.String(), After: after, Size: int32(size)})
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("read departments: %w", err)
	}
	return found, nil
}

// Names returns the names of departments, in the caller's transaction. Unknown IDs are missing.
func (d *Departments) Names(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, ids ...string) (map[string]string, error) {
	rows, err := db.New(tx).NameDepartments(ctx, db.NameDepartmentsParams{TenantID: tenantID.String(), Ids: ids})
	if err != nil {
		return nil, fmt.Errorf("read departments: %w", err)
	}
	names := make(map[string]string, len(rows))
	for _, row := range rows {
		names[row.ID] = row.Name
	}
	return names, nil
}

// Create adds a department.
func (d *Departments) Create(ctx context.Context, caller auth.Principal, name string, ownerID *string) (Department, error) {
	if err := caller.RequireAdmin(); err != nil {
		return Department{}, err
	}
	name, err := departmentName(name)
	if err != nil {
		return Department{}, err
	}
	added := Department{ID: uuid.NewV7().String(), Name: name, OwnerUserID: ownerID}
	err = d.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) error {
		if err := d.checkOwner(ctx, tx, caller.TenantID, ownerID); err != nil {
			return err
		}
		err := db.New(tx).AddDepartment(ctx, db.AddDepartmentParams{
			TenantID: caller.TenantID.String(), ID: added.ID, Name: name, OwnerUserID: ownerID,
		})
		if err != nil {
			return explainDepartment("add department", err)
		}
		return d.record(ctx, tx, caller, added.ID, "department_added")
	})
	if err != nil {
		return Department{}, err
	}
	return added, nil
}

// Change sets a new name if there is one, and a new owner if setOwner is true.
func (d *Departments) Change(ctx context.Context, caller auth.Principal, id string, name *string, setOwner bool, ownerID *string) (Department, error) {
	if err := caller.RequireAdmin(); err != nil {
		return Department{}, err
	}
	changed := Department{ID: id}
	err := d.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) error {
		queries := db.New(tx)
		before, err := queries.LockDepartment(ctx, db.LockDepartmentParams{TenantID: caller.TenantID.String(), ID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNoDepartment
		}
		if err != nil {
			return fmt.Errorf("lock department: %w", err)
		}
		changed.Name, changed.OwnerUserID = before.Name, before.OwnerUserID
		if name != nil {
			if changed.Name, err = departmentName(*name); err != nil {
				return err
			}
		}
		if setOwner {
			if err := d.checkOwner(ctx, tx, caller.TenantID, ownerID); err != nil {
				return err
			}
			changed.OwnerUserID = ownerID
		}
		err = queries.ChangeDepartment(ctx, db.ChangeDepartmentParams{
			TenantID: caller.TenantID.String(), ID: id, Name: changed.Name, OwnerUserID: changed.OwnerUserID,
		})
		if err != nil {
			return explainDepartment("change department", err)
		}
		return d.record(ctx, tx, caller, id, "department_changed")
	})
	if err != nil {
		return Department{}, err
	}
	return changed, nil
}

func (d *Departments) checkOwner(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, ownerID *string) error {
	if ownerID == nil {
		return nil
	}
	found, err := d.people.Staff(ctx, tx, tenantID, *ownerID)
	if err != nil {
		return err
	}
	if !found[*ownerID].IsCurrent {
		return ErrNoOwner
	}
	return nil
}

// The event contract has no department subject, so the tenant is the subject and the department is in
// its own field.
func (d *Departments) record(ctx context.Context, tx pgx.Tx, caller auth.Principal, id, action string) error {
	actor := caller.UserID.String()
	return d.events.Record(ctx, tx, caller.TenantID, schema.DomainEventData{
		Action: action, ActorType: schema.ActorTypePerson, ActorID: &actor,
		SubjectType: schema.Tenant, SubjectID: caller.TenantID.String(), DepartmentID: &id,
	})
}

func departmentName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if length := utf8.RuneCountInString(name); length < 1 || length > 200 || strings.ContainsFunc(name, unicode.IsControl) {
		return "", ErrDepartmentName
	}
	return name, nil
}

func explainDepartment(what string, err error) error {
	var problem *pgconn.PgError
	if errors.As(err, &problem) && problem.ConstraintName == "departments_tenant_id_name_key" {
		return ErrNameTaken
	}
	return fmt.Errorf("%s: %w", what, err)
}
