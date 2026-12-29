//go:build integration

package main

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"
	"uuid"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/api"
	authhttp "github.com/swift-lab/swift-lab/services/core/internal/modules/auth/handlers"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/auth/services"
	"github.com/swift-lab/swift-lab/services/core/internal/platform"
)

func (c *client) run(sql string, arguments ...any) {
	c.Helper()
	c.inTenant(func(tx pgx.Tx) error { _, err := tx.Exec(c.Context(), sql, arguments...); return err })
}

func (c *client) rows(sql string) (found []string) {
	c.Helper()
	c.inTenant(func(tx pgx.Tx) error {
		rows, err := tx.Query(c.Context(), sql)
		if err != nil {
			return err
		}
		found, err = pgx.CollectRows(rows, pgx.RowTo[string])
		return err
	})
	return found
}

// person adds someone and returns their own browser, signed in. An admin gets two-factor sign-in after
// that, which saves setting it up in every test.
func (c *client) person(email, role string) (browser *client, id string) {
	c.Helper()
	id = c.addPerson(email, "staff")
	browser = c.browser()
	expect[api.SignInResult](browser, browser.send("POST", "/auth/sign-in", c.details(email, password)), 200)
	c.run("DELETE FROM core.role_assignments WHERE user_id = $1", id)
	c.run("INSERT INTO core.role_assignments (tenant_id, id, user_id, role) VALUES ($1, gen_random_uuid(), $2, $3)", c.tenant.String(), id, role)
	if role == "tenant_admin" {
		c.run("UPDATE core.users SET totp_secret = 'synthetic', totp_enabled_at = now() WHERE id = $1", id)
	}
	return browser, id
}

func (c *client) browser() *client {
	other := *c
	other.cookies = map[string]*http.Cookie{}
	return &other
}

