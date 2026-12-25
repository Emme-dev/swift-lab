# Swift Lab – Backend SRS v0.1

Dec 23, 2026 · @emmy

## 1. Introduction

This document defines the Swift Lab backend: a Go core service built as a modular monolith, a Python intelligence service, an isolated Go payment service and a Bun real-time service, sharing PostgreSQL, object storage and a message queue.

### 1.1 Scope

The backend owns all business rules, permissions, tenant isolation, data, AI processing and integrations. The frontend (see the Frontend SRS) only displays data and sends actions through the core API.

### 1.2 Key architecture decisions

| # | Decision | Reason |
| --- | --- | --- |
| AD-1 | A modular monolith in Go for the core, not microservices | One codebase and deployment for a small team; modules can be split out later |
| AD-2 | A metadata-driven runtime: one workflow engine interprets Blueprints stored as data; no code is generated per customer | One engine to test; publishing a Blueprint needs no redeploy |
| AD-3 | Ports and adapters for LLMs, payments, storage and messaging | Providers can be switched or added without touching business logic |
| AD-4 | Event-driven internals with an outbox table | Reliable events for notifications, analytics and SOP vs reality |
| AD-5 | Python only for intelligence work (intake, AI, ML, analytics) | Its libraries are the strongest for these jobs |
| AD-6 | Payments in a separate service with its own keys and database user | AI and the rest of the system cannot reach payment details |
| AD-7 | Shared contracts (OpenAPI, JSON Schema, message schemas) with generated types per language | Keeps Go, Python and TypeScript in sync |
| AD-8 | Containers everywhere: Docker Compose on a laptop for development; a cloud provider for pilots and production | Same setup in every environment |

### 1.3 Related documents

- Swift Lab – Software Requirements Specification v0.1 (product requirements; FR and NFR IDs cited here come from it)
- Swift Lab – Frontend SRS v0.1
- Swift Lab – Platform Structure v0.2

Backend requirements use the prefix **BE-** and a priority: Must, Should, Could or Won’t for the MVP.

## 2. Architecture overview

The browser talks only to the Go core; the core and the other services exchange jobs and events through NATS, and the payment service is reachable only by the core.

*Diagram: Four services around one Go core; payments stay isolated (backend architecture · 4 services, 1 queue, shared data layer)*

REST /api/v1\
live updates\
internal API, service token\
Next.js web app · workspace, studio, portal, admin\
Core service (Go) · API, auth, Blueprints, runtime engine, rules, events\
Real-time (Bun) · SSE, WebSocket\
NATS JetStream\
Intelligence service (Python) · intake, model gateway, agents, analytics · to Claude, OpenAI, Gemini, Subquadratic\
Payment service (Go) · isolated: own keys, schema and user · to Paystack and OPay hosted checkout\
Data layer: PostgreSQL, object storage, Redis · used by core, intelligence and payments, each with its own schema and database user

- **Core service (Go):** the single public entry point and the owner of all business rules.
- **Intelligence service (Python):** works only on jobs from the queue; it is the only service that calls AI providers.
- **Payment service (Go):** dashed because it is isolated; only the core can call it, and it publishes only payment status events.
- **Real-time service (Bun):** pushes live updates to browsers; it holds no business data.
- **Data layer:** one PostgreSQL database with a separate schema and user per service, plus object storage for files and Redis for caching and rate limits.

## 3. Services, responsibilities and technology

Four deployable services, each in the language that suits its job best.

| Service | Language | Responsibilities |
| --- | --- | --- |
| Core | Go | Public REST API; authentication and sessions; tenants, users, roles; Blueprint storage, validation and versions; workflow runtime engine; rules (CEL); SLA timers; tasks and approvals; records; events and outbox; notifications; audit log; integrations (email, webhooks) |
| Intelligence | Python | SOP intake pipeline (conversion, splitting, planning, sub-jobs, merging, gap check); model gateway; agent reasoning; embeddings and knowledge search; ML predictions; conformance and bottleneck analysis; KPI calculations |
| Payments | Go | Paystack and OPay integration; payment links; webhook verification; reconciliation; payment status for the core |
| Real-time | Bun (TypeScript) | Server-sent events and WebSocket connections to browsers; fans out events from the queue to the right users |

