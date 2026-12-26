"""The tenant of this transaction, or NULL when none is set. Every policy uses it."""

from alembic import op

revision = "0001"
down_revision = None


def upgrade() -> None:
    op.execute(
        """
        CREATE FUNCTION intel.current_tenant_id() RETURNS uuid
          LANGUAGE sql STABLE PARALLEL SAFE
          RETURN nullif(current_setting('app.tenant_id', true), '')::uuid
        """
    )
    op.execute("GRANT EXECUTE ON FUNCTION intel.current_tenant_id() TO swiftlab_intelligence")


def downgrade() -> None:
    op.execute("DROP FUNCTION intel.current_tenant_id()")