type page[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"nextCursor"`
}

func names[T any](items []T, name func(T) string) []string {
	found := []string{}
	for _, item := range items {
		found = append(found, name(item))
	}
	return found
}

func processName(process api.Process) string { return process.Name }

// Who gets past the role check of each endpoint. Every route must be here or be public.
func TestEveryEndpointChecksTheRole(t *testing.T) {
	const everyone, staffOnly, ownerOrBuilder, ownerBuilderOrAdmin, adminOnly, ownerOnly = 0, 1, 2, 3, 4, 5
	endpoints := map[string]int{
		"GET /auth/session": everyone, "PATCH /me": everyone, "POST /me/password": everyone, "POST /client-errors": everyone,
		"GET /users": adminOnly, "POST /users": adminOnly, "GET /users/{userId}": adminOnly, "PATCH /users/{userId}": adminOnly,
		"PUT /users/{userId}/roles": adminOnly, "POST /users/{userId}/invitation": adminOnly,
		"POST /users/{userId}/deactivate": adminOnly, "POST /users/{userId}/reactivate": adminOnly,
		"POST /users/{userId}/two-factor-reset": adminOnly,
		"GET /departments":                      staffOnly, "POST /departments": adminOnly, "PATCH /departments/{departmentId}": adminOnly,
		"GET /processes/owners": ownerBuilderOrAdmin,
		"GET /processes":        staffOnly, "POST /processes": ownerOrBuilder, "GET /processes/{processId}": staffOnly, "PATCH /processes/{processId}": staffOnly,
		"POST /sop-documents": ownerOnly, "POST /sop-documents/{documentId}/upload-links": ownerOnly, "POST /sop-documents/{documentId}/complete": ownerOnly,
		"POST /intake-jobs": ownerOnly,
	}
	public := []string{
		"GET /auth/workspaces/{address}", "GET /auth/providers", "POST /auth/{provider}/start", "GET /auth/{provider}/callback",
		"POST /auth/sign-in", "POST /auth/two-factor", "POST /auth/two-factor/recovery", "POST /auth/two-factor/setup",
		"POST /auth/two-factor/confirm", "POST /auth/refresh", "POST /auth/sign-out", "POST /auth/password-reset",
		"POST /auth/password-reset/confirm", "GET /auth/invitations/{token}", "POST /auth/invitations/{token}/accept",
	}
	c := newClient(t)
	err := chi.Walk(c.router, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		name := method + " " + strings.TrimPrefix(route, "/api/v1")
		if _, listed := endpoints[name]; !listed && !slices.Contains(public, name) {
			t.Errorf("%s is not in this test", name)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	browsers := map[string]*client{"nobody": c.browser()}
	for _, role := range []string{"staff", "manager", "process_owner", "builder", "tenant_admin"} {
		browsers[role], _ = c.person(role+"@example.test", role)
	}
	var plain string
	browsers["admin without a second factor"], plain = c.person("plain@example.test", "tenant_admin")
	c.run("UPDATE core.users SET totp_enabled_at = NULL WHERE id = $1", plain)
	var outside string
	browsers["external"], outside = c.person("client@example.test", "external")
	c.run("UPDATE core.users SET kind = 'external' WHERE id = $1", outside)

	for name, who := range endpoints {
		method, path, _ := strings.Cut(name, " ")
		path = regexp.MustCompile(`\{\w+\}`).ReplaceAllString(path, uuid.New().String())
		var body any
		if method != "GET" {
			body = fields{"wrong": true} // Refused, but only after the role check.
		}
		for caller, browser := range browsers {
			want := 0
			switch {
			case caller == "nobody":
				want = 401
			case who == everyone:
			case caller == "external":
				want = 404
			case who == adminOnly && caller != "tenant_admin", who == ownerOnly && caller != "process_owner", who == ownerOrBuilder && caller != "process_owner" && caller != "builder",
				who == ownerBuilderOrAdmin && caller != "process_owner" && caller != "builder" && caller != "tenant_admin":
				want = 403
			}
			response := browser.send(method, path, body)
			// An allowed caller is answered with a page, an unknown ID or a wrong body.
			isRefusal := response.StatusCode == 401 || response.StatusCode == 403 || caller == "external" && response.StatusCode == 404
			if want != 0 && response.StatusCode != want || want == 0 && isRefusal {
				t.Errorf("%s as %s: %d, want %d", name, caller, response.StatusCode, want)
			}
		}
	}
	browsers["admin without a second factor"].fails(browsers["admin without a second factor"].send("GET", "/users", nil), 403, "two_factor_required")
}

func TestInviteAcceptAndSeeFewerAreas(t *testing.T) {
	c := newClient(t)
	admin, _ := c.person("admin@example.test", "tenant_admin")
	department := expect[api.Department](admin, admin.send("POST", "/departments", fields{"name": "Sales"}), 201)

	invite := fields{"email": "New@example.test", "name": " New Person ", "kind": "staff", "departmentId": department.Id,
		"roles": []fields{{"role": "staff"}, {"role": "manager", "departmentId": department.Id}}}
	user := expect[api.User](admin, admin.send("POST", "/users", invite), 201)
	if user.Email != "new@example.test" || user.Name != "New Person" || user.Status != "invited" || len(user.Roles) != 2 || *user.DepartmentId != department.Id {
		t.Errorf("invited user = %+v", user)
	}
	admin.fails(admin.send("POST", "/users", invite), 409, "already_exists")
	first := <-c.mail.emails
	admin.nothing(admin.send("POST", "/users/"+user.Id+"/invitation", nil), 202)
	second := <-c.mail.emails
	token := func(text string) string {
		return regexp.MustCompile(`/invitation#(\S+)`).FindStringSubmatch(text)[1]
	}

	person := c.browser()
	person.fails(person.send("GET", "/auth/invitations/"+token(first.Text), nil), 404, "not_found")
	expect[api.SignInResult](person, person.send("POST", "/auth/invitations/"+token(second.Text)+"/accept", fields{"name": "New Person", "password": password}), 200)
	session := expect[api.Session](person, person.send("GET", "/auth/session", nil), 200)
	if !slices.Equal(session.Areas, []api.SessionAreas{api.Workspace}) {
		t.Errorf("areas = %v", session.Areas)
	}
	admin.fails(admin.send("POST", "/users/"+user.Id+"/invitation", nil), 409, "invalid_state")
	adminSession := expect[api.Session](admin, admin.send("GET", "/auth/session", nil), 200)
	if !slices.Contains(adminSession.Areas, api.Admin) {
		t.Errorf("areas of the admin = %v", adminSession.Areas)
	}

	for name, change := range map[string]fields{
		"email":          {"email": "nobody"},
		"name":           {"name": " "},
		"kind":           {"kind": "external"},
		"roles":          {"roles": []fields{{"role": "external"}}},
		"roles ":         {"roles": []fields{{"role": "staff", "departmentId": department.Id}}},
		"roles  ":        {"roles": []fields{{"role": "staff"}, {"role": "staff"}}},
		"roles   ":       {"roles": nil},
		"branchId":       {"branchId": uuid.New().String()},
		"organisationId": {"organisationId": uuid.New().String()},
		"departmentId":   {"departmentId": uuid.New().String()},
		"departmentId ":  {"departmentId": "nonsense"},
	} {
		body := fields{"email": "other@example.test", "name": "Other", "kind": "staff", "roles": []fields{}}
		for field, value := range change {
			body[field] = value
		}
		problem := admin.fails(admin.send("POST", "/users", body), 422, "validation_failed")
		if len(problem.Details) != 1 || *problem.Details[0].Field != strings.TrimSpace(name) {
			t.Errorf("%s: %+v", name, problem.Details)
		}
	}

	for _, text := range c.rows("SELECT to_jsonb(e)::text FROM events.event_log e UNION ALL SELECT payload::text FROM events.outbox") {
		if strings.Contains(text, "example.test") || strings.Contains(text, "Person") || strings.Contains(text, "Sales") {
			t.Errorf("an event holds personal data: %s", text)
		}
	}
	roles := c.rows(`SELECT metadata::text FROM events.event_log WHERE action = 'roles_changed' ORDER BY length(metadata::text)`)
	if len(roles) != 2 || !strings.Contains(roles[1], department.Id) || !strings.Contains(roles[1], `"addedRoles": ["manager"]`) {
		t.Errorf("role events = %v", roles)
	}
}

