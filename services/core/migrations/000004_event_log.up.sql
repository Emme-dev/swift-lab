-- The permanent record of every action. See docs/DATABASE.md sections 7 and 10.
CREATE TABLE events.event_log (
  tenant_id uuid NOT NULL,
  id uuid NOT NULL,
  recorded_at timestamptz NOT NULL,
  process_id uuid,
  blueprint_version_id uuid,
  record_id uuid,
  run_id uuid,
  step_key text CHECK (step_key <> ''),
  step_visit integer CHECK (step_visit >= 0),
  subject_type text NOT NULL
    CHECK (subject_type IN ('record', 'run', 'task', 'approval', 'comment', 'attachment', 'case',
      'agent', 'intake', 'draft', 'version', 'process', 'kpi', 'user', 'person', 'session',
      'tenant', 'export', 'payment')),
  subject_id uuid NOT NULL,
  actor_type text NOT NULL CHECK (actor_type IN ('person', 'agent', 'system', 'operator')),
  actor_id uuid,
  role_key text CHECK (role_key <> ''),
  action text NOT NULL CHECK (action <> ''),
  from_state text CHECK (from_state <> ''),
  to_state text CHECK (to_state <> ''),
  started_at timestamptz,
  ended_at timestamptz,
  outcome text CHECK (outcome <> ''),
  department_id uuid,
  branch_id uuid,
  organisation_id uuid,
  correlation_id uuid NOT NULL,
  is_test boolean NOT NULL,
  metadata jsonb NOT NULL CHECK (jsonb_typeof(metadata) = 'object'),
  created_at timestamptz NOT NULL DEFAULT now(),
  -- PostgreSQL requires the partition column in the key.
  PRIMARY KEY (tenant_id, id, recorded_at)
) PARTITION BY RANGE (recorded_at);

CREATE INDEX event_log_record ON events.event_log (tenant_id, record_id, recorded_at);
CREATE INDEX event_log_recorded ON events.event_log (tenant_id, recorded_at DESC);
CREATE INDEX event_log_process ON events.event_log (tenant_id, process_id, recorded_at);
CREATE INDEX event_log_run ON events.event_log (tenant_id, run_id, recorded_at);

ALTER TABLE events.event_log ENABLE ROW LEVEL SECURITY;
ALTER TABLE events.event_log FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON events.event_log
  USING (tenant_id = core.current_tenant_id())
  WITH CHECK (tenant_id = core.current_tenant_id());

GRANT SELECT, INSERT ON events.event_log TO swiftlab_core;

CREATE FUNCTION events.refuse_event_change() RETURNS trigger
  LANGUAGE plpgsql SET search_path = ''
AS $$
BEGIN
  RAISE EXCEPTION 'events cannot be changed or deleted' USING ERRCODE = 'restrict_violation';
END;
$$;

-- A statement trigger also refuses a change that matches no row. It covers only the table that the
-- statement names, so each partition gets its own.
CREATE TRIGGER refuse_event_change BEFORE UPDATE OR DELETE OR TRUNCATE ON events.event_log
  FOR EACH STATEMENT EXECUTE FUNCTION events.refuse_event_change();

-- Creates the partitions of this month and the next three (UTC) that do not exist yet. The service
-- may not create tables, so this runs with the owner's rights. It takes no input.
CREATE FUNCTION events.prepare_event_partitions() RETURNS void
  LANGUAGE plpgsql SECURITY DEFINER SET search_path = ''
AS $$
DECLARE
  first_month constant timestamp := date_trunc('month', now() AT TIME ZONE 'UTC');
  month timestamp;
  partition text;
BEGIN
  -- Two copies of the core may start at the same moment.
  PERFORM pg_advisory_xact_lock(hashtext('events.prepare_event_partitions'));
  FOR months_ahead IN 0..3 LOOP
    month := first_month + make_interval(months => months_ahead);
    partition := 'event_log_' || to_char(month, 'YYYY_MM');
    CONTINUE WHEN to_regclass(format('events.%I', partition)) IS NOT NULL;

    -- With no policy and no rights of its own, a partition can only be reached through the main
    -- table. Attaching a finished table, unlike PARTITION OF, does not block writers.
    EXECUTE format('CREATE TABLE events.%I (LIKE events.event_log INCLUDING ALL)', partition);
    EXECUTE format('ALTER TABLE events.%I ENABLE ROW LEVEL SECURITY', partition);
    EXECUTE format('ALTER TABLE events.%I FORCE ROW LEVEL SECURITY', partition);
    EXECUTE format('CREATE TRIGGER refuse_event_change BEFORE UPDATE OR DELETE OR TRUNCATE
      ON events.%I FOR EACH STATEMENT EXECUTE FUNCTION events.refuse_event_change()', partition);
    EXECUTE format('ALTER TABLE events.event_log ATTACH PARTITION events.%I
      FOR VALUES FROM (%L) TO (%L)', partition,
      month AT TIME ZONE 'UTC', (month + interval '1 month') AT TIME ZONE 'UTC');
  END LOOP;
END;
$$;

GRANT EXECUTE ON FUNCTION events.prepare_event_partitions() TO swiftlab_core;

SELECT events.prepare_event_partitions();
