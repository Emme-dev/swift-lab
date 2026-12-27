DROP FUNCTION events.find_unpublished(integer);
DROP TABLE events.outbox;
REVOKE EXECUTE ON FUNCTION core.current_tenant_id() FROM swiftlab_core_finder;
REVOKE USAGE ON SCHEMA events FROM swiftlab_core_finder, swiftlab_core_dispatch;
