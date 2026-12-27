-- name: AddTenant :exec
INSERT INTO core.tenants
  (id, name, slug, industry, country, plan, time_zone, data_region, monthly_token_budget)
VALUES (@id, @name, @slug, @industry, @country, 'pilot', @time_zone, @data_region, @monthly_token_budget);

-- name: GetTenantName :one
SELECT name FROM core.tenants WHERE id = @id;

-- name: FindTenantBySlug :one
SELECT coalesce(core.find_tenant_by_slug(@slug)::text, '')::text AS id;

-- name: AddDepartment :exec
INSERT INTO core.departments (tenant_id, id, name, owner_user_id)
VALUES (@tenant_id, @id, @name, sqlc.narg('owner_user_id'));

-- name: LockDepartment :one
SELECT name, owner_user_id FROM core.departments WHERE tenant_id = @tenant_id AND id = @id FOR UPDATE;

-- name: ChangeDepartment :exec
UPDATE core.departments SET name = @name, owner_user_id = sqlc.narg('owner_user_id'), updated_at = now()
WHERE tenant_id = @tenant_id AND id = @id;

-- name: ListDepartments :many
SELECT id, name, owner_user_id FROM core.departments
WHERE tenant_id = @tenant_id AND (sqlc.narg('after')::text IS NULL OR name > sqlc.narg('after'))
ORDER BY name LIMIT @size;

-- name: NameDepartments :many
SELECT id, name FROM core.departments WHERE tenant_id = @tenant_id AND id = ANY (@ids::uuid[]);
