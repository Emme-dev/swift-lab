-- One row per customer. See docs/DATABASE.md section 6.1.
CREATE TABLE core.tenants (
  id uuid PRIMARY KEY,
  name text NOT NULL CHECK (name <> ''),
  slug text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
  industry text NOT NULL,
  country char(2) NOT NULL CHECK (country ~ '^[A-Z]{2}$'),
  plan text NOT NULL
    CHECK (plan IN ('pilot', 'health_check', 'starter', 'growth', 'business', 'enterprise')),
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'closing')),
  time_zone text NOT NULL DEFAULT 'Africa/Lagos',
  data_region text NOT NULL,
  logo_key text,
  working_days jsonb NOT NULL DEFAULT '[
    {"weekday": "monday", "startsAt": "09:00", "endsAt": "17:00"},
    {"weekday": "tuesday", "startsAt": "09:00", "endsAt": "17:00"},
    {"weekday": "wednesday", "startsAt": "09:00", "endsAt": "17:00"},
    {"weekday": "thursday", "startsAt": "09:00", "endsAt": "17:00"},
    {"weekday": "friday", "startsAt": "09:00", "endsAt": "17:00"}
  ]' CHECK (jsonb_typeof(working_days) = 'array'),
  default_notifications jsonb NOT NULL DEFAULT '[]'
    CHECK (jsonb_typeof(default_notifications) = 'array'),
  monthly_token_budget bigint NOT NULL CHECK (monthly_token_budget >= 0),
  excluded_ai_providers text[] NOT NULL DEFAULT '{}',
  agents_disabled_at timestamptz,
  closes_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

-- FORCE makes the policy apply to the table's owner too. With no tenant set, the comparison is
-- never true, so nothing can be read or written.
ALTER TABLE core.tenants ENABLE ROW LEVEL SECURITY;
ALTER TABLE core.tenants FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON core.tenants
  USING (id = core.current_tenant_id())
  WITH CHECK (id = core.current_tenant_id());

GRANT SELECT, INSERT, UPDATE ON core.tenants TO swiftlab_core;
