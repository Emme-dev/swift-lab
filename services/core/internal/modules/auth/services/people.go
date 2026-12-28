package services

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres/db"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/schema"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/auth/domain"
	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

const (
	invited     = "invited"
	deactivated = "deactivated"
)

// User is what an admin sees of a person.
type User struct {
	db.ListUsersRow
	Roles      []Role
	LastSeenAt *time.Time
	// AllowedActions is what an admin may do now.
	AllowedActions []string
}

// UserFilter limits a list. An empty field does not limit it.
type UserFilter struct {
	Search                       *string
	Statuses, Roles, Departments []string
	AfterName, AfterID           *string
	Size                         int
}

// Users returns one page, sorted by name.
func (a *Accounts) Users(ctx context.Context, caller Principal, filter UserFilter) (users []User, err error) {
	if err := caller.RequireAdmin(); err != nil {
		return nil, err
	}
	err = a.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) (err error) {
		users, err = a.readUsers(ctx, tx, caller, db.ListUsersParams{
			TenantID: caller.TenantID.String(), Search: filter.Search, Statuses: filter.Statuses, Roles: filter.Roles,
			Departments: filter.Departments, AfterName: filter.AfterName, AfterID: filter.AfterID, Size: int32(filter.Size),
		})
		return err
	})
	return users, err
}

// User returns one person.
func (a *Accounts) User(ctx context.Context, caller Principal, userID uuid.UUID) (user User, err error) {
	if err := caller.RequireAdmin(); err != nil {
		return User{}, err
	}
	err = a.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) (err error) {
		user, err = a.readUser(ctx, tx, caller, userID)
		return err
	})
	return user, err
}

func (a *Accounts) readUser(ctx context.Context, tx pgx.Tx, caller Principal, userID uuid.UUID) (User, error) {
	id := userID.String()
	found, err := a.readUsers(ctx, tx, caller, db.ListUsersParams{TenantID: caller.TenantID.String(), ID: &id, Size: 1})
	if err != nil {
		return User{}, err
	}
	if len(found) == 0 {
		return User{}, ErrNoSuchUser
	}
	return found[0], nil
}

func (a *Accounts) readUsers(ctx context.Context, tx pgx.Tx, caller Principal, filter db.ListUsersParams) ([]User, error) {
	queries := db.New(tx)
	rows, err := queries.ListUsers(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("read users: %w", err)
	}
	admins, err := queries.CountActiveAdmins(ctx, filter.TenantID)
	if err != nil {
		return nil, fmt.Errorf("count admins: %w", err)
	}
	ids := make([]string, len(rows))
	users := make([]User, len(rows))
	for i, row := range rows {
		ids[i], users[i].ListUsersRow = row.ID, row
	}
	roles, err := queries.ListRolesOf(ctx, db.ListRolesOfParams{TenantID: filter.TenantID, UserIds: ids})
	if err != nil {
		return nil, fmt.Errorf("read roles: %w", err)
	}
	for _, role := range roles {
		i := slices.Index(ids, role.UserID)
		users[i].Roles = append(users[i].Roles, Role{Name: role.Role, DepartmentID: role.DepartmentID})
	}
	seen, err := queries.ListLastSeen(ctx, db.ListLastSeenParams{TenantID: filter.TenantID, UserIds: ids})
	if err != nil {
		return nil, fmt.Errorf("read last activity: %w", err)
	}
	for _, one := range seen {
		users[slices.Index(ids, one.UserID)].LastSeenAt = &one.LastSeenAt
	}
	for i := range users {
		isLast := admins == 1 && users[i].Status == active &&
			slices.ContainsFunc(users[i].Roles, func(role Role) bool { return role.Name == domain.TenantAdmin })
		users[i].AllowedActions = actionsOn(users[i], isLast, users[i].ID == caller.UserID.String())
	}
	return users, nil
}

func actionsOn(user User, isLastAdmin, isSelf bool) []string {
	actions := []string{"update", "change_roles"}
	if user.Status == invited {
		actions = append(actions, "resend_invitation")
	}
	switch {
	case user.Status == deactivated:
		actions = append(actions, "reactivate")
	case !isLastAdmin:
		actions = append(actions, "deactivate")
	}
	if user.HasTwoFactor && !isSelf {
		actions = append(actions, "reset_two_factor")
	}
	return actions
}

