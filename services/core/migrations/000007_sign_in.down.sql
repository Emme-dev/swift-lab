DROP FUNCTION core.find_tenant_by_slug(text);
DROP POLICY find_tenant_by_slug ON core.tenants;
REVOKE SELECT (id, slug, status) ON core.tenants FROM swiftlab_core_finder;
REVOKE USAGE ON SCHEMA core FROM swiftlab_core_finder, swiftlab_core_dispatch;
DROP TABLE core.recovery_codes;
DROP TABLE core.sessions;
-- Challenges last five minutes, so none is worth keeping.
ALTER TABLE core.one_time_tokens NO FORCE ROW LEVEL SECURITY;
DELETE FROM core.one_time_tokens WHERE purpose = 'sign_in_challenge';
ALTER TABLE core.one_time_tokens FORCE ROW LEVEL SECURITY;
ALTER TABLE core.one_time_tokens
  DROP CONSTRAINT one_time_tokens_purpose_check,
  ADD CONSTRAINT one_time_tokens_purpose_check CHECK (purpose IN ('invitation', 'password_reset'));
ALTER TABLE core.users DROP COLUMN totp_last_step;
