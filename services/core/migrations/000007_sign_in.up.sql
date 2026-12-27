-- Sessions, two-factor recovery, and finding the workspace at sign-in. See docs/DATABASE.md
-- sections 4.3 and 6.2.

-- The time step of the last accepted code, so that a code works only once.
ALTER TABLE core.users ADD COLUMN totp_last_step bigint;

-- The short time between a correct password and the next step is a one-time token as well.
ALTER TABLE core.one_time_tokens
  DROP CONSTRAINT one_time_tokens_purpose_check,
  ADD CONSTRAINT one_time_tokens_purpose_check
    CHECK (purpose IN ('invitation', 'password_reset', 'sign_in_challenge'));

CREATE TABLE core.sessions (
  tenant_id uuid NOT NULL,
  id uuid NOT NULL,
  user_id uuid NOT NULL,
  -- SHA-256 of random 32-byte secrets, which only the browser has.
  access_hash bytea NOT NULL CHECK (octet_length(access_hash) = 32),
  access_expires_at timestamptz NOT NULL,
  refresh_hash bytea NOT NULL CHECK (octet_length(refresh_hash) = 32),
  previous_refresh_hash bytea,
  last_seen_at timestamptz NOT NULL,
  expires_at timestamptz NOT NULL,
  revoked_at timestamptz,
  user_agent text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  UNIQUE (tenant_id, access_hash),
  UNIQUE (tenant_id, refresh_hash),
  FOREIGN KEY (tenant_id, user_id) REFERENCES core.users (tenant_id, id)
);
CREATE INDEX sessions_previous ON core.sessions (tenant_id, previous_refresh_hash)
  WHERE previous_refresh_hash IS NOT NULL;
CREATE INDEX sessions_open ON core.sessions (tenant_id, user_id) WHERE revoked_at IS NULL;

CREATE TABLE core.recovery_codes (
  tenant_id uuid NOT NULL,
  id uuid NOT NULL,
  user_id uuid NOT NULL,
  code_hash bytea NOT NULL CHECK (octet_length(code_hash) = 32),
  used_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  UNIQUE (tenant_id, user_id, code_hash),
  FOREIGN KEY (tenant_id, user_id) REFERENCES core.users (tenant_id, id)
);

ALTER TABLE core.sessions ENABLE ROW LEVEL SECURITY;
ALTER TABLE core.sessions FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON core.sessions
  USING (tenant_id = core.current_tenant_id()) WITH CHECK (tenant_id = core.current_tenant_id());
ALTER TABLE core.recovery_codes ENABLE ROW LEVEL SECURITY;
ALTER TABLE core.recovery_codes FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON core.recovery_codes
  USING (tenant_id = core.current_tenant_id()) WITH CHECK (tenant_id = core.current_tenant_id());

GRANT SELECT, INSERT, UPDATE ON core.sessions TO swiftlab_core;
-- Codes are deleted when two-factor sign-in is reset or set up again.
GRANT SELECT, INSERT, DELETE, UPDATE (used_at, updated_at) ON core.recovery_codes TO swiftlab_core;

-- Sign-in starts with the workspace address, before a tenant is known. This finds the tenant's ID and
-- nothing else. Accounts are only ever looked up inside that tenant.
CREATE POLICY find_tenant_by_slug ON core.tenants FOR SELECT TO swiftlab_core_finder
  USING (status <> 'suspended');
GRANT SELECT (id, slug, status) ON core.tenants TO swiftlab_core_finder;

CREATE FUNCTION core.find_tenant_by_slug(address text) RETURNS uuid
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = ''
AS $$
  SELECT tenant.id FROM core.tenants AS tenant WHERE tenant.slug = address AND tenant.status <> 'suspended'
$$;

GRANT USAGE ON SCHEMA core TO swiftlab_core_finder, swiftlab_core_dispatch;
GRANT EXECUTE ON FUNCTION core.find_tenant_by_slug(text) TO swiftlab_core_dispatch;
GRANT CREATE ON SCHEMA core TO swiftlab_core_finder;
ALTER FUNCTION core.find_tenant_by_slug(text) OWNER TO swiftlab_core_finder;
REVOKE CREATE ON SCHEMA core FROM swiftlab_core_finder;
