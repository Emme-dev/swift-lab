// Package handlers serves the process endpoints (docs/API.md section 7).
package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/swift-lab/swift-lab/services/core/internal/generated/api"
	authhttp "github.com/swift-lab/swift-lab/services/core/internal/modules/auth/handlers"
	auth "github.com/swift-lab/swift-lab/services/core/internal/modules/auth/services"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/blueprints/domain"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/blueprints/services"
	"github.com/swift-lab/swift-lab/services/core/internal/platform"
)

type handlers struct {
	processes *services.Processes
	logger    *slog.Logger
}

// Register adds the endpoints.
func Register(guard *authhttp.Guard, processes *services.Processes, logger *slog.Logger) {
	h := handlers{processes, logger}
	guard.Read("/processes", authhttp.Staff, h.list)
	guard.Create("/processes", authhttp.OwnerOrBuilder, h.create)
	guard.Read("/processes/owners", authhttp.OwnerBuilderOrAdmin, h.owners)
	guard.Read("/processes/{processId}", authhttp.Staff, h.get)
	guard.Change(http.MethodPatch, "/processes/{processId}", authhttp.Staff, h.change)
}

func explain(err error) error {
	for known, problem := range map[error]*platform.Problem{
		services.ErrNoProcess:    platform.NotFound(),
		services.ErrNoDepartment: platform.Invalid("departmentId", "not_found", "This department does not exist."),
		services.ErrNoOwner:      platform.Invalid("ownerUserId", "not_found", "Choose a current member of staff with the process owner role."),
		services.ErrNameTaken:    platform.Conflict("already_exists", "This department already has a process with this name."),
		domain.ErrInvalidName:    platform.Invalid("name", "invalid", "Enter a name of 1 to 200 characters."),
		domain.ErrInvalidPrefix:  platform.Invalid("recordPrefix", "invalid", "Use 2 to 6 capital letters, such as ORD."),
	} {
		if errors.Is(err, known) {
			return problem
		}
	}
	return err
}

func show(process services.Process) api.Process {
	return api.Process{
		Id: process.ID, Name: process.Name, Status: api.ProcessStatus(process.Status), AllowedActions: process.AllowedActions,
		Department: api.Ref{Id: process.DepartmentID, Name: process.DepartmentName},
		Owner:      api.Ref{Id: process.OwnerUserID, Name: process.OwnerName},
	}
}

func (h handlers) answer(w http.ResponseWriter, r *http.Request, status int, process services.Process, err error) error {
	if err != nil {
		return explain(err)
	}
	platform.Answer(w, r, h.logger, status, show(process))
	return nil
}

func (h handlers) list(w http.ResponseWriter, r *http.Request, caller auth.Principal) error {
	query, err := platform.ReadList(r, 2, "departmentId", "status", "q")
	if err != nil {
		return err
	}
	search, searchErr := query.Search("q")
	statuses, statusErr := query.OneOf("status", "draft", "testing", "live", "paused")
	departments, departmentErr := query.IDs("departmentId")
	if err := errors.Join(searchErr, statusErr, departmentErr); err != nil {
		return err
	}
	filter := services.Filter{Search: search, Statuses: statuses, Departments: departments, Size: query.Limit + 1}
	if query.After != nil {
		id, err := query.AfterID(0)
		if err != nil {
			return err
		}
		filter.AfterDepartment, filter.AfterName = &id, &query.After[1]
	}
	found, err := h.processes.List(r.Context(), caller, filter)
	if err != nil {
		return err
	}
	page, err := platform.NewPage(query, found, show, func(one services.Process) []string { return []string{one.DepartmentID, one.Name} })
	if err != nil {
		return err
	}
	platform.Answer(w, r, h.logger, http.StatusOK, page)
	return nil
}

func (h handlers) owners(w http.ResponseWriter, r *http.Request, caller auth.Principal) error {
	query, err := platform.ReadList(r, 2)
	if err != nil {
		return err
	}
	var afterName, afterID *string
	if query.After != nil {
		id, err := query.AfterID(1)
		if err != nil {
			return err
		}
		afterName, afterID = &query.After[0], &id
	}
	found, err := h.processes.Owners(r.Context(), caller, afterName, afterID, query.Limit+1)
	if err != nil {
		return err
	}
	showOwner := func(owner auth.StaffMember) api.Ref { return api.Ref{Id: owner.ID, Name: owner.Name} }
	page, err := platform.NewPage(query, found, showOwner, func(owner auth.StaffMember) []string { return []string{owner.Name, owner.ID} })
	if err != nil {
		return err
	}
	platform.Answer(w, r, h.logger, http.StatusOK, page)
	return nil
}

func (h handlers) get(w http.ResponseWriter, r *http.Request, caller auth.Principal) error {
	id, err := authhttp.PathID(r, "processId")
	if err != nil {
		return err
	}
	process, err := h.processes.Get(r.Context(), caller, id)
	return h.answer(w, r, http.StatusOK, process, err)
}

func (h handlers) create(w http.ResponseWriter, r *http.Request, caller auth.Principal) error {
	var body api.CreateProcessJSONBody
	if err := platform.ReadJSON(w, r, &body); err != nil {
		return err
	}
	if err := errors.Join(platform.CheckID("departmentId", body.DepartmentId), platform.CheckID("ownerUserId", body.OwnerUserId)); err != nil {
		return err
	}
	process, err := h.processes.Create(r.Context(), caller, services.NewProcess{
		DepartmentID: body.DepartmentId, Name: body.Name, OwnerID: body.OwnerUserId, RecordPrefix: body.RecordPrefix,
	})
	return h.answer(w, r, http.StatusCreated, process, err)
}

func (h handlers) change(w http.ResponseWriter, r *http.Request, caller auth.Principal) error {
	id, err := authhttp.PathID(r, "processId")
	if err != nil {
		return err
	}
	var body api.UpdateProcessJSONBody
	if err := platform.ReadJSON(w, r, &body); err != nil {
		return err
	}
	if body.Name == nil && body.OwnerUserId == nil {
		return platform.NothingToChange()
	}
	if body.OwnerUserId != nil {
		if err := platform.CheckID("ownerUserId", *body.OwnerUserId); err != nil {
			return err
		}
	}
	process, err := h.processes.Change(r.Context(), caller, id, body.Name, body.OwnerUserId)
	return h.answer(w, r, http.StatusOK, process, err)
}