// lockAdmins makes changes to admins happen one after the other, and checks that the caller still is
// one. Otherwise two admins could remove each other at the same moment.
func (a *Accounts) lockAdmins(ctx context.Context, tx pgx.Tx, caller Principal) ([]db.LockAdminsRow, error) {
	if err := caller.RequireAdmin(); err != nil {
		return nil, err
	}
	admins, err := db.New(tx).LockAdmins(ctx, caller.TenantID.String())
	if err != nil {
		return nil, fmt.Errorf("read admins: %w", err)
	}
	for _, admin := range admins {
		if admin.ID == caller.UserID.String() && admin.Status == active && admin.TotpEnabledAt != nil {
			return admins, nil
		}
	}
	return nil, ErrNotAllowed
}

// keepAnAdmin refuses a change that would leave the workspace without an active admin.
func keepAnAdmin(admins []db.LockAdminsRow, leaving string) error {
	for _, admin := range admins {
		if admin.ID != leaving && admin.Status == active {
			return nil
		}
	}
	return ErrLastAdmin
}

// manage changes one person for an admin, and returns the result.
func (a *Accounts) manage(ctx context.Context, caller Principal, userID uuid.UUID, work func(tx pgx.Tx, user person, admins []db.LockAdminsRow) error) (user User, err error) {
	err = a.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) error {
		admins, err := a.lockAdmins(ctx, tx, caller)
		if err != nil {
			return err
		}
		locked, err := a.lock(ctx, tx, caller.TenantID, userID.String())
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNoSuchUser
		}
		if err != nil {
			return err
		}
		if err := work(tx, locked, admins); err != nil {
			return err
		}
		user, err = a.readUser(ctx, tx, caller, userID)
		return err
	})
	if err != nil {
		return User{}, err
	}
	return user, nil
}

// NewUser is a member of staff to invite.
type NewUser struct {
	Email, Name  string
	DepartmentID *string
	Roles        []Role
}

// InviteUser adds a member of staff and sends the invitation. If the email fails, an admin sends it
// again.
func (a *Accounts) InviteUser(ctx context.Context, caller Principal, user NewUser) (User, error) {
	name, err := domain.NormalizeName(user.Name)
	if err != nil {
		return User{}, err
	}
	email, err := domain.NormalizeEmail(user.Email)
	if err != nil {
		return User{}, err
	}
	if err := domain.CheckRoles(user.Roles); err != nil {
		return User{}, err
	}
	var added User
	var message ports.Email
	userID := uuid.NewV7()
	err = a.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) error {
		if _, err := a.lockAdmins(ctx, tx, caller); err != nil {
			return err
		}
		queries := db.New(tx)
		err := queries.InviteUser(ctx, db.InviteUserParams{
			TenantID: caller.TenantID.String(), ID: userID.String(), Email: email, Name: name, DepartmentID: user.DepartmentID,
		})
		if err != nil {
			return explain("add user", err)
		}
		if err := a.record(ctx, tx, caller.TenantID, &caller.UserID, schema.User, userID, "invited"); err != nil {
			return err
		}
		if err := a.changeRoles(ctx, tx, caller, userID, nil, user.Roles); err != nil {
			return err
		}
		message, err = a.invites.newInvitation(ctx, queries, caller.TenantID, userID, "work with", caller.TenantName, name, email)
		if err != nil {
			return err
		}
		added, err = a.readUser(ctx, tx, caller, userID)
		return err
	})
	if err != nil {
		return User{}, err
	}
	a.sendInvitation(ctx, message)
	return added, nil
}

func (a *Accounts) sendInvitation(ctx context.Context, message ports.Email) {
	a.later(ctx, "send invitation", func(ctx context.Context) error { return a.mailer.Send(ctx, message) })
}

func explain(what string, err error) error {
	var problem *pgconn.PgError
	if errors.As(err, &problem) {
		switch problem.ConstraintName {
		case "users_tenant_id_email_key":
			return ErrEmailTaken
		case "users_tenant_id_department_id_fkey", "role_assignments_tenant_id_department_id_fkey":
			return ErrNoDepartment
		}
	}
	return fmt.Errorf("%s: %w", what, err)
}

