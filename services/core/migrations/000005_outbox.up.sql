-- Messages waiting to be published. See docs/DATABASE.md sections 4.3, 7 and 10.
CREATE TABLE events.outbox (
  tenant_id uuid NOT NULL,
  id uuid NOT NULL,
  subject text NOT NULL CHECK (subject <> ''),
  ordering_key uuid NOT NULL,
  payload jsonb NOT NULL,
  attempts smallint NOT NULL DEFAULT 0 CHECK (attempts BETWEEN 0 AND 5),
  next_attempt_at timestamptz NOT NULL DEFAULT now(),
  published_at timestamptz,
  failed_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  -- A consumer trusts the envelope, so it must name this message and this tenant.
  CONSTRAINT outbox_payload_matches CHECK (
    (payload ->> 'id') IS NOT DISTINCT FROM id::text
    AND (payload ->> 'tenantId') IS NOT DISTINCT FROM tenant_id::text
    AND (payload ->> 'type') IS NOT DISTINCT FROM subject),
  CONSTRAINT outbox_one_result CHECK (published_at IS NULL OR failed_at IS NULL)
);

CREATE INDEX outbox_waiting ON events.outbox (next_attempt_at)
  WHERE published_at IS NULL AND failed_at IS NULL;
CREATE INDEX outbox_order ON events.outbox (tenant_id, ordering_key, id)
  WHERE published_at IS NULL;

ALTER TABLE events.outbox ENABLE ROW LEVEL SECURITY;
ALTER TABLE events.outbox FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON events.outbox
  USING (tenant_id = core.current_tenant_id())
  WITH CHECK (tenant_id = core.current_tenant_id());

-- A saved message never changes. Only its delivery does.
GRANT SELECT, INSERT, UPDATE (attempts, next_attempt_at, published_at, failed_at, updated_at)
  ON events.outbox TO swiftlab_core;

-- The finder user sees the waiting messages of every tenant, but only these columns.
CREATE POLICY find_unpublished ON events.outbox FOR SELECT TO swiftlab_core_finder
  USING (published_at IS NULL AND failed_at IS NULL);
GRANT SELECT (tenant_id, id, next_attempt_at, published_at, failed_at)
  ON events.outbox TO swiftlab_core_finder;
-- PostgreSQL checks tenant_isolation for the finder user as well.
GRANT EXECUTE ON FUNCTION core.current_tenant_id() TO swiftlab_core_finder;

-- Runs as the finder user and returns IDs only.
CREATE FUNCTION events.find_unpublished(max_messages integer)
  RETURNS TABLE (tenant_id uuid, id uuid)
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = ''
AS $$
  SELECT message.tenant_id, message.id
  FROM events.outbox AS message
  WHERE message.published_at IS NULL AND message.failed_at IS NULL
    AND message.next_attempt_at <= now()
  ORDER BY message.next_attempt_at, message.id
  LIMIT max_messages
$$;

GRANT USAGE ON SCHEMA events TO swiftlab_core_finder, swiftlab_core_dispatch;
GRANT EXECUTE ON FUNCTION events.find_unpublished(integer) TO swiftlab_core_dispatch;

-- PostgreSQL gives a function only to a user that may create in its schema.
GRANT CREATE ON SCHEMA events TO swiftlab_core_finder;
ALTER FUNCTION events.find_unpublished(integer) OWNER TO swiftlab_core_finder;
REVOKE CREATE ON SCHEMA events FROM swiftlab_core_finder;
