-- The workspace address may later become part of a web address, so it is short and never one of ours.
-- Allowed characters were already checked. See docs/DATABASE.md section 6.1.
ALTER TABLE core.tenants
  ADD CONSTRAINT tenants_slug_length CHECK (char_length(slug) BETWEEN 3 AND 40),
  ADD CONSTRAINT tenants_slug_reserved
    CHECK (slug NOT IN ('admin', 'api', 'app', 'www', 'support', 'status', 'docs'));