// ResendInvitation replaces the link of someone who has not accepted yet.
func (a *Accounts) ResendInvitation(ctx context.Context, caller Principal, userID uuid.UUID) error {
	var message ports.Email
	_, err := a.manage(ctx, caller, userID, func(tx pgx.Tx, user person, _ []db.LockAdminsRow) (err error) {
		if user.Status != invited {
			return ErrWrongState
		}
		if err := a.record(ctx, tx, caller.TenantID, &caller.UserID, schema.User, userID, "invited_again"); err != nil {
			return err
		}
		message, err = a.invites.newInvitation(ctx, db.New(tx), caller.TenantID, userID, "work with", caller.TenantName, user.Name, user.Email)
		return err
	})
	if err != nil {
		return err
	}
	a.sendInvitation(ctx, message)
	return nil
}

// ChangeUser sets a new name if there is one, and a new department if setDepartment is true.
func (a *Accounts) ChangeUser(ctx context.Context, caller Principal, userID uuid.UUID, name *string, setDepartment bool, departmentID *string) (User, error) {
	return a.manage(ctx, caller, userID, func(tx pgx.Tx, user person, _ []db.LockAdminsRow) error {
		if name != nil {
			valid, err := domain.NormalizeName(*name)
			if err != nil {
				return err
			}
			user.Name = valid
		}
		if setDepartment {
			user.DepartmentID = departmentID
		}
		err := db.New(tx).ChangeUser(ctx, db.ChangeUserParams{
			TenantID: caller.TenantID.String(), ID: user.ID, Name: user.Name, DepartmentID: user.DepartmentID, At: a.clock.Now(),
		})
		if err != nil {
			return explain("change user", err)
		}
		return a.record(ctx, tx, caller.TenantID, &caller.UserID, schema.User, userID, "changed")
	})
}

// ReplaceRoles gives a member of staff exactly these built-in roles. It applies to open sessions too,
// because roles are read on every request.
func (a *Accounts) ReplaceRoles(ctx context.Context, caller Principal, userID uuid.UUID, roles []Role) (User, error) {
	if err := domain.CheckRoles(roles); err != nil {
		return User{}, err
	}
	return a.manage(ctx, caller, userID, func(tx pgx.Tx, user person, admins []db.LockAdminsRow) error {
		if user.Kind != domain.Staff {
			return ErrWrongState
		}
		rows, err := db.New(tx).ListRoleAssignments(ctx, db.ListRoleAssignmentsParams{TenantID: caller.TenantID.String(), UserID: user.ID})
		if err != nil {
			return fmt.Errorf("read roles: %w", err)
		}
		var held []Role
		for _, row := range rows {
			held = append(held, Role{Name: row.Role, DepartmentID: row.DepartmentID})
		}
		isAdmin := func(role Role) bool { return role.Name == domain.TenantAdmin }
		if user.Status == active && slices.ContainsFunc(domain.Without(held, roles), isAdmin) {
			if err := keepAnAdmin(admins, user.ID); err != nil {
				return err
			}
		}
		return a.changeRoles(ctx, tx, caller, userID, held, roles)
	})
}

