-- The core's copy of an intake job. See docs/DATABASE.md section 6.3. The link to a draft comes with
-- the table of drafts, and the right to change a job with the messages about its progress.
CREATE TABLE core.intake_jobs (
  tenant_id uuid NOT NULL,
  id uuid NOT NULL,
  process_id uuid NOT NULL,
  sop_document_id uuid NOT NULL,
  state text NOT NULL DEFAULT 'queued'
    CHECK (state IN ('queued', 'converting', 'planning', 'running', 'waiting_for_answers',
      'ready_for_review', 'needs_review', 'cancelled', 'error')),
  progress jsonb NOT NULL DEFAULT '{"sectionsDone": 0, "sectionsTotal": 0}' CHECK (jsonb_typeof(progress) = 'object'),
  error_code text CHECK (error_code <> ''),
  requested_by uuid NOT NULL,
  finished_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  FOREIGN KEY (tenant_id, process_id) REFERENCES core.processes (tenant_id, id),
  FOREIGN KEY (tenant_id, sop_document_id) REFERENCES core.sop_documents (tenant_id, id),
  FOREIGN KEY (tenant_id, requested_by) REFERENCES core.users (tenant_id, id)
);
CREATE INDEX intake_jobs_process ON core.intake_jobs (tenant_id, process_id, created_at DESC);
CREATE INDEX intake_jobs_recent ON core.intake_jobs (tenant_id, created_at);
-- A document has at most one job that is still working.
CREATE UNIQUE INDEX intake_jobs_one_active ON core.intake_jobs (tenant_id, sop_document_id)
  WHERE state IN ('queued', 'converting', 'planning', 'running', 'waiting_for_answers');

ALTER TABLE core.intake_jobs ENABLE ROW LEVEL SECURITY;
ALTER TABLE core.intake_jobs FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON core.intake_jobs
  USING (tenant_id = core.current_tenant_id()) WITH CHECK (tenant_id = core.current_tenant_id());

GRANT SELECT, INSERT ON core.intake_jobs TO swiftlab_core;
