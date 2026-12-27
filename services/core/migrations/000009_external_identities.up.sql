-- Accounts at Google and Microsoft. See docs/DATABASE.md section 6.2.
CREATE TABLE core.external_identities (
  tenant_id uuid NOT NULL,
  id uuid NOT NULL,
  user_id uuid NOT NULL,
  provider text NOT NULL CHECK (provider IN ('google', 'microsoft')),
  subject text NOT NULL CHECK (subject <> ''),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  UNIQUE (tenant_id, provider, subject),
  UNIQUE (tenant_id, user_id, provider),
  FOREIGN KEY (tenant_id, user_id) REFERENCES core.users (tenant_id, id)
);

ALTER TABLE core.external_identities ENABLE ROW LEVEL SECURITY;
ALTER TABLE core.external_identities FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON core.external_identities
  USING (tenant_id = core.current_tenant_id()) WITH CHECK (tenant_id = core.current_tenant_id());

GRANT SELECT, INSERT ON core.external_identities TO swiftlab_core;
