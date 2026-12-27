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
