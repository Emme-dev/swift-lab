package handlers

import (
	"errors"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/swift-lab/swift-lab/services/core/internal/generated/api"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/auth/domain"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/auth/services"
	"github.com/swift-lab/swift-lab/services/core/internal/platform"
)

// RegisterPeople adds the endpoints for the person's own profile and for managing users.
func (h *Handlers) RegisterPeople(guard *Guard) {
	guard.Change(http.MethodPatch, "/me", AnyAccount, h.changeMe)
	guard.Change(http.MethodPost, "/me/password", AnyAccount, h.changeMyPassword)
	guard.Read("/users", Admin, h.listUsers)
	guard.Create("/users", Admin, h.inviteUser)
	guard.Read("/users/{userId}", Admin, h.getUser)
	guard.Change(http.MethodPatch, "/users/{userId}", Admin, h.changeUser)
	guard.Change(http.MethodPut, "/users/{userId}/roles", Admin, h.replaceRoles)
	guard.Change(http.MethodPost, "/users/{userId}/invitation", Admin, h.resendInvitation)
	guard.Change(http.MethodPost, "/users/{userId}/deactivate", Admin, h.deactivate)
	guard.Change(http.MethodPost, "/users/{userId}/reactivate", Admin, h.reactivate)
	guard.Change(http.MethodPost, "/users/{userId}/two-factor-reset", Admin, h.resetTwoFactor)
}

func (h *Handlers) changeMe(w http.ResponseWriter, r *http.Request, caller services.Principal) error {
	var body api.UpdateMeJSONBody
	if err := platform.ReadJSON(w, r, &body); err != nil {
		return err
	}
	if body.Name == nil && body.TimeZone == nil {
		return platform.NothingToChange()
	}
	caller, err := h.accounts.ChangeOwnProfile(r.Context(), caller, body.Name, body.TimeZone)
	if err != nil {
		return err
	}
	h.answerSession(w, r, caller)
	return nil
}

func (h *Handlers) changeMyPassword(w http.ResponseWriter, r *http.Request, caller services.Principal) error {
	// Someone at an open computer must not be able to guess the password.
	attempts := platform.Limit{Key: "own-password/" + caller.UserID.String(), Uses: 10, Window: quarter}
	if err := h.limit(w, r, attempts); err != nil {
		return err
	}
	var body api.ChangeMyPasswordJSONBody
	if err := platform.ReadJSON(w, r, &body); err != nil {
		return err
	}
	if length := utf8.RuneCountInString(body.CurrentPassword); length < 1 || length > 200 {
		return platform.Invalid("currentPassword", "length", "Enter your current password.")
	}
	err := h.accounts.ChangeOwnPassword(r.Context(), caller, body.CurrentPassword, body.NewPassword)
	if errors.Is(err, domain.ErrInvalidPassword) {
		return platform.Invalid("newPassword", "length", "Use 12 to 200 characters.")
	}
	if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handlers) listUsers(w http.ResponseWriter, r *http.Request, caller services.Principal) error {
	query, err := platform.ReadList(r, 2, "q", "status", "role", "departmentId")
	if err != nil {
		return err
	}
	filter := services.UserFilter{Size: query.Limit + 1}
	search, searchErr := query.Search("q")
	statuses, statusErr := query.OneOf("status", "invited", "active", "deactivated", "erased")
	roles, roleErr := query.OneOf("role", "tenant_admin", "process_owner", "builder", "manager", "staff", "external")
	departments, departmentErr := query.IDs("departmentId")
	if err := errors.Join(searchErr, statusErr, roleErr, departmentErr); err != nil {
		return err
	}
	filter.Search, filter.Statuses, filter.Roles, filter.Departments = search, statuses, roles, departments
	if query.After != nil {
		id, err := query.AfterID(1)
		if err != nil {
			return err
		}
		filter.AfterName, filter.AfterID = &query.After[0], &id
	}
	users, err := h.accounts.Users(r.Context(), caller, filter)
	if err != nil {
		return err
	}
	page, err := platform.NewPage(query, users, showUser, func(user services.User) []string { return []string{user.Name, user.ID} })
	if err != nil {
		return err
	}
	platform.Answer(w, r, h.logger, http.StatusOK, page)
	return nil
}

func showUser(user services.User) api.User {
	return api.User{
		Id: user.ID, Name: user.Name, Email: user.Email, Kind: api.UserKind(user.Kind), Status: api.UserStatus(user.Status),
		Roles: showRoles(user.Roles), DepartmentId: user.DepartmentID, TwoFactorEnabled: user.HasTwoFactor,
		LastSeenAt: inUTC(user.LastSeenAt), AllowedActions: user.AllowedActions,
	}
}

func inUTC(at *time.Time) *time.Time {
	if at == nil {
		return nil
	}
	utc := at.UTC()
	return &utc
}

func showRoles(roles []services.Role) []api.RoleAssignment {
	shown := []api.RoleAssignment{}
	for _, role := range roles {
		shown = append(shown, api.RoleAssignment{Role: api.RoleAssignmentRole(role.Name), DepartmentId: role.DepartmentID})
	}
	return shown
}

