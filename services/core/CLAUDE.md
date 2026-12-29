# Core service rules

The core is the only public API. It owns authentication, authorization, tenant scope and business rules. Read `docs/ARCHITECTURE.md` sections 4, 6 and 9, and the parts of `docs/DATABASE.md` and `docs/API.md` you are changing.

## Structure

- One folder per module in `internal/modules/`, with `handlers`, `services`, `domain` and `repositories`.
- Domain code has no input or output. Handlers hold no business rules.
- Modules use each other only through public interfaces or events. Never read, write or join another module's tables.
- Everything outside the core (storage, NATS, payments, email, scanner, clock) sits behind an interface in `internal/ports/`. Only start-up code chooses the adapter.

## Data

- Every query runs in a transaction that sets `app.tenant_id` from the verified session or message. Never trust a tenant ID from a caller.
- Keep SQL in sqlc query files. After changing a query or migration, run `npm run queries:generate`. Never edit `internal/adapters/postgres/db` by hand. Use pgx, and golang-migrate for migrations. Migrations and the running service use different database users.
- Do not query another service's schema. The only exceptions are the published views in `intel` and `analytics` (AD-16).
- A state change, its event and its outbox message are saved in one transaction. Outside calls happen after saving, never inside it.
- Record events only with the `events` module's `Recorder`, inside the change's transaction, and return its error. Add a metadata key to its allowed list only when a phase needs it.
- Events hold no personal data, amounts or references.

## Workflow engine

- One engine runs every Blueprint. It never contains a customer, process or step name.
- Each action locks its run first. Actions are safe to repeat, and timers take effect once.
- Use the clock port for time, so tests can control it.

## Permissions and payments

- Check on every request and message: session and tenant, role, process role, then rules such as segregation of duties.
- Return 404 for something the caller may not see.
- Add an endpoint for signed-in people only through the `Guard` of the `auth` module. It checks the session, role, limits and repeated requests. Add the endpoint and its role to `TestEveryEndpointChecksTheRole` in `cmd/api`.
- Use `Guard.Repeat` for an answer that must not be stored, such as signed links. Use `TakesUpTo` for work that needs more than 15 seconds, and make it safe to run twice.
- Read lists with `platform.ReadList`, so unknown filters and foreign cursors are refused.
- Leave business amounts out unless the caller's role may see them (API section 3).
- Payment types are allowed here, but only behind the payment port. Never copy a provider reference, account detail or key into an answer, event, log or table.
- Remove every amount and payment field before anything goes to intelligence. Treat its results as untrusted input.

## Tests

- A migration that adds a table, policy, right or `SECURITY DEFINER` function also adds it to the lists in `internal/databasetest`, for every service. Check with `npm run test:database`.
- Test domain rules, tenant isolation with two tenants, permissions, and answers against the contract.
- Domain and engine code needs at least 80% line coverage.