func TestChangesToPeopleApplyAtOnce(t *testing.T) {
	c := newClient(t)
	admin, adminID := c.person("admin@example.test", "tenant_admin")
	person, id := c.person("person@example.test", "staff")
	path := "/users/" + id
	roles := func(names ...string) fields {
		list := []fields{}
		for _, name := range names {
			list = append(list, fields{"role": name})
		}
		return fields{"roles": list}
	}

	expect[api.User](admin, admin.send("PUT", path+"/roles", roles("process_owner")), 200)
	if areas := expect[api.Session](person, person.send("GET", "/auth/session", nil), 200).Areas; !slices.Contains(areas, api.Studio) {
		t.Errorf("areas after a new role: %v", areas)
	}

	// The last active admin stays, whatever way is tried.
	own := "/users/" + adminID
	for _, action := range [][]any{{"PUT", own + "/roles", roles("staff")}, {"POST", own + "/deactivate", nil}, {"POST", own + "/two-factor-reset", nil}} {
		admin.fails(admin.send(action[0].(string), action[1].(string), action[2]), 409, "invalid_state")
	}
	self := expect[api.User](admin, admin.send("GET", own, nil), 200)
	if !slices.Equal(self.AllowedActions, []string{"update", "change_roles"}) || self.LastSeenAt == nil || !self.TwoFactorEnabled {
		t.Errorf("the last admin = %+v", self)
	}
	expect[api.User](admin, admin.send("PUT", path+"/roles", roles("tenant_admin")), 200)
	expect[api.User](admin, admin.send("PUT", own+"/roles", roles("staff")), 200)
	admin.fails(admin.send("GET", "/users", nil), 403, "not_allowed")
	c.run("UPDATE core.users SET totp_secret = 'synthetic', totp_enabled_at = now() WHERE id = $1", id)
	expect[api.User](person, person.send("PUT", own+"/roles", roles("tenant_admin")), 200)

	changed := expect[api.User](admin, admin.send("POST", path+"/deactivate", nil), 200)
	if changed.Status != "deactivated" || !slices.Contains(changed.AllowedActions, "reactivate") {
		t.Errorf("deactivated = %+v", changed)
	}
	person.fails(person.send("GET", "/auth/session", nil), 401, "session_expired")
	admin.fails(admin.send("POST", path+"/deactivate", nil), 409, "invalid_state")
	person.fails(person.send("POST", "/auth/sign-in", c.details("person@example.test", password)), 401, "sign_in_failed")
	if back := expect[api.User](admin, admin.send("POST", path+"/reactivate", nil), 200); back.Status != "active" {
		t.Errorf("reactivated = %+v", back)
	}
	admin.fails(admin.send("POST", path+"/reactivate", nil), 409, "invalid_state")
	person.fails(person.send("GET", "/auth/session", nil), 401, "session_expired") // The old session stays ended.

	department := expect[api.Department](admin, admin.send("POST", "/departments", fields{"name": "Sales"}), 201)
	if user := expect[api.User](admin, admin.send("PATCH", path, fields{"departmentId": department.Id}), 200); user.DepartmentId == nil {
		t.Error("the department was not set")
	}
	if user := expect[api.User](admin, admin.send("PATCH", path, fields{"name": "Renamed"}), 200); user.DepartmentId == nil || user.Name != "Renamed" {
		t.Errorf("renaming changed the department: %+v", user)
	}
	if user := expect[api.User](admin, admin.send("PATCH", path, fields{"departmentId": nil}), 200); user.DepartmentId != nil {
		t.Error("the department was not cleared")
	}
	admin.fails(admin.send("PATCH", path, fields{}), 422, "validation_failed")

	// Someone deactivated before accepting must be invited again.
	invited := expect[api.User](admin, admin.send("POST", "/users", fields{"email": "late@example.test", "name": "Late", "kind": "staff", "roles": []fields{}}), 201)
	expect[api.User](admin, admin.send("POST", "/users/"+invited.Id+"/deactivate", nil), 200)
	if back := expect[api.User](admin, admin.send("POST", "/users/"+invited.Id+"/reactivate", nil), 200); back.Status != "invited" {
		t.Errorf("reactivated before accepting = %+v", back)
	}
	if open := c.rows("SELECT id::text FROM core.one_time_tokens WHERE purpose = 'invitation' AND used_at IS NULL AND expires_at > now()"); len(open) != 0 {
		t.Error("the invitation of a deactivated person still works")
	}
}

