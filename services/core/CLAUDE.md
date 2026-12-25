# Core service rules

- Read the approved architecture, database, and API documents before changing core behavior. If the architecture document is still only a prompt, ask before making business or schema decisions.
- The core is the only public API and owns authentication, authorization, tenant scope, and business rules.
- Enforce tenant scope in repositories and PostgreSQL RLS; never trust tenant identifiers supplied by callers.
- Keep modules layered (`handlers`, `services`, `domain`, `repositories`) and communicate across modules only through public interfaces or events.
- Keep SQL in sqlc query files; use pgx and golang-migrate patterns. Do not query another service's schema.
- Every committed state change and event belongs in one transaction with its outbox entry.
- Use chi, structured logs, request/correlation IDs, explicit error handling, and generated contract types.
- Test health/readiness, domain behavior, repository isolation, and API contracts. Never add application features to the foundation skeleton.
