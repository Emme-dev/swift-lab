-- name: AddProcess :exec
INSERT INTO core.processes (tenant_id, id, department_id, name, owner_user_id, record_prefix)
VALUES (@tenant_id, @id, @department_id, @name, @owner_user_id, @record_prefix);

-- name: LockProcess :one
SELECT id, department_id, name, owner_user_id, status FROM core.processes
WHERE tenant_id = @tenant_id AND id = @id FOR UPDATE;

-- name: ChangeProcess :exec
UPDATE core.processes SET name = @name, owner_user_id = @owner_user_id, updated_at = now()
WHERE tenant_id = @tenant_id AND id = @id;

-- The caller may see all processes, their own, or those of some departments.
-- name: ListProcesses :many
SELECT id, department_id, name, owner_user_id, status FROM core.processes
WHERE tenant_id = @tenant_id
  AND (@sees_all::boolean OR owner_user_id = sqlc.narg('own')::uuid OR department_id = ANY (@seen_departments::uuid[]))
  AND (sqlc.narg('id')::uuid IS NULL OR id = sqlc.narg('id'))
  AND (sqlc.narg('search')::text IS NULL OR strpos(lower(name), lower(sqlc.narg('search'))) > 0)
  AND (@statuses::text[] IS NULL OR status = ANY (@statuses::text[]))
  AND (@departments::uuid[] IS NULL OR department_id = ANY (@departments::uuid[]))
  AND (sqlc.narg('after_department')::uuid IS NULL
    OR (department_id, name) > (sqlc.narg('after_department')::uuid, sqlc.narg('after_name')::text))
ORDER BY department_id, name LIMIT @size;