func TestListsPageFilterAndStayInTheWorkspace(t *testing.T) {
	c := newClient(t)
	admin, _ := c.person("admin@example.test", "tenant_admin")
	for i := range 7 {
		c.run(`INSERT INTO core.users (tenant_id, id, kind, email, name, status) VALUES ($1, gen_random_uuid(), 'staff', $2, $3, $4)`,
			c.tenant.String(), fmt.Sprintf("p%d@example.test", i), "Same Name", []string{"active", "invited"}[i%2])
	}
	seen, address := map[string]bool{}, "/users?limit=3"
	for pages := 0; ; pages++ {
		got := expect[page[api.User]](admin, admin.send("GET", address, nil), 200)
		for _, user := range got.Items {
			if seen[user.Id] {
				t.Errorf("%s appears twice", user.Email)
			}
			seen[user.Id] = true
		}
		if got.NextCursor == "" {
			if pages != 2 {
				t.Errorf("%d pages", pages+1)
			}
			break
		}
		address = "/users?limit=3&cursor=" + got.NextCursor
	}
	if len(seen) != 8 {
		t.Errorf("%d users were listed", len(seen))
	}
	admin.fails(admin.send("GET", strings.Replace(address, "limit=3", "status=active", 1), nil), 400, "bad_request")
	for query, want := range map[string]int{
		"q=P3@example": 1, "q=same%20NAME": 7, "q=%25": 0, "status=invited": 3, "status=invited&status=active": 8, "role=tenant_admin": 1,
		"departmentId=" + uuid.New().String(): 0,
	} {
		if got := expect[page[api.User]](admin, admin.send("GET", "/users?"+query, nil), 200); len(got.Items) != want {
			t.Errorf("%s: %d users, want %d", query, len(got.Items), want)
		}
	}
	for _, query := range []string{"status=wrong", "departmentId=wrong", "sort=name", "q="} {
		admin.fails(admin.send("GET", "/users?"+query, nil), 400, "bad_request")
	}

	other := newClient(t)
	stranger, strangerID := other.person("admin@example.test", "tenant_admin")
	theirs := expect[api.Department](stranger, stranger.send("POST", "/departments", fields{"name": "Theirs"}), 201)
	admin.fails(admin.send("GET", "/users/"+strangerID, nil), 404, "not_found")
	admin.fails(admin.send("POST", "/users/"+strangerID+"/deactivate", nil), 404, "not_found")
	admin.fails(admin.send("PATCH", "/departments/"+theirs.Id, fields{"name": "Mine"}), 404, "not_found")
	admin.fails(admin.send("POST", "/departments", fields{"name": "Mine", "ownerUserId": strangerID}), 422, "validation_failed")
	if got := expect[page[api.Department]](admin, admin.send("GET", "/departments", nil), 200); len(got.Items) != 0 {
		t.Errorf("departments of another workspace: %+v", got)
	}
}

