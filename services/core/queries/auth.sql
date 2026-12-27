-- name: AddUser :exec
INSERT INTO core.users (tenant_id, id, kind, email, name)
VALUES (@tenant_id, @id, @kind, @email, @name);

-- name: AddRoleAssignment :exec
INSERT INTO core.role_assignments (tenant_id, id, user_id, role)
VALUES (@tenant_id, @id, @user_id, @role);

-- name: LockInvitedAdmin :one
SELECT admin.id, admin.name FROM core.users AS admin
WHERE admin.tenant_id = @tenant_id AND admin.email = @email AND admin.status = 'invited'
  AND EXISTS (
    SELECT FROM core.role_assignments AS held
    WHERE held.tenant_id = admin.tenant_id AND held.user_id = admin.id AND held.role = 'tenant_admin')
FOR UPDATE;

-- name: EndOneTimeTokens :exec
UPDATE core.one_time_tokens SET expires_at = @at, updated_at = @at
WHERE tenant_id = @tenant_id AND user_id = @user_id AND purpose = @purpose
  AND used_at IS NULL AND expires_at > @at;

-- name: AddOneTimeToken :exec
INSERT INTO core.one_time_tokens (tenant_id, id, user_id, purpose, token_hash, expires_at)
VALUES (@tenant_id, @id, @user_id, @purpose, @token_hash, @expires_at);

-- name: GetUserByEmail :one
SELECT id, password_hash, status, locked_until FROM core.users
WHERE tenant_id = @tenant_id AND email = @email;

-- name: LockUser :one
SELECT id, kind, email, name, password_hash, totp_secret, totp_enabled_at, totp_last_step, status,
  failed_sign_ins, locked_until
FROM core.users WHERE tenant_id = @tenant_id AND id = @id FOR UPDATE;

-- name: SetSignInFailures :exec
UPDATE core.users SET failed_sign_ins = @failed_sign_ins, locked_until = @locked_until, updated_at = @at
WHERE tenant_id = @tenant_id AND id = @id;

-- name: ActivateUser :exec
UPDATE core.users SET name = @name, password_hash = @password_hash, status = 'active', updated_at = @at
WHERE tenant_id = @tenant_id AND id = @id;

-- name: SetPassword :exec
UPDATE core.users SET password_hash = @password_hash, failed_sign_ins = 0, locked_until = NULL, updated_at = @at
WHERE tenant_id = @tenant_id AND id = @id;

-- name: SetTwoFactor :exec
UPDATE core.users SET totp_secret = @totp_secret, totp_enabled_at = @totp_enabled_at,
  totp_last_step = @totp_last_step, updated_at = @at
WHERE tenant_id = @tenant_id AND id = @id;

-- name: ListRoleAssignments :many
SELECT role, department_id FROM core.role_assignments
WHERE tenant_id = @tenant_id AND user_id = @user_id ORDER BY role, department_id;

-- name: HasRole :one
SELECT EXISTS (SELECT FROM core.role_assignments
  WHERE tenant_id = @tenant_id AND user_id = @user_id AND role = @role);

-- name: LockAdmins :many
SELECT admin.id, admin.email, admin.status, admin.totp_enabled_at FROM core.users AS admin
WHERE admin.tenant_id = @tenant_id AND EXISTS (
  SELECT FROM core.role_assignments AS held
  WHERE held.tenant_id = admin.tenant_id AND held.user_id = admin.id AND held.role = 'tenant_admin')
ORDER BY admin.id FOR UPDATE;

-- name: GetOpenToken :one
SELECT id, user_id FROM core.one_time_tokens
WHERE tenant_id = @tenant_id AND purpose = @purpose AND token_hash = @token_hash
  AND used_at IS NULL AND expires_at > @at;

-- name: UseToken :execrows
UPDATE core.one_time_tokens SET used_at = @at::timestamptz, updated_at = @at
WHERE tenant_id = @tenant_id AND id = @id AND used_at IS NULL AND expires_at > @at;

-- name: GetInvitation :one
SELECT tenant.name AS company_name, invited.email FROM core.one_time_tokens AS token
JOIN core.users AS invited ON invited.tenant_id = token.tenant_id AND invited.id = token.user_id
JOIN core.tenants AS tenant ON tenant.id = token.tenant_id
WHERE token.tenant_id = @tenant_id AND token.purpose = 'invitation' AND token.token_hash = @token_hash
  AND token.used_at IS NULL AND token.expires_at > @at AND invited.status = 'invited'
  AND tenant.status <> 'suspended';

-- name: AddRecoveryCode :exec
INSERT INTO core.recovery_codes (tenant_id, id, user_id, code_hash)
VALUES (@tenant_id, @id, @user_id, @code_hash);

-- name: UseRecoveryCode :execrows
UPDATE core.recovery_codes SET used_at = @at::timestamptz, updated_at = @at
WHERE tenant_id = @tenant_id AND user_id = @user_id AND code_hash = @code_hash AND used_at IS NULL;

-- name: DeleteRecoveryCodes :exec
DELETE FROM core.recovery_codes WHERE tenant_id = @tenant_id AND user_id = @user_id;

-- name: AddSession :exec
INSERT INTO core.sessions (tenant_id, id, user_id, access_hash, access_expires_at, refresh_hash,
  last_seen_at, expires_at, user_agent)
VALUES (@tenant_id, @id, @user_id, @access_hash, @access_expires_at, @refresh_hash,
  @last_seen_at, @expires_at, @user_agent);

-- name: GetSessionByAccess :one
SELECT session.id, session.user_id, session.last_seen_at, session.expires_at,
  person.kind, person.email, person.name, person.totp_enabled_at,
  coalesce(person.time_zone, tenant.time_zone)::text AS time_zone, tenant.name AS tenant_name
FROM core.sessions AS session
JOIN core.users AS person ON person.tenant_id = session.tenant_id AND person.id = session.user_id
JOIN core.tenants AS tenant ON tenant.id = session.tenant_id
WHERE session.tenant_id = @tenant_id AND session.access_hash = @access_hash
  AND session.revoked_at IS NULL AND session.access_expires_at > @at AND session.expires_at > @at
  AND session.last_seen_at > @idle_since AND person.status = 'active' AND tenant.status <> 'suspended';

-- name: LockSessionByRefresh :one
SELECT id, user_id, refresh_hash, last_seen_at, expires_at FROM core.sessions
WHERE tenant_id = @tenant_id AND revoked_at IS NULL
  AND (refresh_hash = @refresh_hash OR previous_refresh_hash = @refresh_hash)
FOR UPDATE;

-- name: RenewSession :exec
UPDATE core.sessions SET access_hash = @access_hash, access_expires_at = @access_expires_at,
  previous_refresh_hash = refresh_hash, refresh_hash = @refresh_hash, updated_at = @at
WHERE tenant_id = @tenant_id AND id = @id;

-- name: TouchSession :exec
UPDATE core.sessions SET last_seen_at = @at, updated_at = @at
WHERE tenant_id = @tenant_id AND id = @id AND last_seen_at < @at;

-- name: EndSession :exec
UPDATE core.sessions SET revoked_at = @at::timestamptz, updated_at = @at
WHERE tenant_id = @tenant_id AND id = @id AND revoked_at IS NULL;

-- name: EndSessionsOfUser :exec
UPDATE core.sessions SET revoked_at = @at::timestamptz, updated_at = @at
WHERE tenant_id = @tenant_id AND user_id = @user_id AND revoked_at IS NULL;
