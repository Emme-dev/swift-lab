-- name: AddEvent :exec
INSERT INTO events.event_log (
  tenant_id, id, recorded_at, process_id, blueprint_version_id, record_id, run_id, step_key,
  step_visit, subject_type, subject_id, actor_type, actor_id, role_key, action, from_state, to_state,
  started_at, ended_at, outcome, department_id, branch_id, organisation_id, correlation_id, is_test,
  metadata
) VALUES (
  @tenant_id, @id, @recorded_at, @process_id, @blueprint_version_id, @record_id, @run_id, @step_key,
  @step_visit, @subject_type, @subject_id, @actor_type, @actor_id, @role_key, @action, @from_state,
  @to_state, @started_at, @ended_at, @outcome, @department_id, @branch_id, @organisation_id,
  @correlation_id, @is_test, @metadata
);

-- name: AddOutboxMessage :exec
INSERT INTO events.outbox (tenant_id, id, subject, ordering_key, payload)
VALUES (@tenant_id, @id, @subject, @ordering_key, @payload);

-- name: PrepareEventPartitions :exec
SELECT events.prepare_event_partitions();
