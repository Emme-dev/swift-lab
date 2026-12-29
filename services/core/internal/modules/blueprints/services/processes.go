// Package services is the public interface of the blueprints module.
package services

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres/db"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/schema"
	auth "github.com/swift-lab/swift-lab/services/core/internal/modules/auth/services"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/blueprints/domain"
)

// Problems with a process.
var (
	ErrNoProcess    = errors.New("no such process")
	ErrNoDepartment = errors.New("no such department")
	ErrNoOwner      = errors.New("the owner is not a current process owner")
	ErrNameTaken    = errors.New("the department already has a process with this name")
)

// Transactions runs work for one tenant.
type Transactions interface {
	InTenant(ctx context.Context, tenantID uuid.UUID, work func(pgx.Tx) error) error
}

// Recorder saves an event in the transaction of the change it describes.
type Recorder interface {
	Record(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, data schema.DomainEventData) error
}

// People is what this module needs from the auth module.
type People interface {
	Staff(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, ids ...string) (map[string]auth.StaffMember, error)
	ProcessOwners(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, afterName, afterID *string, size int) ([]auth.StaffMember, error)
}

// Departments is what this module needs from the tenants module.
type Departments interface {
	Names(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, ids ...string) (map[string]string, error)
}

// Process is one workflow of a department.
type Process struct {
	db.ListProcessesRow
	DepartmentName, OwnerName string
	AllowedActions            []string
}

// Processes manages the processes of a workspace.
type Processes struct {
	database    Transactions
	events      Recorder
	people      People
	departments Departments
}

// NewProcesses connects the parts.
func NewProcesses(database Transactions, events Recorder, people People, departments Departments) *Processes {
	return &Processes{database, events, people, departments}
}

// Filter limits a list. An empty field does not limit it.
type Filter struct {
	Search                     *string
	Statuses, Departments      []string
	AfterDepartment, AfterName *string
	Size                       int
}

func isAdmin(caller auth.Principal) bool { return caller.RequireAdmin() == nil }

// Only a person who still has the role counts as the owner.
func isOwner(caller auth.Principal, ownerID string) bool {
	return domain.SightOf(caller.Roles, false).Own && ownerID == caller.UserID.String()
}

// List returns one page of the processes that the caller may see, by department and name.
func (p *Processes) List(ctx context.Context, caller auth.Principal, filter Filter) (found []Process, err error) {
	err = p.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) (err error) {
		found, err = p.read(ctx, tx, caller, db.ListProcessesParams{
			Search: filter.Search, Statuses: filter.Statuses, Departments: filter.Departments,
			AfterDepartment: filter.AfterDepartment, AfterName: filter.AfterName, Size: int32(filter.Size),
		})
		return err
	})
	return found, err
}

// Owners returns one page of the people who can own a process.
func (p *Processes) Owners(ctx context.Context, caller auth.Principal, afterName, afterID *string, size int) (owners []auth.StaffMember, err error) {
	err = p.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) (err error) {
		owners, err = p.people.ProcessOwners(ctx, tx, caller.TenantID, afterName, afterID, size)
		return err
	})
	return owners, err
}

// Get returns one process, if the caller may see it.
func (p *Processes) Get(ctx context.Context, caller auth.Principal, id uuid.UUID) (process Process, err error) {
	text := id.String()
	err = p.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) error {
		found, err := p.read(ctx, tx, caller, db.ListProcessesParams{ID: &text, Size: 1})
		if err != nil {
			return err
		}
		if len(found) == 0 {
			return ErrNoProcess
		}
		process = found[0]
		return nil
	})
	return process, err
}

// OwnedBy returns the department of a process, in the caller's transaction. It fails unless the caller
// owns the process.
func (p *Processes) OwnedBy(ctx context.Context, tx pgx.Tx, caller auth.Principal, id string) (string, error) {
	found, err := p.read(ctx, tx, caller, db.ListProcessesParams{ID: &id, Size: 1})
	switch {
	case err != nil:
		return "", err
	case len(found) == 0:
		return "", ErrNoProcess
	case !isOwner(caller, found[0].OwnerUserID):
		return "", auth.ErrNotAllowed
	}
	return found[0].DepartmentID, nil
}

func (p *Processes) read(ctx context.Context, tx pgx.Tx, caller auth.Principal, filter db.ListProcessesParams) ([]Process, error) {
	sight := domain.SightOf(caller.Roles, isAdmin(caller))
	filter.TenantID, filter.SeesAll, filter.SeenDepartments = caller.TenantID.String(), sight.All, sight.Departments
	if sight.Own {
		own := caller.UserID.String()
		filter.Own = &own
	}
	rows, err := db.New(tx).ListProcesses(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("read processes: %w", err)
	}
	return p.complete(ctx, tx, caller, rows)
}

// complete adds what other modules know.
func (p *Processes) complete(ctx context.Context, tx pgx.Tx, caller auth.Principal, rows []db.ListProcessesRow) ([]Process, error) {
	var ownerIDs, departmentIDs []string
	for _, row := range rows {
		ownerIDs, departmentIDs = append(ownerIDs, row.OwnerUserID), append(departmentIDs, row.DepartmentID)
	}
	owners, err := p.people.Staff(ctx, tx, caller.TenantID, ownerIDs...)
	if err != nil {
		return nil, err
	}
	departments, err := p.departments.Names(ctx, tx, caller.TenantID, departmentIDs...)
	if err != nil {
		return nil, err
	}
	processes := make([]Process, len(rows))
	for i, row := range rows {
		processes[i] = Process{
			ListProcessesRow: row, DepartmentName: departments[row.DepartmentID], OwnerName: owners[row.OwnerUserID].Name,
			AllowedActions: domain.Actions(isOwner(caller, row.OwnerUserID), isAdmin(caller)),
		}
	}
	return processes, nil
}