// changeRoles saves the difference, with one event for each department that limits a changed role.
func (a *Accounts) changeRoles(ctx context.Context, tx pgx.Tx, caller Principal, userID uuid.UUID, before, after []Role) error {
	queries, tenant := db.New(tx), caller.TenantID.String()
	type change struct{ added, removed []string }
	changes := map[string]*change{}
	in := func(role Role) *change {
		department := ""
		if role.DepartmentID != nil {
			department = *role.DepartmentID
		}
		if changes[department] == nil {
			changes[department] = &change{added: []string{}, removed: []string{}}
		}
		return changes[department]
	}
	for _, role := range domain.Without(before, after) {
		err := queries.RemoveRole(ctx, db.RemoveRoleParams{TenantID: tenant, UserID: userID.String(), Role: role.Name, DepartmentID: role.DepartmentID})
		if err != nil {
			return fmt.Errorf("remove role: %w", err)
		}
		in(role).removed = append(in(role).removed, role.Name)
	}
	for _, role := range domain.Without(after, before) {
		err := queries.AddRole(ctx, db.AddRoleParams{TenantID: tenant, ID: uuid.NewV7().String(), UserID: userID.String(), Role: role.Name, DepartmentID: role.DepartmentID})
		if err != nil {
			return explain("add role", err)
		}
		in(role).added = append(in(role).added, role.Name)
	}
	actor := caller.UserID.String()
	for department, change := range changes {
		metadata := map[string]*schema.Metadatum{}
		if len(change.added) > 0 {
			metadata["addedRoles"] = &schema.Metadatum{StringArray: change.added}
		}
		if len(change.removed) > 0 {
			metadata["removedRoles"] = &schema.Metadatum{StringArray: change.removed}
		}
		if department != "" {
			metadata["departmentId"] = &schema.Metadatum{String: &department}
		}
		err := a.events.Record(ctx, tx, caller.TenantID, schema.DomainEventData{
			Action: "roles_changed", ActorType: schema.ActorTypePerson, ActorID: &actor,
			SubjectType: schema.User, SubjectID: userID.String(), Metadata: metadata,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// Deactivate blocks sign-in, and ends sessions and links at once.
func (a *Accounts) Deactivate(ctx context.Context, caller Principal, userID uuid.UUID) (User, error) {
	return a.manage(ctx, caller, userID, func(tx pgx.Tx, user person, admins []db.LockAdminsRow) error {
		if user.Status != active && user.Status != invited {
			return ErrWrongState
		}
		if slices.ContainsFunc(admins, func(admin db.LockAdminsRow) bool { return admin.ID == user.ID && admin.Status == active }) {
			if err := keepAnAdmin(admins, user.ID); err != nil {
				return err
			}
		}
		if err := a.setStatus(ctx, tx, user, deactivated); err != nil {
			return err
		}
		if err := a.endSessions(ctx, tx, user); err != nil {
			return err
		}
		for _, purpose := range []string{invitation, passwordReset, challenge} {
			if err := a.endTokens(ctx, tx, user, purpose); err != nil {
				return err
			}
		}
		return a.record(ctx, tx, caller.TenantID, &caller.UserID, schema.User, userID, "deactivated")
	})
}

// Reactivate allows sign-in again. Someone who never accepted needs a new invitation.
func (a *Accounts) Reactivate(ctx context.Context, caller Principal, userID uuid.UUID) (User, error) {
	return a.manage(ctx, caller, userID, func(tx pgx.Tx, user person, _ []db.LockAdminsRow) error {
		if user.Status != deactivated {
			return ErrWrongState
		}
		status := active
		if user.PasswordHash == nil {
			accepted, err := db.New(tx).HasIdentity(ctx, db.HasIdentityParams{TenantID: caller.TenantID.String(), UserID: user.ID})
			if err != nil {
				return fmt.Errorf("find identity: %w", err)
			}
			if !accepted {
				status = invited
			}
		}
		if err := a.setStatus(ctx, tx, user, status); err != nil {
			return err
		}
		return a.record(ctx, tx, caller.TenantID, &caller.UserID, schema.User, userID, "reactivated")
	})
}

func (a *Accounts) setStatus(ctx context.Context, tx pgx.Tx, user person, status string) error {
	err := db.New(tx).SetUserStatus(ctx, db.SetUserStatusParams{TenantID: user.tenantID.String(), ID: user.ID, Status: status, At: a.clock.Now()})
	if err != nil {
		return fmt.Errorf("change status: %w", err)
	}
	return nil
}

// ChangeOwnProfile sets the person's name or time zone, and returns them as they are now.
func (a *Accounts) ChangeOwnProfile(ctx context.Context, caller Principal, name, timeZone *string) (Principal, error) {
	if name != nil {
		valid, err := domain.NormalizeName(*name)
		if err != nil {
			return Principal{}, err
		}
		name = &valid
	}
	if timeZone != nil {
		// "Local" would mean the time zone of the server.
		if _, err := time.LoadLocation(*timeZone); err != nil || *timeZone == "" || *timeZone == "Local" {
			return Principal{}, ErrTimeZone
		}
	}
	err := a.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) error {
		user, err := a.lock(ctx, tx, caller.TenantID, caller.UserID.String())
		if err != nil {
			return err
		}
		if name != nil {
			user.Name, caller.UserName = *name, *name
		}
		if timeZone != nil {
			user.TimeZone, caller.TimeZone = timeZone, *timeZone
		}
		err = db.New(tx).ChangeOwnProfile(ctx, db.ChangeOwnProfileParams{
			TenantID: caller.TenantID.String(), ID: user.ID, Name: user.Name, TimeZone: user.TimeZone, At: a.clock.Now(),
		})
		if err != nil {
			return fmt.Errorf("change profile: %w", err)
		}
		return a.record(ctx, tx, caller.TenantID, &caller.UserID, schema.User, caller.UserID, "changed")
	})
	if err != nil {
		return Principal{}, err
	}
	return caller, nil
}

// ChangeOwnPassword ends every other session, and every open link.
func (a *Accounts) ChangeOwnPassword(ctx context.Context, caller Principal, current, replacement string) error {
	if err := domain.CheckNewPassword(replacement); err != nil {
		return err
	}
	var before *string
	err := a.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) error {
		user, err := a.lock(ctx, tx, caller.TenantID, caller.UserID.String())
		before = user.PasswordHash
		return err
	})
	if err != nil {
		return err
	}
	var matches bool
	var hash string
	var broken error
	err = a.withPasswordCheck(ctx, func() {
		if matches, broken = domain.PasswordMatches(before, current); matches {
			hash = domain.HashPassword(replacement)
		}
	})
	if err := errors.Join(err, broken); err != nil {
		return fmt.Errorf("check password: %w", err)
	}
	if !matches {
		return ErrWrongPassword
	}
	return a.database.InTenant(ctx, caller.TenantID, func(tx pgx.Tx) error {
		user, err := a.lock(ctx, tx, caller.TenantID, caller.UserID.String())
		if err != nil {
			return err
		}
		if user.Status != active || user.PasswordHash == nil || *user.PasswordHash != *before {
			return ErrWrongPassword // Changed during the check.
		}
		queries, now := db.New(tx), a.clock.Now()
		err = queries.SetPassword(ctx, db.SetPasswordParams{TenantID: caller.TenantID.String(), ID: user.ID, PasswordHash: &hash, At: now})
		if err != nil {
			return fmt.Errorf("save password: %w", err)
		}
		err = queries.EndOtherSessions(ctx, db.EndOtherSessionsParams{
			TenantID: caller.TenantID.String(), UserID: user.ID, Keep: caller.SessionID.String(), At: now,
		})
		if err != nil {
			return fmt.Errorf("end other sessions: %w", err)
		}
		for _, purpose := range []string{passwordReset, challenge} {
			if err := a.endTokens(ctx, tx, user, purpose); err != nil {
				return err
			}
		}
		return a.record(ctx, tx, caller.TenantID, &caller.UserID, schema.User, caller.UserID, "password_changed")
	})
}