**Shared infrastructure:** PostgreSQL (with pgvector), S3-compatible object storage (SeaweedFS on the laptop; the cloud provider's object storage in staging and production; MinIO is not used because its free edition is no longer maintained), NATS JetStream as the message queue, and Redis for caching and rate limits.

### 3.1 Technology stack

| Area | Go services | Python service | Bun service |
| --- | --- | --- | --- |
| HTTP | chi or Echo | FastAPI (internal endpoints only) | Bun native server |
| Database | pgx, sqlc, golang-migrate | SQLAlchemy 2 (own schema only) | None |
| Messaging | NATS Go client | NATS Python client | NATS client |
| Validation | Generated types from contracts; cel-go for rules | Pydantic models generated from contracts | Zod |
| Special libraries | — | Docling or MarkItDown, Pandoc, LiteLLM, pgvector, scikit-learn, LightGBM | — |
| Observability | OpenTelemetry, structured logs, Sentry | OpenTelemetry, structured logs, Sentry | OpenTelemetry |
| Testing | Go test, testcontainers | pytest, testcontainers | bun test |

Versions and licences are checked when each library is added.

## 4. Core service (Go)

The core service is the only public backend: it authenticates every request, enforces every rule and runs every process.

Inside the service, each module (tenants, auth, blueprints, runtime, records, events, notifications, integrations, audit) has the same layers: HTTP handlers, use-case services, pure domain logic, and repositories. Modules use each other only through public interfaces or events, never each other’s tables.

### 4.1 Tenants, users and access (BE-TEN)

| ID | Requirement | Priority |
| --- | --- | --- |
| BE-TEN-01 | The core shall create tenants with an admin user, industry, country, plan and data region. | Must |
| BE-TEN-02 | The core shall authenticate users with email and password plus a one-time code (TOTP), and with Google or Microsoft (OpenID Connect); passwords are hashed with Argon2id. | Must |
| BE-TEN-03 | Sessions shall use short-lived signed access tokens and rotating refresh tokens in HTTP-only cookies, with revocation on sign-out or password change. | Must |
| BE-TEN-04 | The core shall check role-based permissions on every endpoint and return each user’s allowed actions so the frontend can hide the rest. | Must |
| BE-TEN-05 | External parties shall access only their own requests, through accounts or expiring signed links. | Should |

### 4.2 Blueprints (BE-BPS)

| ID | Requirement | Priority |
| --- | --- | --- |
| BE-BPS-01 | The core shall store Blueprints as JSON validated against the Blueprint JSON Schema in `contracts/`. | Must |
| BE-BPS-02 | The core shall run the structural validation rules (one start, reachable nodes, paths to an end, matched parallel joins, loop limits, roles on every task, no agent task on a payment step) and return problems by element. | Must |
| BE-BPS-03 | Approved Blueprints shall be immutable versions; edits create a new draft version. | Must |
| BE-BPS-04 | The core shall return a structured difference between two versions. | Should |
| BE-BPS-05 | Publishing shall compile the Blueprint into an execution plan (nodes, transitions, compiled CEL rules, form definitions) and cache it by version, like a process plan. | Must |
| BE-BPS-06 | Publishing shall create or update the record tables and form definitions the Blueprint needs, without changing other processes. | Must |

### 4.3 Workflow runtime engine (BE-RUN)

| ID | Requirement | Priority |
| --- | --- | --- |
| BE-RUN-01 | The engine shall start a process run from a trigger: a record created or updated, a form or portal submission, an inbound email, an API call, or a schedule. | Must |
| BE-RUN-02 | The engine shall move each record through the compiled plan, allowing only defined transitions, and evaluate conditions with CEL. | Must |
| BE-RUN-03 | The engine shall create tasks and approvals for the right role or person, and support delegation and reassignment. | Must |
| BE-RUN-04 | The engine shall support decisions, parallel split and join (all, any or count), waits for time or events, sub-processes, and loops with limits. | Must |
| BE-RUN-05 | SLA timers shall be stored in the database and fired by a scheduler, sending reminders before breach and escalating on breach. | Should |
| BE-RUN-06 | Waiting runs shall be saved to the database and resume correctly after a restart. | Must |
| BE-RUN-07 | Each run keeps a run record with state (Running, Waiting, Complete, Cancelled, Error), current step, duration and log, like a flow context record. | Must |
| BE-RUN-08 | Open runs shall keep the Blueprint version they started with; a newly published version applies to new runs, with an optional migration of open runs. | Must |
| BE-RUN-09 | An error handler shall run a defined fallback (notify the owner, route to a person) when a step fails. | Must |
| BE-RUN-10 | Triggers shall guard against recursion (a run’s own update must not start the same run again). | Should |

### 4.4 Events, notifications and integrations (BE-EVT)

| ID | Requirement | Priority |
| --- | --- | --- |
| BE-EVT-01 | Every state change, approval, comment, message and agent action shall be written to an append-only event table in the same transaction as the change, using an outbox. | Must |
| BE-EVT-02 | A relay shall publish outbox events to NATS at least once; consumers shall handle duplicates safely. | Must |
| BE-EVT-03 | The core shall send email notifications and signed webhooks to customer systems, with retries; WhatsApp is a later plugin. | Should |

## 5. Intelligence service (Python)

The intelligence service does all reading, AI and analytics work, takes its jobs only from the message queue, and has no public endpoints and no access to payment data.

### 5.1 SOP intake pipeline (BE-INT)

Implements SRS section 4.2.1 (FR-PIP-01 to 15).

| ID | Requirement | Priority |
| --- | --- | --- |
| BE-INT-01 | The service shall consume intake jobs from the queue, read the file from object storage, and update the intake job state at each stage. | Must |
| BE-INT-02 | Conversion shall turn PDF and Word into Markdown with block anchors, using Docling or MarkItDown for PDF and Pandoc for Word, with no AI. | Must |
| BE-INT-03 | The splitter and rule-based classifier shall produce sections under the token limit, each labelled by type; payment sections shall be excluded from AI. | Must |
| BE-INT-04 | The planner shall build the sub-job plan (roles-and-terms first, then one sub-job per section) and dispatch sub-jobs with concurrency limits per tenant. | Must |
| BE-INT-05 | Each sub-job result shall be validated with Pydantic against its schema and its source anchors; failures are retried once on another model, then marked for review. | Must |
| BE-INT-06 | The merger and gap check shall build the draft Blueprint and clarifying questions and send them to the core through the queue. | Must |
| BE-INT-07 | Results shall be cached by section hash so re-uploads only reprocess changed sections. | Must |

### 5.2 Model gateway (BE-LLM)

| ID | Requirement | Priority |
| --- | --- | --- |
| BE-LLM-01 | All AI calls shall go through one gateway (an LLM port with a LiteLLM-based adapter) supporting Claude, OpenAI, Gemini and Subquadratic. | Must |
| BE-LLM-02 | The gateway shall route each call automatically by task type, provider health, response time, cost and quality score, with failover on error or timeout. | Must |
| BE-LLM-03 | The gateway shall enforce per-tenant token budgets and record tokens, cost, model and latency for every call. | Should |
| BE-LLM-04 | Before sending, the gateway shall remove payment details, account numbers and other marked sensitive fields, and send only the section or fields the task needs. | Must |
| BE-LLM-05 | All content from SOPs, emails and messages shall be passed to models as data in a delimited block, never as instructions; outputs shall be schema-checked before use. | Must |

### 5.3 Agents, search and analytics (BE-ANL)

| ID | Requirement | Priority |
| --- | --- | --- |
| BE-ANL-01 | Agent tasks requested by the core shall run with only the tools and data the task grants, and return a draft or proposed action with a reasoning summary; the core decides and applies it. | Must |
| BE-ANL-02 | Knowledge search shall use pgvector embeddings over SOP sections and knowledge articles, filtered by tenant and the requesting user’s permissions. | Should |
| BE-ANL-03 | The service shall compute KPIs and SOP vs reality analysis from the event log and write results to analytics tables. SOP vs reality shall use Swift Lab’s own conformance and bottleneck analysis, which compares each run’s events with its Blueprint version to find skipped steps, out-of-order steps, rework loops and waiting time per step. | Should |
| BE-ANL-04 | Predictions (SLA breach, late delivery) shall use small ML models (scikit-learn, LightGBM) trained per tenant, with the reasons for each prediction. | Could |
| BE-ANL-05 | Rules and small models shall handle routine tasks first; a large LLM is used only when a cheaper method is not confident enough. | Should |

## 6. Payment and real-time services

The payment service is deliberately small and closed; the real-time service only pushes updates and never decides anything.

### 6.1 Payment service (BE-PAY)

| ID | Requirement | Priority |
| --- | --- | --- |
| BE-PAY-01 | The payment service shall integrate Paystack and OPay behind one provider interface, so more providers can be added later. | Must |
| BE-PAY-02 | It shall expose only internal endpoints to the core (create payment link, get payment status, list payments for an order), authenticated with a service token; no other service may call it. | Must |
| BE-PAY-03 | It shall verify every provider webhook signature and confirm each payment with the provider’s API before marking it paid. | Must |
| BE-PAY-04 | Payment confirmation shall be idempotent: the same transaction reference is never counted twice. | Must |
| BE-PAY-05 | It shall store provider keys in the secrets manager and use its own database schema and user; card and bank details are never stored, as payment uses the providers’ hosted checkout. | Must |
| BE-PAY-06 | It shall run a daily reconciliation against provider records and report mismatches to Finance. | Should |
| BE-PAY-07 | It shall publish only payment status events (for example “order 123: payment confirmed”) to the core, with no amounts or account details on the shared queue. | Must |

### 6.2 Real-time service (BE-RT)

| ID | Requirement | Priority |
| --- | --- | --- |
| BE-RT-01 | The real-time service shall accept browser connections (server-sent events by default, WebSocket where needed), authenticated with a short-lived token issued by the core. | Must |
| BE-RT-02 | It shall subscribe to notification events on NATS and deliver each only to users allowed to see it, as stated in the event by the core. | Must |
| BE-RT-03 | It shall hold no business data and support reconnection with missed-event replay for a short window. | Should |

## 7. Communication and contracts

Every interface between services is written down once in `contracts/` and turned into code for each language.

| Contract | Format | Generated with |
| --- | --- | --- |
| Public API (core) | OpenAPI 3.1 | oapi-codegen (Go), openapi-typescript (frontend) |
| Internal payment API | OpenAPI 3.1 | oapi-codegen (Go) |
| Blueprint | JSON Schema | Go structs, Pydantic models, TypeScript types and Zod |
| Queue messages | JSON Schema, one per message type | Go structs, Pydantic models, TypeScript types |

**Public API rules**

- REST under `/api/v1`, JSON bodies, standard HTTP status codes and one error format (code, message, details, request ID).
- List endpoints use cursor pagination; writes accept an `Idempotency-Key` header so retries from poor connections never create duplicates.
- Breaking changes go to `/api/v2`; old versions are kept until clients move.

**Queue (NATS JetStream) subjects**

| Subject | Publisher | Consumer |
| --- | --- | --- |
| `intake.job.requested` | Core | Intelligence |
| `intake.job.progress` | Intelligence | Core, Real-time |
| `intake.job.completed` | Intelligence | Core |
| `agent.task.requested` | Core | Intelligence |
| `agent.task.completed` | Intelligence | Core |
| `events.domain.*` (from the outbox) | Core | Intelligence (analytics), Real-time |
| `payment.status.changed` | Payments | Core |
| `notify.user` | Core | Real-time |

**Message envelope (every message)**

```json
{
  "id": "uuid",
  "type": "intake.job.requested",
  "schemaVersion": 1,
  "tenantId": "uuid",
  "occurredAt": "2026-12-23T10:15:00Z",
  "correlationId": "uuid",
  "data": { }
}
```

Consumers must be idempotent (handle the same message twice safely), and every message carries the tenant ID so the receiving service applies tenant isolation.

## 8. Data architecture

One PostgreSQL database holds separate schemas per service, each reached by its own database user with only the rights it needs.

| Schema | Owner | Holds | Other access |
| --- | --- | --- | --- |
| `core` | Core | Tenants, users, roles, Blueprints and versions, compiled plans, records, tasks, approvals, runs, timers, documents metadata | None |
| `events` | Core | Append-only event log and outbox | Intelligence: read only |
| `intel` | Intelligence | Intake jobs, sections, sub-jobs, cache, embeddings (pgvector), model call log | Core: read only for job status |
| `analytics` | Intelligence | KPI results, conformance results, predictions | Core: read only |
| `payments` | Payments | Payment links, transactions, webhook log, reconciliation | None |

**Rules**

- Every table with tenant data has a `tenant_id` column and a row-level security policy. Each request or job sets the tenant on its database connection, so a code bug cannot return another tenant’s rows.
- Records of generated record types are stored in a generic records table (typed core fields plus validated JSON for custom fields), indexed for the fields used in filters; no new database tables are created per customer.
- The event table is append-only: no updates or deletes are allowed for any user. It is partitioned by month.
- Migrations are versioned per service (golang-migrate, Alembic) and run automatically on deploy; a migration that removes data needs a two-step release.
- Files (SOPs, attachments, proof of delivery) are stored in object storage under a tenant prefix, encrypted, and reached through short-lived signed URLs.
- Money is stored as integer kobo with a currency code, never as floating point.
- All timestamps are stored in UTC.

The entity list, Blueprint schema, event record and retention policy are defined in the main SRS, sections 10.1 to 10.4.

## 9. Security requirements

Security is enforced in the backend, in layers, so no single mistake exposes a tenant’s data or a payment.

| ID | Area | Requirement |
| --- | --- | --- |
| BE-SEC-01 | Tenant isolation | Row-level security on every tenant table; automated cross-tenant tests run on every build |
| BE-SEC-02 | Authentication | Argon2id passwords, TOTP two-factor (required for admins), lockout after repeated failures, session revocation |
| BE-SEC-03 | Authorisation | Permission checks on every endpoint and every queue consumer; data passed to AI is filtered by the requesting user’s permissions first |
| BE-SEC-04 | Payment isolation | Separate service, keys, schema and database user; the intelligence service has no network route or credentials to it; no payment details on the shared queue or in AI prompts |
| BE-SEC-05 | Prompt injection | SOPs, emails and messages are treated as data; agents have least-privilege tools; client-facing or irreversible actions need human approval; outputs are schema-checked |
| BE-SEC-06 | File uploads | Type and size allow-list, virus scan (ClamAV), parsing in a sandboxed worker with no network access |
| BE-SEC-07 | Rule safety | Blueprint conditions use CEL only; no code execution from Blueprints |
| BE-SEC-08 | Secrets | Secrets in a secrets manager (cloud) or `.env` files outside Git (laptop); separate test and live keys; secret scanning in CI |
| BE-SEC-09 | Transport and storage | TLS 1.2+ everywhere, including between services; encryption at rest for database, backups and files |
| BE-SEC-10 | Abuse and cost | Rate limits per user and tenant; token budgets; alerts on unusual traffic or AI cost |
| BE-SEC-11 | Webhooks | Incoming provider webhooks verified by signature; outgoing webhooks signed, with timestamp checks against replay |
| BE-SEC-12 | Audit | Append-only audit log of logins, permission changes, approvals, agent actions and operator access to tenant data |
| BE-SEC-13 | Supply chain | Pinned dependencies, automated vulnerability scanning of code and container images |
| BE-SEC-14 | Privacy | NDPA compliance: data export and deletion per person, breach response plan, no tenant data used for templates or training without consent |

The OWASP Top 10 for web applications and the OWASP Top 10 for LLM applications are used as review checklists before each release.

## 10. Non-functional requirements

Targets apply to the cloud-hosted pilot and live service, and are to be confirmed during the pilots.

| ID | Category | Requirement | Target |
| --- | --- | --- | --- |
| BE-NFR-01 | Performance | Core API read requests | 95% under 300 ms server time |
| BE-NFR-02 | Performance | Workflow actions (submit, approve, transition) | 95% under 1 s, including event write |
| BE-NFR-03 | Performance | SOP intake for a 20-page SOP | Draft Blueprint within 5 minutes |
| BE-NFR-04 | Performance | Event to browser update through the real-time service | Under 2 s for 95% of events |
| BE-NFR-05 | Scalability | Pilot and early growth without redesign | 50 tenants, 2,000 users, 1 million events a month; services scale by adding containers |
| BE-NFR-06 | Availability | Monthly uptime of the core API | 99.5% |
| BE-NFR-07 | Reliability | No committed write, event or timer lost on restart or crash | Zero loss; verified by restart tests |
| BE-NFR-08 | Recovery | Backup and restore | Daily backups kept 30 days, copy in a second region; restore within 4 hours, losing at most 24 hours of data |
| BE-NFR-09 | Observability | Traces, metrics and logs across all services, linked by request and correlation ID | Every request traceable end to end |
| BE-NFR-10 | Observability | Dashboards and alerts for errors, latency, queue backlog, failed jobs and AI cost per tenant | Alert within 5 minutes of a breach |
| BE-NFR-11 | Cost | AI and hosting cost per tenant | At most 25% of plan revenue |
| BE-NFR-12 | Maintainability | Changing an AI provider or adding a payment provider | Only a new adapter; no changes to business logic |
| BE-NFR-13 | Testability | Automated test coverage of domain logic and the runtime engine | At least 80% line coverage for `domain` and `runtime` packages |

## 11. Environments, deployment and testing

The same containers run on the developer’s laptop and in the cloud; only configuration changes.

| Environment | Where | Data | Keys |
| --- | --- | --- | --- |
| Development | Laptop, Docker Compose | Test and anonymised data only | Test keys in `.env` (not in Git) |
| Staging | Cloud (Google Cloud, AWS or Oracle, to choose) | Test data and pilot rehearsal data | Test keys in the secrets manager |
| Production | Same cloud provider, nearest suitable region | Real tenant data | Live keys in the secrets manager |

**Repository layout**

```
swift-lab/
  services/core/          # Go: cmd/, internal/modules/..., internal/ports, internal/adapters
  services/payments/      # Go
  services/intelligence/  # Python: intake/, gateway/, agents/, analytics/
  services/realtime/      # Bun
  apps/web/               # Next.js (see Frontend SRS)
  contracts/              # OpenAPI, JSON Schemas, message schemas
  deploy/                 # Docker Compose, cloud configuration
  docs/  CLAUDE.md
```

Each service has its own `CLAUDE.md` with its rules (for example: the intelligence service never imports payment code; all core queries go through tenant-scoped repositories).

**Pipeline (CI/CD)**

1. On every pull request: lint, type checks, unit tests, contract checks (generated code is up to date), secret scan, dependency scan.
2. On merge to main: integration tests with testcontainers, build container images, scan images, deploy to staging.
3. Release to production manually after staging checks; database migrations run first.

**Testing**

| Level | What it covers |
| --- | --- |
| Unit | Domain logic, CEL rules, Blueprint validation, splitter and classifier |
| Runtime engine | Every node type, loops, parallel joins, timers, restart and resume, recursion guard |
| Integration | Each service with real PostgreSQL and NATS in containers |
| Contract | Messages and APIs match `contracts/` in every language |
| Security | Cross-tenant access tests, payment isolation test, prompt-injection test set |
| AI quality | A fixed set of real SOPs with hand-made Blueprints; acceptance rate and cost tracked per model |
| Load | Pilot-scale load on staging against section 10 targets |

## 12. Acceptance criteria and open issues

The backend MVP is accepted when the three pilot processes run on it in staging and production with the security and reliability checks passing.

**Acceptance criteria**

- [ ] All Must requirements in sections 4 to 6 pass their tests
- [ ] An SOP goes from upload to a draft Blueprint within the time target, with every element traceable to its source
- [ ] Published Blueprints run correctly for all node types, and runs survive a restart of every service
- [ ] Cross-tenant and payment-isolation security tests pass; no payment details appear in AI calls, queue messages or logs
- [ ] Paystack and OPay test-mode payments confirm correctly, with no duplicate counting
- [ ] The model gateway fails over automatically when a provider is switched off during a test
- [ ] Observability dashboards and alerts work for errors, queue backlog and AI cost

**Open issues**

1. Which cloud provider and region for staging and production?
2. NATS JetStream or Redis Streams as the message queue (NATS is recommended)?
3. Build authentication in the core, or use a self-hosted identity server such as Keycloak later?
4. Subquadratic API access, pricing and the tasks it will handle
5. OPay merchant API access and fees for the pilot
6. Legal confirmation of retention periods and cross-border data rules under the NDPA