func TestDepartments(t *testing.T) {
	c := newClient(t)
	admin, adminID := c.person("admin@example.test", "tenant_admin")
	staff, _ := c.person("staff@example.test", "staff")
	_, goneID := c.person("gone@example.test", "staff")
	expect[api.User](admin, admin.send("POST", "/users/"+goneID+"/deactivate", nil), 200)
	var last api.Department
	for _, name := range []string{"Sales", "Finance", "Logistics"} {
		last = expect[api.Department](admin, admin.send("POST", "/departments", fields{"name": name}), 201)
	}
	admin.fails(admin.send("POST", "/departments", fields{"name": " Sales "}), 409, "already_exists")
	admin.fails(admin.send("POST", "/departments", fields{"name": ""}), 422, "validation_failed")
	first := expect[page[api.Department]](staff, staff.send("GET", "/departments?limit=2", nil), 200)
	next := expect[page[api.Department]](staff, staff.send("GET", "/departments?limit=2&cursor="+first.NextCursor, nil), 200)
	all := names(append(first.Items, next.Items...), func(d api.Department) string { return d.Name })
	if !slices.Equal(all, []string{"Finance", "Logistics", "Sales"}) {
		t.Errorf("departments = %v", all)
	}
	path := "/departments/" + last.Id
	if got := expect[api.Department](admin, admin.send("PATCH", path, fields{"ownerUserId": adminID}), 200); got.Name != "Logistics" || *got.OwnerUserId != adminID {
		t.Errorf("with an owner: %+v", got)
	}
	if got := expect[api.Department](admin, admin.send("PATCH", path, fields{"name": "Delivery"}), 200); got.OwnerUserId == nil {
		t.Error("renaming removed the owner")
	}
	if got := expect[api.Department](admin, admin.send("PATCH", path, fields{"ownerUserId": nil}), 200); got.OwnerUserId != nil {
		t.Error("the owner was not removed")
	}
	admin.fails(admin.send("PATCH", path, fields{"name": "Sales"}), 409, "already_exists")
	admin.fails(admin.send("PATCH", path, fields{"ownerUserId": goneID}), 422, "validation_failed")
}