// StaffMember is what other modules may know about a person.
type StaffMember struct {
	ID, Name string
	// IsCurrent means staff who are active or invited. The order of the fields is that of the query.
	IsProcessOwner, IsCurrent bool
}

// ProcessOwners returns one page of the current staff with the process owner role, sorted by name. The
// caller checks who may see it.
func (a *Accounts) ProcessOwners(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, afterName, afterID *string, size int) ([]StaffMember, error) {
	rows, err := db.New(tx).ListUsers(ctx, db.ListUsersParams{
		TenantID: tenantID.String(), Statuses: []string{active, invited}, Roles: []string{domain.ProcessOwner},
		AfterName: afterName, AfterID: afterID, Size: int32(size),
	})
	if err != nil {
		return nil, fmt.Errorf("read process owners: %w", err)
	}
	owners := make([]StaffMember, len(rows))
	for i, row := range rows {
		owners[i] = StaffMember{ID: row.ID, Name: row.Name, IsProcessOwner: true, IsCurrent: true}
	}
	return owners, nil
}

// Staff finds people by ID, in the caller's transaction. Unknown IDs are missing from the result.
func (a *Accounts) Staff(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, ids ...string) (map[string]StaffMember, error) {
	rows, err := db.New(tx).ListStaff(ctx, db.ListStaffParams{TenantID: tenantID.String(), Ids: ids})
	if err != nil {
		return nil, fmt.Errorf("read staff: %w", err)
	}
	found := make(map[string]StaffMember, len(rows))
	for _, row := range rows {
		found[row.ID] = StaffMember(row)
	}
	return found, nil
}
