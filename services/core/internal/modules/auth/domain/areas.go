package domain

import "slices"

// Built-in roles.
const (
	TenantAdmin  = "tenant_admin"
	ProcessOwner = "process_owner"
	Builder      = "builder"
	Manager      = "manager"
)

// Kinds of account.
const (
	Staff    = "staff"
	External = "external"
)

// Areas returns the parts of the web app that a person may open (PRD section 9).
func Areas(kind string, roles []string, hasTwoFactor bool) []string {
	if kind == External {
		return []string{"portal"}
	}
	areas := []string{"workspace"}
	if slices.Contains(roles, ProcessOwner) || slices.Contains(roles, Builder) {
		areas = append(areas, "studio")
	}
	if slices.Contains(roles, TenantAdmin) && hasTwoFactor {
		areas = append(areas, "admin")
	}
	return areas
}
