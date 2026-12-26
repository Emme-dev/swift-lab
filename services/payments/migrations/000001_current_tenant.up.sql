-- The tenant of this transaction, or NULL when none is set. Every row-level security policy uses it.
CREATE FUNCTION payments.current_tenant_id() RETURNS uuid
  LANGUAGE sql STABLE PARALLEL SAFE
  RETURN nullif(current_setting('app.tenant_id', true), '')::uuid;

GRANT EXECUTE ON FUNCTION payments.current_tenant_id() TO swiftlab_payments;
