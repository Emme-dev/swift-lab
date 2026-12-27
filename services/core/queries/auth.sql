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
  failed_sign_ins, locked_until, department_id, time_zone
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

-- name: EndOtherSessions :exec
UPDATE core.sessions SET revoked_at = @at::timestamptz, updated_at = @at
WHERE tenant_id = @tenant_id AND user_id = @user_id AND id <> @keep AND revoked_at IS NULL;

-- name: InviteUser :exec
INSERT INTO core.users (tenant_id, id, kind, email, name, department_id)
VALUES (@tenant_id, @id, 'staff', @email, @name, sqlc.narg('department_id'));

-- name: AddRole :exec
INSERT INTO core.role_assignments (tenant_id, id, user_id, role, department_id)
VALUES (@tenant_id, @id, @user_id, @role, sqlc.narg('department_id'));

-- name: RemoveRole :exec
DELETE FROM core.role_assignments
WHERE tenant_id = @tenant_id AND user_id = @user_id AND role = @role
  AND department_id IS NOT DISTINCT FROM sqlc.narg('department_id')::uuid;

-- name: ChangeUser :exec
UPDATE core.users SET name = @name, department_id = sqlc.narg('department_id'), updated_at = @at
WHERE tenant_id = @tenant_id AND id = @id;

-- name: ChangeOwnProfile :exec
UPDATE core.users SET name = @name, time_zone = sqlc.narg('time_zone'), updated_at = @at
WHERE tenant_id = @tenant_id AND id = @id;

-- name: CountActiveAdmins :one
SELECT count(*) FROM core.users AS admin
WHERE admin.tenant_id = @tenant_id AND admin.status = 'active' AND EXISTS (
  SELECT FROM core.role_assignments AS held
  WHERE held.tenant_id = admin.tenant_id AND held.user_id = admin.id AND held.role = 'tenant_admin');

-- name: SetUserStatus :exec
UPDATE core.users SET status = @status, updated_at = @at WHERE tenant_id = @tenant_id AND id = @id;

-- name: ListUsers :many
SELECT person.id, person.name, person.email, person.kind, person.status, person.department_id,
  (person.totp_enabled_at IS NOT NULL)::boolean AS has_two_factor
FROM core.users AS person
WHERE person.tenant_id = @tenant_id
  AND (sqlc.narg('id')::uuid IS NULL OR person.id = sqlc.narg('id'))
  AND (sqlc.narg('search')::text IS NULL
    OR strpos(lower(person.name), lower(sqlc.narg('search'))) > 0
    OR strpos(person.email, lower(sqlc.narg('search'))) > 0)
  AND (@statuses::text[] IS NULL OR person.status = ANY (@statuses::text[]))
  AND (@departments::uuid[] IS NULL OR person.department_id = ANY (@departments::uuid[]))
  AND (@roles::text[] IS NULL OR EXISTS (
    SELECT FROM core.role_assignments AS held
    WHERE held.tenant_id = person.tenant_id AND held.user_id = person.id AND held.role = ANY (@roles::text[])))
  AND (sqlc.narg('after_id')::uuid IS NULL
    OR (person.name, person.id) > (sqlc.narg('after_name')::text, sqlc.narg('after_id')::uuid))
ORDER BY person.name, person.id LIMIT @size;

-- name: ListLastSeen :many
SELECT user_id, max(last_seen_at)::timestamptz AS last_seen_at FROM core.sessions
WHERE tenant_id = @tenant_id AND user_id = ANY (@user_ids::uuid[]) GROUP BY user_id;

-- name: ListRolesOf :many
SELECT user_id, role, department_id FROM core.role_assignments
WHERE tenant_id = @tenant_id AND user_id = ANY (@user_ids::uuid[]) ORDER BY role, department_id;

-- name: ListStaff :many
SELECT person.id, person.name,
  EXISTS (SELECT FROM core.role_assignments AS held
    WHERE held.tenant_id = person.tenant_id AND held.user_id = person.id AND held.role = 'process_owner') AS is_process_owner,
  (person.kind = 'staff' AND person.status IN ('invited', 'active'))::boolean AS is_current
FROM core.users AS person WHERE person.tenant_id = @tenant_id AND person.id = ANY (@ids::uuid[]);

-- name: DeleteOldRequests :exec
DELETE FROM core.idempotency_keys WHERE tenant_id = @tenant_id AND (expires_at <= @at
  OR (response_status IS NULL AND actor_id = @actor_id AND idempotency_key = @idempotency_key AND created_at <= @abandoned));

-- name: AddRequest :execrows
INSERT INTO core.idempotency_keys (tenant_id, id, actor_id, idempotency_key, request_hash, expires_at, created_at)
VALUES (@tenant_id, @id, @actor_id, @idempotency_key, @request_hash, @expires_at, @at)
ON CONFLICT (tenant_id, actor_id, idempotency_key) DO NOTHING;

-- name: GetRequest :one
SELECT request_hash, response_status, response_body FROM core.idempotency_keys
WHERE tenant_id = @tenant_id AND actor_id = @actor_id AND idempotency_key = @idempotency_key;

-- name: FinishRequest :exec
UPDATE core.idempotency_keys SET response_status = @response_status::smallint, response_body = @response_body, updated_at = @at
WHERE tenant_id = @tenant_id AND id = @id;

-- name: ForgetRequest :exec
DELETE FROM core.idempotency_keys WHERE tenant_id = @tenant_id AND id = @id;
-- name: AddIdentity :exec
INSERT INTO core.external_identities (tenant_id, id, user_id, provider, subject)
VALUES (@tenant_id, @id, @user_id, @provider, @subject);

-- name: FindIdentity :one
SELECT user_id FROM core.external_identities
WHERE tenant_id = @tenant_id AND provider = @provider AND subject = @subject;

-- name: HasIdentity :one
SELECT EXISTS (SELECT FROM core.external_identities WHERE tenant_id = @tenant_id AND user_id = @user_id);
