-- name: AddTenant :exec
INSERT INTO core.tenants
  (id, name, slug, industry, country, plan, time_zone, data_region, monthly_token_budget)
VALUES (@id, @name, @slug, @industry, @country, 'pilot', @time_zone, @data_region, @monthly_token_budget);

-- name: GetTenantName :one
SELECT name FROM core.tenants WHERE id = @id;

-- name: FindTenantBySlug :one
SELECT coalesce(core.find_tenant_by_slug(@slug)::text, '')::text AS id;
