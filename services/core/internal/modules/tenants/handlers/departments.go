// Package handlers serves the department endpoints (docs/API.md section 5).
package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/swift-lab/swift-lab/services/core/internal/generated/api"
	authhttp "github.com/swift-lab/swift-lab/services/core/internal/modules/auth/handlers"
	auth "github.com/swift-lab/swift-lab/services/core/internal/modules/auth/services"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/tenants/services"
	"github.com/swift-lab/swift-lab/services/core/internal/platform"
)

type handlers struct {
	departments *services.Departments
	logger      *slog.Logger
}

// Register adds the endpoints.
func Register(guard *authhttp.Guard, departments *services.Departments, logger *slog.Logger) {
	h := handlers{departments, logger}
	guard.Read("/departments", authhttp.Staff, h.list)
	guard.Create("/departments", authhttp.Admin, h.create)
	guard.Change(http.MethodPatch, "/departments/{departmentId}", authhttp.Admin, h.change)
}

func explain(err error) error {
	for known, problem := range map[error]*platform.Problem{
		services.ErrNoDepartment:   platform.NotFound(),
		services.ErrDepartmentName: platform.Invalid("name", "invalid", "Enter a name of 1 to 200 characters."),
		services.ErrNameTaken:      platform.Conflict("already_exists", "A department with this name already exists."),
		services.ErrNoOwner:        platform.Invalid("ownerUserId", "not_found", "Choose a current member of staff."),
	} {
		if errors.Is(err, known) {
			return problem
		}
	}
	return err
}

func show(department services.Department) api.Department {
	return api.Department{Id: department.ID, Name: department.Name, OwnerUserId: department.OwnerUserID}
}

func (h handlers) list(w http.ResponseWriter, r *http.Request, caller auth.Principal) error {
	query, err := platform.ReadList(r, 1)
	if err != nil {
		return err
	}
	var after *string
	if query.After != nil {
		after = &query.After[0]
	}
	found, err := h.departments.List(r.Context(), caller, after, query.Limit+1)
	if err != nil {
		return err
	}
	page, err := platform.NewPage(query, found, show, func(one services.Department) []string { return []string{one.Name} })
	if err != nil {
		return err
	}
	platform.Answer(w, r, h.logger, http.StatusOK, page)
	return nil
}

func checkOwner(id *string) error {
	if id == nil {
		return nil
	}
	return platform.CheckID("ownerUserId", *id)
}

func (h handlers) create(w http.ResponseWriter, r *http.Request, caller auth.Principal) error {
	var body api.CreateDepartmentJSONBody
	if err := platform.ReadJSON(w, r, &body); err != nil {
		return err
	}
	if err := checkOwner(body.OwnerUserId); err != nil {
		return err
	}
	added, err := h.departments.Create(r.Context(), caller, body.Name, body.OwnerUserId)
	if err != nil {
		return explain(err)
	}
	platform.Answer(w, r, h.logger, http.StatusCreated, show(added))
	return nil
}

func (h handlers) change(w http.ResponseWriter, r *http.Request, caller auth.Principal) error {
	id, err := authhttp.PathID(r, "departmentId")
	if err != nil {
		return err
	}
	var body api.UpdateDepartmentJSONBody
	if err := platform.ReadJSON(w, r, &body); err != nil {
		return err
	}
	if body.Name == nil && !body.OwnerUserId.IsSet() {
		return platform.NothingToChange()
	}
	owner := body.OwnerUserId.Value()
	if err := checkOwner(owner); err != nil {
		return err
	}
	changed, err := h.departments.Change(r.Context(), caller, id.String(), body.Name, body.OwnerUserId.IsSet(), owner)
	if err != nil {
		return explain(err)
	}
	platform.Answer(w, r, h.logger, http.StatusOK, show(changed))
	return nil
}
