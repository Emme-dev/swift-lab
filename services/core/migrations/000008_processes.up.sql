-- Processes, and the keys that make a repeated request safe. See docs/DATABASE.md sections 6.2 and
-- 6.4. Links to Blueprint versions come with that table.
CREATE TABLE core.processes (
  tenant_id uuid NOT NULL,
  id uuid NOT NULL,
  department_id uuid NOT NULL,
  name text NOT NULL CHECK (name <> ''),
  owner_user_id uuid NOT NULL,
  status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'testing', 'live', 'paused')),
  next_record_number bigint NOT NULL DEFAULT 1 CHECK (next_record_number > 0),
  record_prefix text NOT NULL CHECK (record_prefix ~ '^[A-Z]{2,6}$'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  UNIQUE (tenant_id, department_id, name),
  FOREIGN KEY (tenant_id, department_id) REFERENCES core.departments (tenant_id, id),
  FOREIGN KEY (tenant_id, owner_user_id) REFERENCES core.users (tenant_id, id)
);
CREATE INDEX processes_owner ON core.processes (tenant_id, owner_user_id);

CREATE TABLE core.idempotency_keys (
  tenant_id uuid NOT NULL,
  id uuid NOT NULL,
  actor_id uuid NOT NULL,
  idempotency_key text NOT NULL,
  request_hash bytea NOT NULL CHECK (octet_length(request_hash) = 32),
  response_status smallint,
  response_body jsonb,
  expires_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  UNIQUE (tenant_id, actor_id, idempotency_key)
);
CREATE INDEX idempotency_keys_expired ON core.idempotency_keys (tenant_id, expires_at);

ALTER TABLE core.processes ENABLE ROW LEVEL SECURITY;
ALTER TABLE core.processes FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON core.processes
  USING (tenant_id = core.current_tenant_id()) WITH CHECK (tenant_id = core.current_tenant_id());
ALTER TABLE core.idempotency_keys ENABLE ROW LEVEL SECURITY;
ALTER TABLE core.idempotency_keys FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON core.idempotency_keys
  USING (tenant_id = core.current_tenant_id()) WITH CHECK (tenant_id = core.current_tenant_id());

GRANT SELECT, INSERT, UPDATE ON core.processes TO swiftlab_core;
GRANT SELECT, INSERT, DELETE, UPDATE (response_status, response_body, updated_at) ON core.idempotency_keys TO swiftlab_core;