func TestProcessesAndWhoSeesThem(t *testing.T) {
	c := newClient(t)
	admin, _ := c.person("admin@example.test", "tenant_admin")
	owner, ownerID := c.person("owner@example.test", "process_owner")
	second, secondID := c.person("second@example.test", "process_owner")
	builder, builderID := c.person("builder@example.test", "builder")
	manager, managerID := c.person("manager@example.test", "manager")
	staff, _ := c.person("staff@example.test", "staff")
	sales := expect[api.Department](admin, admin.send("POST", "/departments", fields{"name": "Sales"}), 201).Id
	finance := expect[api.Department](admin, admin.send("POST", "/departments", fields{"name": "Finance"}), 201).Id
	expect[api.User](admin, admin.send("PUT", "/users/"+managerID+"/roles", fields{"roles": []fields{{"role": "manager", "departmentId": finance}}}), 200)

	order := fields{"departmentId": sales, "name": "Order to cash", "ownerUserId": ownerID, "recordPrefix": "ORD"}
	process := expect[api.Process](builder, builder.send("POST", "/processes", order), 201)
	if process.Status != "draft" || process.Department.Name != "Sales" || process.Owner.Id != ownerID || len(process.AllowedActions) != 0 {
		t.Errorf("process = %+v", process)
	}
	builder.fails(builder.send("POST", "/processes", order), 409, "already_exists")
	expect[api.Process](second, second.send("POST", "/processes", fields{"departmentId": finance, "name": "Pay suppliers", "ownerUserId": secondID, "recordPrefix": "PAY"}), 201)
	for field, value := range map[string]any{"ownerUserId": builderID, "departmentId": uuid.New().String(), "recordPrefix": "ord", "name": " "} {
		body := fields{"departmentId": sales, "name": "Another", "ownerUserId": ownerID, "recordPrefix": "ANO"}
		body[field] = value
		if problem := builder.fails(builder.send("POST", "/processes", body), 422, "validation_failed"); *problem.Details[0].Field != field {
			t.Errorf("%s: %+v", field, problem)
		}
	}

	both := []string{"Order to cash", "Pay suppliers"}
	for name, one := range map[string]struct {
		browser *client
		want    []string
	}{
		"admin": {admin, both}, "builder": {builder, both}, "owner": {owner, both[:1]}, "second owner": {second, both[1:]},
		"manager of finance": {manager, both[1:]}, "staff": {staff, []string{}},
	} {
		got := names(expect[page[api.Process]](one.browser, one.browser.send("GET", "/processes", nil), 200).Items, processName)
		if !slices.Equal(got, one.want) {
			t.Errorf("%s sees %v, want %v", name, got, one.want)
		}
		status := one.browser.send("GET", "/processes/"+process.Id, nil).StatusCode
		if want := map[bool]int{true: 200, false: 404}[slices.Contains(one.want, "Order to cash")]; status != want {
			t.Errorf("%s opens the process: %d, want %d", name, status, want)
		}
	}
	filtered := expect[page[api.Process]](admin, admin.send("GET", "/processes?status=draft&q=PAY&departmentId="+finance, nil), 200)
	if len(filtered.Items) != 1 {
		t.Errorf("filtered = %+v", filtered)
	}
	first := expect[page[api.Process]](admin, admin.send("GET", "/processes?limit=1", nil), 200)
	next := expect[page[api.Process]](admin, admin.send("GET", "/processes?limit=1&cursor="+first.NextCursor, nil), 200)
	if first.Items[0].Id == next.Items[0].Id || next.NextCursor != "" {
		t.Error("paging repeats or continues")
	}

	// Only current process owners can be chosen, and only their ID and name are shown.
	expect[api.User](admin, admin.send("POST", "/users", fields{"email": "new@example.test", "name": "Invited Owner", "kind": "staff", "roles": []fields{{"role": "process_owner"}}}), 201)
	_, leftID := c.person("left@example.test", "process_owner")
	expect[api.User](admin, admin.send("POST", "/users/"+leftID+"/deactivate", nil), 200)
	var owners []map[string]string
	for address := "/processes/owners?limit=2"; address != ""; {
		got := expect[page[map[string]string]](builder, builder.send("GET", address, nil), 200)
		owners = append(owners, got.Items...)
		if address = ""; got.NextCursor != "" {
			address = "/processes/owners?limit=2&cursor=" + got.NextCursor
		}
	}
	ids := names(owners, func(owner map[string]string) string { return owner["id"] })
	if len(owners) != 3 || !slices.Contains(ids, ownerID) || !slices.Contains(ids, secondID) || len(owners[0]) != 2 {
		t.Errorf("owners = %v", owners)
	}

	path := "/processes/" + process.Id
	if got := expect[api.Process](owner, owner.send("PATCH", path, fields{"name": "Sales orders"}), 200); got.Name != "Sales orders" || len(got.AllowedActions) != 2 {
		t.Errorf("renamed = %+v", got)
	}
	second.fails(second.send("PATCH", path, fields{"name": "Stolen"}), 404, "not_found")
	staff.fails(staff.send("PATCH", path, fields{"name": "Stolen"}), 404, "not_found")
	builder.fails(builder.send("PATCH", path, fields{"name": "Stolen"}), 403, "not_allowed")
	builder.fails(builder.send("PATCH", path, fields{"ownerUserId": secondID}), 403, "not_allowed")
	admin.fails(admin.send("PATCH", path, fields{"name": "Stolen"}), 403, "not_allowed")
	admin.fails(admin.send("PATCH", path, fields{"name": "Stolen", "ownerUserId": secondID}), 403, "not_allowed")

	// The owner leaves, and an admin hands the process over.
	expect[api.User](admin, admin.send("POST", "/users/"+ownerID+"/deactivate", nil), 200)
	admin.fails(admin.send("PATCH", path, fields{"ownerUserId": ownerID + "x"}), 422, "validation_failed")
	admin.fails(admin.send("PATCH", path, fields{"ownerUserId": builderID}), 422, "validation_failed")
	if got := expect[api.Process](admin, admin.send("PATCH", path, fields{"ownerUserId": secondID}), 200); got.Owner.Id != secondID {
		t.Errorf("handed over = %+v", got)
	}
	admin.fails(admin.send("PATCH", path, fields{"ownerUserId": ownerID}), 422, "validation_failed") // Has left.
	if got := expect[page[api.Process]](second, second.send("GET", "/processes", nil), 200); len(got.Items) != 2 {
		t.Errorf("the new owner sees %+v", got)
	}
	events := c.rows("SELECT action || ' ' || metadata::text FROM events.event_log WHERE subject_type = 'process' ORDER BY recorded_at, id")
	if len(events) != 4 || events[3] != `owner_changed {"ownerUserId": "`+secondID+`"}` {
		t.Errorf("events = %v", events)
	}
	// Without the role, owning is not enough.
	expect[api.User](admin, admin.send("PUT", "/users/"+secondID+"/roles", fields{"roles": []fields{{"role": "staff"}}}), 200)
	second.fails(second.send("PATCH", path, fields{"name": "Mine"}), 404, "not_found")
	expect[api.User](admin, admin.send("PUT", "/users/"+secondID+"/roles", fields{"roles": []fields{{"role": "builder"}}}), 200)
	second.fails(second.send("PATCH", path, fields{"name": "Mine"}), 403, "not_allowed")
	if got := expect[api.Process](second, second.send("GET", path, nil), 200); len(got.AllowedActions) != 0 {
		t.Errorf("actions without the role = %v", got.AllowedActions)
	}
}

