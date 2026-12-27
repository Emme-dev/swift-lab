package domain

import (
	"slices"
	"strings"
	"testing"

	auth "github.com/swift-lab/swift-lab/services/core/internal/modules/auth/domain"
)

func TestWhoSeesAProcess(t *testing.T) {
	sales, finance := "sales", "finance"
	for _, one := range []struct {
		name               string
		roles              []auth.Role
		isAdmin            bool
		own, inSales, rest bool
	}{
		{name: "nobody special", roles: []auth.Role{{Name: "staff"}}},
		{name: "admin", roles: []auth.Role{{Name: auth.TenantAdmin}}, isAdmin: true, own: true, inSales: true, rest: true},
		{name: "admin without a second factor", roles: []auth.Role{{Name: auth.TenantAdmin}}},
		{name: "builder", roles: []auth.Role{{Name: auth.Builder}}, own: true, inSales: true, rest: true},
		{name: "owner", roles: []auth.Role{{Name: auth.ProcessOwner}}, own: true},
		{name: "manager", roles: []auth.Role{{Name: auth.Manager}}, own: true, inSales: true, rest: true},
		{name: "manager of sales", roles: []auth.Role{{Name: auth.Manager, DepartmentID: &sales}}, inSales: true},
		{name: "owner and manager of sales", roles: []auth.Role{{Name: auth.ProcessOwner}, {Name: auth.Manager, DepartmentID: &sales}}, own: true, inSales: true},
	} {
		sight := SightOf(one.roles, one.isAdmin)
		if got := []bool{sight.Sees(true, finance), sight.Sees(false, sales), sight.Sees(false, finance)}; !slices.Equal(got, []bool{one.own, one.inSales, one.rest}) {
			t.Errorf("%s: own, in sales, others = %v", one.name, got)
		}
	}
}

func TestProcessDetails(t *testing.T) {
	for value, ok := range map[string]bool{"OR": true, "ORDERS": true, "O": false, "ORDERSX": false, "Or": false, "OR\n": false} {
		if err := CheckPrefix(value); (err == nil) != ok {
			t.Errorf("prefix %q: %v", value, err)
		}
	}
	for value, ok := range map[string]bool{" Order to cash ": true, " ": false, "a\nb": false, strings.Repeat("a", 201): false} {
		if _, err := NormalizeName(value); (err == nil) != ok {
			t.Errorf("name %q: %v", value, err)
		}
	}
}
