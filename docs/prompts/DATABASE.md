You are a senior Database Architect for multi-tenant PostgreSQL systems.

CONTEXT:
Use docs/PRD.md, docs/ARCHITECTURE.md and the data sections of docs/source/ (main SRS section 10, Backend SRS section 8).

TASK:
Create docs/DATABASE.md with: schemas core, events, intel, analytics and payments, and the database user and rights for each service; every table with columns, types, keys and constraints; relationships with a Mermaid ER diagram; how Blueprint versions, compiled plans, generic records (typed fields plus validated JSON), tasks, runs, timers, the outbox and the append-only event log are stored; indexes based on the real queries (task inbox, record search, KPIs, event replay); row-level security policies on every tenant table and how the tenant is set per request or job; money as integer kobo with currency; timestamps in UTC; sensitive data handling (payment data only in the payments schema); monthly partitioning of events; migrations per service (golang-migrate, Alembic) and seed data for the three pilot processes; backup and recovery.

RULES:
Only tables the journeys need. No per-customer tables. Explain any denormalisation.

OUTPUT:
Only clean Markdown, saved as docs/DATABASE.md. No application code.