-- name: AddSopDocument :one
INSERT INTO core.sop_documents (tenant_id, id, process_id, name, storage_key, content_type, size_bytes, sha256, uploaded_by)
VALUES (@tenant_id, @id, @process_id, @name, @storage_key, @content_type, @size_bytes, @sha256, @uploaded_by)
RETURNING id, process_id, name, content_type, size_bytes, sha256, scan_status, upload_id, file_deleted_at, uploaded_by, created_at;

-- name: GetSopDocument :one
SELECT id, process_id, name, content_type, size_bytes, sha256, scan_status, upload_id, file_deleted_at, uploaded_by, created_at
FROM core.sop_documents WHERE tenant_id = @tenant_id AND id = @id;

-- name: LockSopDocument :one
SELECT id, process_id, name, content_type, size_bytes, sha256, scan_status, upload_id, file_deleted_at, uploaded_by, created_at
FROM core.sop_documents WHERE tenant_id = @tenant_id AND id = @id FOR UPDATE;

-- name: StartSopUpload :exec
UPDATE core.sop_documents SET upload_id = @upload_id::text, updated_at = now()
WHERE tenant_id = @tenant_id AND id = @id;

-- name: SettleSopDocument :exec
UPDATE core.sop_documents SET scan_status = @scan_status, updated_at = now()
WHERE tenant_id = @tenant_id AND id = @id;

-- name: ForgetSopFile :exec
UPDATE core.sop_documents SET file_deleted_at = now(), updated_at = now()
WHERE tenant_id = @tenant_id AND id = @id AND file_deleted_at IS NULL;

-- name: FindUnusedSopFiles :many
SELECT tenant_id::uuid AS tenant_id, id::uuid AS id FROM core.find_unused_sop_files(@max_files);

-- One request at a time counts and adds jobs of a tenant, so that the daily limit is exact.
-- name: LockIntakeJobs :exec
SELECT pg_advisory_xact_lock(hashtext('core.intake_jobs'), hashtext(@tenant_id::text));

-- name: CountRecentIntakeJobs :one
SELECT count(*) AS jobs, coalesce(min(created_at), now())::timestamptz AS first
FROM core.intake_jobs WHERE tenant_id = @tenant_id AND created_at > @since;

-- name: AddIntakeJob :one
INSERT INTO core.intake_jobs (tenant_id, id, process_id, sop_document_id, requested_by, created_at)
VALUES (@tenant_id, @id, @process_id, @sop_document_id, @requested_by, @created_at)
RETURNING id, process_id, sop_document_id, state, requested_by, created_at;