func TestARepeatedRequestHasOneEffect(t *testing.T) {
	c := newClient(t)
	admin, _ := c.person("admin@example.test", "tenant_admin")
	body := fields{"name": "Sales"}
	admin.key = "none"
	admin.fails(admin.send("POST", "/departments", body), 400, "bad_request")
	admin.key = "not-a-uuid"
	admin.fails(admin.send("POST", "/departments", body), 400, "bad_request")

	admin.key = uuid.New().String()
	first := expect[api.Department](admin, admin.send("POST", "/departments", body), 201)
	response := admin.send("POST", "/departments", body)
	if again := expect[api.Department](admin, response, 201); again != first || response.Header.Get("Idempotency-Replayed") != "true" {
		t.Errorf("the repeat gave %+v, %v", again, response.Header)
	}
	admin.fails(admin.send("POST", "/departments", fields{"name": "Finance"}), 422, "idempotency_key_reused")
	admin.fails(admin.send("PATCH", "/departments/"+first.Id, body), 422, "idempotency_key_reused")

	// The same key of another person is another request.
	second, _ := c.person("second@example.test", "tenant_admin")
	second.key = admin.key
	second.fails(second.send("POST", "/departments", body), 409, "already_exists")

	// Many at once: one is added, and every answer is that one or "still running".
	admin.key = uuid.New().String()
	statuses := make(chan int, 8)
	for range 8 {
		one := admin.browser()
		one.cookies["__Host-sl_access"] = admin.cookies["__Host-sl_access"]
		go func() { statuses <- one.send("POST", "/departments", fields{"name": "Parallel"}).StatusCode }()
	}
	for range 8 {
		if status := <-statuses; status != 201 && status != 409 {
			t.Errorf("at once: %d", status)
		}
	}
	if got := c.rows("SELECT count(*)::text FROM core.departments WHERE name = 'Parallel'"); got[0] != "1" {
		t.Errorf("%s departments were added", got[0])
	}
	expect[api.Department](admin, admin.send("POST", "/departments", fields{"name": "Parallel"}), 201)

	// A request that was cut off blocks a repeat for a minute only.
	c.run("UPDATE core.idempotency_keys SET response_status = NULL, response_body = NULL WHERE idempotency_key = $1", admin.key)
	admin.fails(admin.send("POST", "/departments", fields{"name": "Parallel"}), 409, "request_in_progress")
	c.run(`WITH old AS (DELETE FROM core.idempotency_keys WHERE idempotency_key = $1 RETURNING *)
		INSERT INTO core.idempotency_keys (tenant_id, id, actor_id, idempotency_key, request_hash, expires_at, created_at)
		SELECT tenant_id, gen_random_uuid(), actor_id, idempotency_key, request_hash, expires_at, now() - interval '61 seconds' FROM old`, admin.key)
	admin.fails(admin.send("POST", "/departments", fields{"name": "Parallel"}), 409, "already_exists")

	// Trouble that passes is not kept as the answer.
	calls, answers := 0, []int{500, 429, 401, 200}
	c.router.Route("/api/v1/synthetic", func(router chi.Router) {
		handlers := authhttp.New(c.accounts, &counter{uses: map[string]int{}}, platform.Addresses{}, slog.New(slog.DiscardHandler))
		handlers.Guard(router).Create("/", authhttp.AnyAccount, func(w http.ResponseWriter, _ *http.Request, _ services.Principal) error {
			calls++
			w.WriteHeader(answers[calls-1])
			return nil
		})
	})
	admin.key = uuid.New().String()
	for _, status := range append(answers, 200) {
		admin.nothing(admin.send("POST", "/synthetic/", nil), status)
	}
	if calls != 4 {
		t.Errorf("the request ran %d times", calls)
	}
}

