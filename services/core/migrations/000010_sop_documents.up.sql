-- Uploaded SOP files and pasted text. See docs/DATABASE.md sections 4.3 and 6.3.
CREATE TABLE core.sop_documents (
  tenant_id uuid NOT NULL,
  id uuid NOT NULL,
  process_id uuid NOT NULL,
  name text NOT NULL CHECK (name <> ''),
  storage_key text NOT NULL,
  content_type text NOT NULL CHECK (content_type <> ''),
  size_bytes bigint NOT NULL CHECK (size_bytes BETWEEN 1 AND 26214400),
  sha256 bytea NOT NULL CHECK (octet_length(sha256) = 32),
  scan_status text NOT NULL DEFAULT 'pending' CHECK (scan_status IN ('pending', 'clean', 'infected', 'rejected')),
  upload_id text CHECK (upload_id <> ''),
  file_deleted_at timestamptz,
  uploaded_by uuid NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  FOREIGN KEY (tenant_id, process_id) REFERENCES core.processes (tenant_id, id),
  FOREIGN KEY (tenant_id, uploaded_by) REFERENCES core.users (tenant_id, id),
  -- The place can never point to another tenant's file.
  CONSTRAINT sop_documents_own_place CHECK (storage_key = tenant_id || '/sops/' || id),
  CONSTRAINT sop_documents_kept CHECK (file_deleted_at IS NULL OR scan_status IN ('infected', 'rejected'))
);
CREATE INDEX sop_documents_process ON core.sop_documents (tenant_id, process_id, created_at DESC);
CREATE INDEX sop_documents_unused ON core.sop_documents (created_at)
  WHERE file_deleted_at IS NULL AND scan_status <> 'clean';

ALTER TABLE core.sop_documents ENABLE ROW LEVEL SECURITY;
ALTER TABLE core.sop_documents FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON core.sop_documents
  USING (tenant_id = core.current_tenant_id()) WITH CHECK (tenant_id = core.current_tenant_id());

-- What a file must be never changes after the upload has started.
GRANT SELECT, INSERT, UPDATE (scan_status, upload_id, file_deleted_at, updated_at)
  ON core.sop_documents TO swiftlab_core;

-- The finder user sees files of every tenant that may have to go, but only these columns.
CREATE POLICY find_unused_sop_files ON core.sop_documents FOR SELECT TO swiftlab_core_finder
  USING (file_deleted_at IS NULL AND scan_status <> 'clean');
GRANT SELECT (tenant_id, id, scan_status, file_deleted_at, created_at)
  ON core.sop_documents TO swiftlab_core_finder;

-- Refused files that are still in storage, and uploads that nobody finished within 24 hours. Runs as
-- the finder user and returns IDs only.
CREATE FUNCTION core.find_unused_sop_files(max_files integer)
  RETURNS TABLE (tenant_id uuid, id uuid)
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = ''
AS $$
  SELECT document.tenant_id, document.id
  FROM core.sop_documents AS document
  WHERE document.file_deleted_at IS NULL AND document.scan_status <> 'clean'
    AND (document.scan_status <> 'pending' OR document.created_at < now() - interval '24 hours')
  ORDER BY document.created_at, document.id
  LIMIT max_files
$$;
GRANT EXECUTE ON FUNCTION core.find_unused_sop_files(integer) TO swiftlab_core_dispatch;

-- PostgreSQL gives a function only to a user that may create in its schema.
GRANT CREATE ON SCHEMA core TO swiftlab_core_finder;
ALTER FUNCTION core.find_unused_sop_files(integer) OWNER TO swiftlab_core_finder;
REVOKE CREATE ON SCHEMA core FROM swiftlab_core_finder;
