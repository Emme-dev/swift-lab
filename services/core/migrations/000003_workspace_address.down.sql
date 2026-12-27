ALTER TABLE core.tenants
  DROP CONSTRAINT tenants_slug_reserved,
  DROP CONSTRAINT tenants_slug_length;
