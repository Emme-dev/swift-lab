-- People, their built-in roles, and the links that invite them. See docs/DATABASE.md sections 6.1
-- and 6.2. Columns for branches and organisations come with those tables.
CREATE TABLE core.departments (
  tenant_id uuid NOT NULL,
  id uuid NOT NULL,
  name text NOT NULL CHECK (name <> ''),
  owner_user_id uuid,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  UNIQUE (tenant_id, name)
);

CREATE TABLE core.users (
  tenant_id uuid NOT NULL,
  id uuid NOT NULL,
  kind text NOT NULL CHECK (kind IN ('staff', 'external')),
  email text NOT NULL CHECK (email <> '' AND email = lower(email)),
  name text NOT NULL CHECK (name <> ''),
  phone text,
  password_hash text,
  totp_secret bytea,
  totp_enabled_at timestamptz,
  status text NOT NULL DEFAULT 'invited'
    CHECK (status IN ('invited', 'active', 'deactivated', 'erased')),
  time_zone text,
  department_id uuid,
  failed_sign_ins smallint NOT NULL DEFAULT 0 CHECK (failed_sign_ins >= 0),
  locked_until timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  UNIQUE (tenant_id, email),
  FOREIGN KEY (tenant_id, department_id) REFERENCES core.departments (tenant_id, id),
  CHECK (totp_enabled_at IS NULL OR totp_secret IS NOT NULL)
);

ALTER TABLE core.departments
  ADD CONSTRAINT departments_owner FOREIGN KEY (tenant_id, owner_user_id)
    REFERENCES core.users (tenant_id, id);

CREATE TABLE core.role_assignments (
  tenant_id uuid NOT NULL,
  id uuid NOT NULL,
  user_id uuid NOT NULL,
  role text NOT NULL
    CHECK (role IN ('tenant_admin', 'process_owner', 'builder', 'manager', 'staff', 'external')),
  department_id uuid,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  UNIQUE NULLS NOT DISTINCT (tenant_id, user_id, role, department_id),
  FOREIGN KEY (tenant_id, user_id) REFERENCES core.users (tenant_id, id),
  FOREIGN KEY (tenant_id, department_id) REFERENCES core.departments (tenant_id, id),
  -- A department limits a manager to one team. Other roles have no such limit.
  CHECK (department_id IS NULL OR role = 'manager')
);

CREATE TABLE core.one_time_tokens (
  tenant_id uuid NOT NULL,
  id uuid NOT NULL,
  user_id uuid NOT NULL,
  purpose text NOT NULL CHECK (purpose IN ('invitation', 'password_reset')),
  -- SHA-256 of the secret. The secret itself is only in the email.
  token_hash bytea NOT NULL CHECK (octet_length(token_hash) = 32),
  expires_at timestamptz NOT NULL,
  used_at timestamptz,
  created_by uuid,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  UNIQUE (tenant_id, token_hash),
  FOREIGN KEY (tenant_id, user_id) REFERENCES core.users (tenant_id, id),
  FOREIGN KEY (tenant_id, created_by) REFERENCES core.users (tenant_id, id)
);
CREATE INDEX one_time_tokens_user ON core.one_time_tokens (tenant_id, user_id, purpose);

ALTER TABLE core.departments ENABLE ROW LEVEL SECURITY;
ALTER TABLE core.departments FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON core.departments
  USING (tenant_id = core.current_tenant_id()) WITH CHECK (tenant_id = core.current_tenant_id());
ALTER TABLE core.users ENABLE ROW LEVEL SECURITY;
ALTER TABLE core.users FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON core.users
  USING (tenant_id = core.current_tenant_id()) WITH CHECK (tenant_id = core.current_tenant_id());
ALTER TABLE core.role_assignments ENABLE ROW LEVEL SECURITY;
ALTER TABLE core.role_assignments FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON core.role_assignments
  USING (tenant_id = core.current_tenant_id()) WITH CHECK (tenant_id = core.current_tenant_id());
ALTER TABLE core.one_time_tokens ENABLE ROW LEVEL SECURITY;
ALTER TABLE core.one_time_tokens FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON core.one_time_tokens
  USING (tenant_id = core.current_tenant_id()) WITH CHECK (tenant_id = core.current_tenant_id());

GRANT SELECT, INSERT, UPDATE ON core.departments, core.users TO swiftlab_core;
-- Roles are replaced by deleting and adding rows. A token can only expire or be used.
GRANT SELECT, INSERT, DELETE ON core.role_assignments TO swiftlab_core;
GRANT SELECT, INSERT, UPDATE (expires_at, used_at, updated_at) ON core.one_time_tokens TO swiftlab_core;