func TestOwnProfileAndPassword(t *testing.T) {
	c := newClient(t)
	person, _ := c.person("person@example.test", "staff")
	other := c.browser()
	expect[api.SignInResult](other, other.send("POST", "/auth/sign-in", c.details("person@example.test", password)), 200)

	session := expect[api.Session](person, person.send("PATCH", "/me", fields{"name": "Renamed", "timeZone": "Europe/London"}), 200)
	if session.User.Name != "Renamed" || session.User.TimeZone != "Europe/London" {
		t.Errorf("session = %+v", session.User)
	}
	if again := expect[api.Session](person, person.send("GET", "/auth/session", nil), 200); again.User != session.User {
		t.Errorf("saved = %+v", again.User)
	}
	for _, zone := range []string{"", "Local", "Nowhere/City", "../../etc/passwd"} {
		person.fails(person.send("PATCH", "/me", fields{"timeZone": zone}), 422, "validation_failed")
	}
	person.fails(person.send("PATCH", "/me", fields{}), 422, "validation_failed")

	replacement := "synthetic password 2"
	person.fails(person.send("POST", "/me/password", fields{"currentPassword": "wrong", "newPassword": replacement}), 422, "validation_failed")
	person.fails(person.send("POST", "/me/password", fields{"currentPassword": password, "newPassword": "short"}), 422, "validation_failed")
	person.nothing(person.send("POST", "/me/password", fields{"currentPassword": password, "newPassword": replacement}), 204)
	expect[api.Session](person, person.send("GET", "/auth/session", nil), 200)
	other.fails(other.send("GET", "/auth/session", nil), 401, "session_expired")
	expect[api.SignInResult](other, other.send("POST", "/auth/sign-in", c.details("person@example.test", replacement)), 200)

	person.nothing(person.send("POST", "/client-errors", fields{"message": "TypeError", "path": "/app?token=secret-value", "release": "1"}), 204)
	person.fails(person.send("POST", "/client-errors", fields{"message": "", "path": "/", "release": "1"}), 422, "validation_failed")
	if log := c.log.String(); !strings.Contains(log, "TypeError") || strings.Contains(log, "secret-value") {
		t.Error("the report was logged wrongly")
	}
	for range 10 {
		person.send("POST", "/me/password", fields{"currentPassword": "wrong", "newPassword": replacement})
	}
	person.fails(person.send("POST", "/me/password", fields{"currentPassword": replacement, "newPassword": password}), 429, "rate_limited")
}

// Without a lock, both would succeed and nobody could manage the workspace.
func TestTwoAdminsCannotRemoveEachOther(t *testing.T) {
	c := newClient(t)
	first, firstID := c.person("first@example.test", "tenant_admin")
	second, secondID := c.person("second@example.test", "tenant_admin")
	for range 5 {
		done := make(chan struct{})
		for browser, target := range map[*client]string{first: secondID, second: firstID} {
			go func() {
				browser.send("POST", "/users/"+target+"/deactivate", nil)
				done <- struct{}{}
			}()
		}
		<-done
		<-done
		if left := c.rows("SELECT id::text FROM core.users WHERE status = 'active'"); len(left) != 1 {
			t.Fatalf("%d admins are left", len(left))
		}
		c.run("UPDATE core.users SET status = 'active'")
		c.run("UPDATE core.sessions SET revoked_at = NULL")
	}
}

// A request can pass the role check just before the caller loses the role.
func TestALostRoleCountsDuringTheRequest(t *testing.T) {
	c := newClient(t)
	admin, id := c.person("admin@example.test", "tenant_admin")
	_, other := c.person("other@example.test", "tenant_admin")
	caller, err := c.accounts.Authenticate(t.Context(), admin.cookies["__Host-sl_access"].Value, true)
	if err != nil {
		t.Fatal(err)
	}
	c.run("DELETE FROM core.role_assignments WHERE user_id = $1", id)
	if _, err := c.accounts.Deactivate(t.Context(), caller, uuid.MustParse(other)); !errors.Is(err, services.ErrNotAllowed) {
		t.Errorf("error = %v", err)
	}
}

func TestLimitsForSignedInPeople(t *testing.T) {
	c := newClient(t)
	busy, _ := c.person("busy@example.test", "staff")
	other, _ := c.person("other@example.test", "staff")
	report := fields{"message": "synthetic", "path": "/", "release": "1"}
	for range 60 {
		busy.nothing(busy.send("POST", "/client-errors", report), 204)
	}
	response := busy.send("POST", "/client-errors", report)
	if response.Header.Get("Retry-After") == "" || response.Header.Get("RateLimit-Limit") != "60" {
		t.Errorf("headers = %v", response.Header)
	}
	busy.fails(response, 429, "rate_limited")
	expect[page[api.Department]](busy, busy.send("GET", "/departments", nil), 200) // Reads count separately.
	other.nothing(other.send("POST", "/client-errors", report), 204)
}