func readRoles(given []api.RoleAssignment) ([]services.Role, error) {
	if given == nil {
		return nil, platform.Invalid("roles", "required", "Choose the roles.")
	}
	var roles []services.Role
	for _, role := range given {
		if role.BranchId != nil {
			return nil, notYet("roles", "Branches are not available yet.")
		}
		if role.DepartmentId != nil {
			if err := platform.CheckID("roles", *role.DepartmentId); err != nil {
				return nil, err
			}
		}
		roles = append(roles, services.Role{Name: string(role.Role), DepartmentID: role.DepartmentId})
	}
	return roles, nil
}

func notYet(field, message string) error { return platform.Invalid(field, "not_available", message) }

func (h *Handlers) inviteUser(w http.ResponseWriter, r *http.Request, caller services.Principal) error {
	var body api.InviteUserJSONBody
	if err := platform.ReadJSON(w, r, &body); err != nil {
		return err
	}
	switch {
	case body.Kind == domain.External:
		return notYet("kind", "Clients and suppliers cannot be invited yet. Only staff can.")
	case body.Kind != domain.Staff:
		return platform.Invalid("kind", "invalid", "Choose staff.")
	case body.BranchId != nil:
		return notYet("branchId", "Branches are not available yet.")
	case body.OrganisationId != nil:
		return notYet("organisationId", "Organisations are not available yet.")
	}
	if body.DepartmentId != nil {
		if err := platform.CheckID("departmentId", *body.DepartmentId); err != nil {
			return err
		}
	}
	roles, err := readRoles(body.Roles)
	if err != nil {
		return err
	}
	user, err := h.accounts.InviteUser(r.Context(), caller, services.NewUser{
		Email: body.Email, Name: body.Name, DepartmentID: body.DepartmentId, Roles: roles,
	})
	return h.answerUser(w, r, http.StatusCreated, user, err)
}

func (h *Handlers) answerUser(w http.ResponseWriter, r *http.Request, status int, user services.User, err error) error {
	if err != nil {
		return err
	}
	platform.Answer(w, r, h.logger, status, showUser(user))
	return nil
}

func (h *Handlers) getUser(w http.ResponseWriter, r *http.Request, caller services.Principal) error {
	id, err := PathID(r, "userId")
	if err != nil {
		return err
	}
	user, err := h.accounts.User(r.Context(), caller, id)
	return h.answerUser(w, r, http.StatusOK, user, err)
}

func (h *Handlers) changeUser(w http.ResponseWriter, r *http.Request, caller services.Principal) error {
	id, err := PathID(r, "userId")
	if err != nil {
		return err
	}
	var body api.UpdateUserJSONBody
	if err := platform.ReadJSON(w, r, &body); err != nil {
		return err
	}
	if body.BranchId.Value() != nil {
		return notYet("branchId", "Branches are not available yet.")
	}
	if body.Name == nil && !body.DepartmentId.IsSet() && !body.BranchId.IsSet() {
		return platform.NothingToChange()
	}
	department := body.DepartmentId.Value()
	if department != nil {
		if err := platform.CheckID("departmentId", *department); err != nil {
			return err
		}
	}
	user, err := h.accounts.ChangeUser(r.Context(), caller, id, body.Name, body.DepartmentId.IsSet(), department)
	return h.answerUser(w, r, http.StatusOK, user, err)
}

func (h *Handlers) replaceRoles(w http.ResponseWriter, r *http.Request, caller services.Principal) error {
	id, err := PathID(r, "userId")
	if err != nil {
		return err
	}
	var body api.ReplaceUserRolesJSONBody
	if err := platform.ReadJSON(w, r, &body); err != nil {
		return err
	}
	roles, err := readRoles(body.Roles)
	if err != nil {
		return err
	}
	user, err := h.accounts.ReplaceRoles(r.Context(), caller, id, roles)
	return h.answerUser(w, r, http.StatusOK, user, err)
}

func (h *Handlers) resendInvitation(w http.ResponseWriter, r *http.Request, caller services.Principal) error {
	id, err := PathID(r, "userId")
	if err != nil {
		return err
	}
	if err := h.limit(w, r, platform.Limit{Key: "invitation/" + id.String(), Uses: 3, Window: time.Hour}); err != nil {
		return err
	}
	if err := h.accounts.ResendInvitation(r.Context(), caller, id); err != nil {
		return err
	}
	w.WriteHeader(http.StatusAccepted)
	return nil
}

func (h *Handlers) deactivate(w http.ResponseWriter, r *http.Request, caller services.Principal) error {
	id, err := PathID(r, "userId")
	if err != nil {
		return err
	}
	user, err := h.accounts.Deactivate(r.Context(), caller, id)
	return h.answerUser(w, r, http.StatusOK, user, err)
}

func (h *Handlers) reactivate(w http.ResponseWriter, r *http.Request, caller services.Principal) error {
	id, err := PathID(r, "userId")
	if err != nil {
		return err
	}
	user, err := h.accounts.Reactivate(r.Context(), caller, id)
	return h.answerUser(w, r, http.StatusOK, user, err)
}

func (h *Handlers) resetTwoFactor(w http.ResponseWriter, r *http.Request, caller services.Principal) error {
	id, err := PathID(r, "userId")
	if err != nil {
		return err
	}
	if err := h.accounts.ResetTwoFactor(r.Context(), caller, id); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