// NewProcess is a process to add.
type NewProcess struct{ DepartmentID, Name, OwnerID, RecordPrefix string }

// Create adds a process. The caller must be a process owner or a builder.
func (p *Processes) Create(ctx context.Context, caller auth.Principal, process NewProcess) (Process, error) {
	name, err := domain.NormalizeName(process.Name)
	if err != nil {
		return Process{}, err
	}
	if err := domain.CheckPrefix(process.RecordPrefix); err != nil {
		return Process{}, err
	}
	row := db.ListProcessesRow{ID: uuid.NewV7().String(), DepartmentID: process.DepartmentID, Name: name, OwnerUserID: process.OwnerID, Status: "draft"}
	return p.save(ctx, caller, func(tx pgx.Tx) (db.ListProcessesRow, error) {
		if err := p.checkOwner(ctx, tx, caller.TenantID, process.OwnerID); err != nil {
			return row, err
		}
		err := db.New(tx).AddProcess(ctx, db.AddProcessParams{
			TenantID: caller.TenantID.String(), ID: row.ID, DepartmentID: row.DepartmentID, Name: name,
			OwnerUserID: row.OwnerUserID, RecordPrefix: process.RecordPrefix,
		})
		if err != nil {
			return row, explain("add process", err)
		}
		return row, p.record(ctx, tx, caller, row, "created", nil)
	})
}

// Change sets a new name or owner. The owner may do both, and a tenant admin may only change the owner.
func (p *Processes) Change(ctx context.Context, caller auth.Principal, id uuid.UUID, name, ownerID *string) (Process, error) {
	return p.save(ctx, caller, func(tx pgx.Tx) (db.ListProcessesRow, error) {
		locked, err := db.New(tx).LockProcess(ctx, db.LockProcessParams{TenantID: caller.TenantID.String(), ID: id.String()})
		if errors.Is(err, pgx.ErrNoRows) {
			return db.ListProcessesRow{}, ErrNoProcess
		}
		if err != nil {
			return db.ListProcessesRow{}, fmt.Errorf("lock process: %w", err)
		}
		row, owns := db.ListProcessesRow(locked), isOwner(caller, locked.OwnerUserID)
		if !domain.SightOf(caller.Roles, isAdmin(caller)).Sees(owns, row.DepartmentID) {
			return row, ErrNoProcess
		}
		if !owns && (name != nil || !isAdmin(caller)) {
			return row, auth.ErrNotAllowed
		}

		type event struct {
			action   string
			metadata map[string]*schema.Metadatum
		}
		var events []event
		if name != nil {
			if row.Name, err = domain.NormalizeName(*name); err != nil {
				return row, err
			}
			events = append(events, event{action: "renamed"})
		}
		if ownerID != nil && *ownerID != row.OwnerUserID {
			if err := p.checkOwner(ctx, tx, caller.TenantID, *ownerID); err != nil {
				return row, err
			}
			row.OwnerUserID = *ownerID
			events = append(events, event{"owner_changed", map[string]*schema.Metadatum{"ownerUserId": {String: ownerID}}})
		}
		err = db.New(tx).ChangeProcess(ctx, db.ChangeProcessParams{TenantID: caller.TenantID.String(), ID: row.ID, Name: row.Name, OwnerUserID: row.OwnerUserID})
		if err != nil {
			return row, explain("change process", err)
		}
		for _, one := range events {
			if err := p.record(ctx, tx, caller, row, one.action, one.metadata); err != nil {
				return row, err
			}
		}
		return row, nil
	})
}

// save returns the process as it is after the change, even if the caller can no longer see it.
func (p *Processes) save(ctx context.Context, caller auth.Principal, work func(pgx.Tx) (db.ListProcessesRow, error)) (process Process, err error) {
	err = p.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) error {
		row, err := work(tx)
		if err != nil {
			return err
		}
		done, err := p.complete(ctx, tx, caller, []db.ListProcessesRow{row})
		if err != nil {
			return err
		}
		process = done[0]
		return nil
	})
	if err != nil {
		return Process{}, err
	}
	return process, nil
}

func (p *Processes) checkOwner(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, id string) error {
	found, err := p.people.Staff(ctx, tx, tenantID, id)
	if err != nil {
		return err
	}
	if owner := found[id]; !owner.IsCurrent || !owner.IsProcessOwner {
		return ErrNoOwner
	}
	return nil
}

func (p *Processes) record(ctx context.Context, tx pgx.Tx, caller auth.Principal, row db.ListProcessesRow, action string, metadata map[string]*schema.Metadatum) error {
	actor := caller.UserID.String()
	return p.events.Record(ctx, tx, caller.TenantID, schema.DomainEventData{
		Action: action, ActorType: schema.ActorTypePerson, ActorID: &actor, SubjectType: schema.Process, SubjectID: row.ID,
		ProcessID: &row.ID, DepartmentID: &row.DepartmentID, Metadata: metadata,
	})
}

func explain(what string, err error) error {
	var problem *pgconn.PgError
	if errors.As(err, &problem) {
		switch problem.ConstraintName {
		case "processes_tenant_id_department_id_name_key":
			return ErrNameTaken
		case "processes_tenant_id_department_id_fkey":
			return ErrNoDepartment
		}
	}
	return fmt.Errorf("%s: %w", what, err)
}
