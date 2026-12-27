package domain

import (
	"errors"
	"slices"
)

// ErrInvalidRoles means that a set of roles breaks a rule.
var ErrInvalidRoles = errors.New("roles need known names without repeats, and only a manager can be limited to a department")

// Role is a built-in role, and the department that limits it.
type Role struct {
	Name         string
	DepartmentID *string
}

// Roles that staff can hold.
var staffRoles = []string{TenantAdmin, ProcessOwner, Builder, Manager, "staff"}

// Equal compares the values, not the pointers.
func (r Role) Equal(other Role) bool {
	if r.DepartmentID == nil || other.DepartmentID == nil {
		return r.Name == other.Name && r.DepartmentID == other.DepartmentID
	}
	return r.Name == other.Name && *r.DepartmentID == *other.DepartmentID
}

// CheckRoles applies the rules for the roles of a staff user.
func CheckRoles(roles []Role) error {
	for i, role := range roles {
		if !slices.Contains(staffRoles, role.Name) ||
			role.DepartmentID != nil && role.Name != Manager ||
			slices.ContainsFunc(roles[:i], role.Equal) {
			return ErrInvalidRoles
		}
	}
	return nil
}

// Without returns the roles that are not in others.
func Without(roles, others []Role) (left []Role) {
	for _, role := range roles {
		if !slices.ContainsFunc(others, role.Equal) {
			left = append(left, role)
		}
	}
	return left
}
