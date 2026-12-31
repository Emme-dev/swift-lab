# Swift Lab: Architecture

**Status:** Approved by the product owner on 25 December 2026, including decisions AD-1 to AD-21. AD-27 was approved on 26 December 2026, AD-28 on 27 December 2026, AD-29 on 28 December 2026, and AD-30 on 30 December 2026.
**Based on:** `docs/PRD.md` and `docs/DESIGN.md` (both approved), and the Backend and Frontend SRS in `docs/source/`.

This document says how Swift Lab is built: which services exist, what each one owns and how they work together. Tables and columns belong in `DATABASE.md`. Endpoints and message fields belong in `API.md`. If this document conflicts with the PRD, the PRD wins.

## Contents

1. Overview
2. Technology stack
3. Services and ownership
4. Inside the core
5. The other services
6. Key data flows
7. Contracts and code generation
8. Events and messaging
9. Data access and tenant isolation
10. Authentication and authorization
11. AI architecture
12. Payment isolation
13. Security boundaries
14. Errors and reliability
15. Configuration
16. Observability
17. Testing
18. Environments and deployment
19. Folder structure
20. MVP and later scaling
21. Decisions
22. Open items
23. Changes needed in the current code

## 1. Overview

Swift Lab has four backend services and one web app. The core holds every business rule. The other services do one specialised job each.

| Part | Built with | In one sentence |
| --- | --- | --- |
| Web app | Next.js | Shows data and sends actions. It decides nothing |
| Core | Go | The public API, and the owner of all business rules, permissions and process runs |
| Intelligence | Python | Reads SOPs, calls AI models and calculates analytics, working only from queued jobs |
| Payments | Go | Talks to Paystack and OPay, isolated from everything except the core |
| Real-time | Bun | Pushes updates to browsers, exactly as the core instructs |

They share PostgreSQL, NATS JetStream, object storage and Redis, each with separate access rights.

**Who may talk to whom.** Anything not listed is blocked.

| From | To | How |
| --- | --- | --- |
| Browser | Web app, core, real-time | HTTPS on one address (AD-12) |
| Browser | Object storage | Short-lived signed links from the core |
| Browser | Payment provider | Redirect to hosted checkout |
| Core | Payments | Internal HTTP with a service token |
| Core | Intelligence, real-time | NATS messages only |
| Intelligence | Core | NATS messages only |
| Intelligence | AI providers | HTTPS, through the model gateway only |
| Payments | Core | NATS, payment status only |
| Payments | Paystack and OPay | HTTPS |
| Paystack and OPay | Payments | One webhook address per provider (AD-15) |
| Core | Email provider, Google, Microsoft, ClamAV | Through adapters |

## 2. Technology stack

| Area | Choice | Reason |
| --- | --- | --- |
| Core and payments | Go, chi, pgx, sqlc, golang-migrate | Fast, simple to deploy, and SQL is checked when code is generated |
| Rules | cel-go | Evaluates conditions safely and cannot run code |
| Intelligence | Python, FastAPI, Pydantic, SQLAlchemy 2, asyncpg, Alembic | The strongest libraries for documents, AI and analytics |
| Document conversion | Pandoc for Word. Docling or MarkItDown for PDF | Converts without AI. The PDF tool is chosen by test in phase 5 |
| Model access | LiteLLM, used as a library | One interface to several providers, with no extra server to run |
| Small models | scikit-learn, LightGBM | Cheap and explainable |
| Real-time | Bun, TypeScript | Light, and handles many open connections |
| Web app | Next.js, Astryx, TanStack Query, React Flow | Set by the Frontend SRS |
| Database | PostgreSQL with pgvector | One store for transactions, row-level security and search vectors |
| Messaging | NATS JetStream | Durable queues in one small server, with rights per subject (AD-9) |
| Files | SeaweedFS on a laptop. The cloud provider's object storage in staging and production | Both use the S3 interface, so only configuration changes (AD-19) |
| Cache and rate limits | Redis | Holds only data that can be lost |
| Virus scan | ClamAV | Runs as its own container |
| Local and packaged running | Docker Compose, containers | The same containers run everywhere |

**Rules for dependencies**

- Pin exact versions with lock files. Python packages are also pinned by hash.
- CI looks up every lock file in the public OSV database with osv-scanner, and fails on any known vulnerability. A new report can therefore fail a build without a code change. Upgrade the package. An exception needs the product owner's approval.
- Check the licence and support status before adding or upgrading anything.
- Use supported language versions only.
- The web app uses ESLint 10. Three plugins inside the Next.js rules (`eslint-plugin-react`, `eslint-plugin-import` and `eslint-plugin-jsx-a11y`) do not list it as supported yet, so npm prints warnings. Check this again at each Next.js upgrade.
- Prefer the standard library when the extra code is small.

## 3. Services and ownership

| Service | Owns | Must never |
| --- | --- | --- |
| Core | Tenants, users, permissions, Blueprints, runs, records, tasks, events, files, notifications, audit | Call an AI provider, or hold payment provider keys |
| Intelligence | Intake processing, model gateway, agent reasoning, embeddings, KPI and SOP vs reality results | Change business data, decide a permission, or reach payments |
| Payments | Payment links, transactions, provider webhooks, proof files, reconciliation | Hold business rules, or send amounts over the queue |
| Real-time | Open browser connections | Store business data, or decide who may see something |
| Web app | Screens and unsaved input | Enforce a rule alone, or call intelligence or payments |

**Database schemas**

| Schema | Owner | Other readers |
| --- | --- | --- |
| `core` | Core | None |
| `events` | Core | Intelligence, through read-only views |
| `intel` | Intelligence | Core, through read-only views of job status and results |
| `analytics` | Intelligence | Core, through read-only views |
| `payments` | Payments | None |

A service reads another's data only through views published for it (AD-16). Those views are contracts, so changing one needs the same care as changing an API.

## 4. Inside the core

### 4.1 Modules

| Module | Responsibility |
| --- | --- |
| `tenants` | Tenants, departments, settings, logo and company name |
| `auth` | Sign-in, sessions, users, roles, permissions, signed links |
| `intake` | SOP uploads, job requests and status, clarifying questions |
| `blueprints` | Drafts, validation, versions, comparison, publishing and compiled plans |
| `runtime` | Runs, steps, tasks, approvals, timers, waits and cases |
| `records` | Record types, records, organisations, people, comments and attachments |
| `agents` | Agent settings, autonomy checks, drafts, action log and kill switches |
| `events` | Event log, outbox and relay |
| `notifications` | Notification rules, preferences and delivery |
| `integrations` | Inbound email, and the core's side of payments |
| `insights` | KPI definitions, dashboards and access to analytics results |
| `audit` | Audit list and export |
| `health` | Liveness and readiness |

`intake`, `agents` and `insights` are additions to the list in the Backend SRS (AD-13). They are folders inside the core, not new services.

### 4.2 Layers

| Layer | Does | May use |
| --- | --- | --- |
| Handlers | Turn HTTP requests or messages into calls to a service. Check format and return errors | Services, generated contract types |
| Services | Run one use case: check permission, open the transaction, call the domain, save, record the event | Domain, repositories, ports, other modules' public interfaces |
| Domain | Pure rules and state changes, with no input or output | Nothing outside the domain |
| Repositories | Read and write this module's tables, inside a tenant transaction | sqlc queries, domain types |

**Ports** are interfaces that the core needs from outside: storage, message bus, payments, email, virus scan, sign-in providers and clock. **Adapters** implement them. Only the start-up code knows which adapter is in use.

### 4.3 Rules between modules

- A module calls another only through its public interface, or reacts to its events.
- No module reads or writes another module's tables, or joins to them.
- When one action must change several modules together, the first service opens the transaction and passes it on. Each module still writes only its own tables.
- Use a direct call when the result is needed now. Use an event when the reaction can happen later.
- Dependencies never form a circle. A CI check enforces this and the layer rules.

### 4.4 Workflow engine

- **Compile once.** Publishing turns a Blueprint version into a plan of steps, transitions, compiled rules and forms. Versions never change, so a cached plan never goes out of date.
- **One engine.** It has no code for a particular customer or process.
- **Conditions are structured.** The Blueprint stores a field, an operator, and either a fixed value or another field, such as "PO total equals quote total". The compiler turns them into CEL. It rejects any field that is not on the allowed list, and any two fields of different types or currencies. A comparison with an empty field is false. Nobody writes CEL by hand.
- **Money has a unit.** A Blueprint money value states its currency and unit. The compiler converts it to whole kobo. Two amounts are also compared in whole kobo.
- **Cases can open directly.** A path that leaves a decision may open a case and names the role it goes to. The run waits at the decision, and follows the path when the role resolves the case. An exception may also open a case when a step is late. The step stays open, and resolving that case does not complete it.
- **State changes at the start.** The record takes a step's state when the run reaches the step and it starts, not when it ends. A step held during a cancellation has not started, so the state stays as it was.
- **One change at a time.** Each action locks its run, so two people cannot move it at once.
- **Outside calls happen after saving.** The engine never waits for email, payments or AI inside a transaction. It saves the intention, and a worker carries it out.
- **Timers live in the database.** Workers claim due timers so that each takes effect once, even with several core instances. Missed timers fire after a restart.
- **Loops are safe.** Loop limits, and a guard against a run starting itself again, are part of the engine.

## 5. The other services

### 5.1 Intelligence

| Part | Responsibility |
| --- | --- |
| `intake` | Convert, split, classify, plan, run sub-jobs, merge and find gaps |
| `gateway` | The only code that can call an AI provider |
| `agents` | Produce a draft or proposed action from the data it was given |
| `analytics` | KPIs, SOP vs reality and predictions |

- It has no public address. Its HTTP server answers health checks only.
- It confirms a message only after its result is saved and its reply is published. A crash repeats the work, and the repeat is harmless.
- **Conversion runs in a sandbox** (AD-14): a separate process from the same image, with no network, a read-only file system, and limits on time, memory and pages. Files go in and out through a private working folder.

### 5.2 Payments

A small Go service with two separate entrances:

| Entrance | Reached by | Accepts |
| --- | --- | --- |
| Internal API | Core only | Create link, get status, list payments for an order, record a manual payment with its proof, reconciliation report |
| Webhooks | Payment providers only | One address per provider, signature required |

Each provider sits behind one interface. Section 12 describes the isolation.

### 5.3 Real-time

- It listens to one subject, `notify.user`. Each message names the allowed recipients, chosen by the core.
- Messages say what changed, not the content: a type and an ID. The browser then fetches the data from the core, which checks permission again.
- A browser that reconnects within 5 minutes receives what it missed. After that, it reloads.
- If this service is down, the web app checks the core every 30 seconds. Nothing is lost.

### 5.4 Web app

- Server components may read from the core. All changes go from the browser to the core API.
- Types come from `contracts/`. There are no handwritten request types.
- Forms are drawn from definitions returned by the core.
- The Swift Lab theme is the only place that holds colour values, as `DESIGN.md` requires.
- Pages use a strict content security policy with a new code per request, and no third-party scripts.
- Browser errors are sent to the core, which passes them to monitoring.

## 6. Key data flows

### 6.1 SOP intake

| # | Where | What happens |
| --- | --- | --- |
| 1 | Browser, core | The owner uploads a file through a signed link. The core checks its real type and size, then scans it |
| 2 | Core | A file that fails is deleted. For a clean file, in one transaction, the core saves the job, its event and an outbox message |
| 3 | Core | The relay publishes `intake.job.requested` with a file reference, never the content |
| 4 | Intelligence | The sandbox converts the file to text with source anchors. No AI is used |
| 5 | Intelligence | Rules split and label the sections. Payment sections, and any that might be, are marked "no AI" |
| 6 | Intelligence | The planner creates one sub-job per remaining section. Roles and terms run first |
| 7 | Gateway | Each call is checked, redacted, budgeted and routed. The result must match its schema and cite real anchors. One retry on another model, then "Needs review" |
| 8 | Intelligence | Results are merged by rules. Gaps become questions. The draft is saved and `intake.job.completed` refers to it |
| 9 | Core | The draft is validated again and saved with its questions. The owner is notified |

Progress messages go to the core, which updates the job and tells the owner's browser through `notify.user`.

### 6.2 A workflow transition

| # | What happens |
| --- | --- |
| 1 | The browser sends the action with an idempotency key |
| 2 | The core checks the session, permission, process role and any segregation-of-duties rule |
| 3 | It opens a tenant transaction and locks the run |
| 4 | The engine validates the form, evaluates conditions and finds the next step. A move that is not in the plan is refused |
| 5 | In the same transaction it saves the record, run, new tasks, timers, events and outbox messages |
| 6 | It replies to the browser with the new state and allowed actions |
| 7 | The relay publishes the messages. Notifications, live updates, agents and analytics react |

If anything fails before step 6, nothing is saved. If a later reaction fails, it is retried and the transition stands.

### 6.3 An agent draft

| # | Where | What happens |
| --- | --- | --- |
| 1 | Core | The engine reaches an agent step. It checks the kill switches and that this is not a payment step |
| 2 | Core | It builds the smallest set of data the task allows, filtered by permission, with payment fields removed |
| 3 | Core | It saves the request and a time limit, then publishes `agent.task.requested` |
| 4 | Intelligence | The agent uses rules or a small model first, then a larger one if needed, always through the gateway |
| 5 | Intelligence | It returns a draft or proposed action, a short reasoning summary and its sources |
| 6 | Core | It checks the schema, the kill switches again, the agent's permissions and its autonomy level |
| 7 | Core | It applies the action, or shows the draft for approval. Client commitments and deletion always need a person |
| 8 | Core | It records the agent, inputs, result and approver as an event |

On failure, timeout or a switched-off agent, the task goes to the fallback role. A late result is recorded but not applied.

When a level 3 step has a condition on the record and it is not met, the core sends no request. The fallback role gets a normal task, and an event says that the agent was skipped, without any value. It is not an error of the agent (API-46).

### 6.4 A payment confirmation

| # | Where | What happens |
| --- | --- | --- |
| 1 | Core | A payment step starts. After saving, a worker creates a payment request, using the step's ID so that repeats return the same request |
| 2 | Browser | The client selects Pay with a provider. The core asks payments for the link then (API-9), and the client continues on the provider's page |
| 3 | Payments | The provider's webhook arrives. Its signature is checked and it is stored |
| 4 | Payments | The service asks the provider's API to confirm the payment. A browser returning from checkout proves nothing |
| 5 | Payments | It records the transaction once, using its reference, and publishes `payment.status.changed` with status only |
| 6 | Core | It reads the total paid from payments, and saves it with the step's payment status. The order does not move yet |
| 7 | Core | A permitted Finance user sees the amounts and confirms |
| 8 | Core | The run moves on as a normal transition |

If no webhook arrives, payments checks open links with the provider on a schedule. A daily reconciliation finds anything still missing.

**A payment made another way.** Finance can record a bank transfer or cash instead of steps 2 to 5, with the method, reference, amount, date and a proof file. The amount, reference and file go to payments, and the core keeps only the new total paid. The audit log records who did it and when, without the amount, because events hold no payment details.

**A payment to a supplier** (AD-30). Swift Lab sends no money out. Finance pays outside Swift Lab and records the payment with the same details and a proof file. All of it goes to payments, where it is kept apart from money received. The core keeps nothing except the audit log entry, without the amount.

### 6.5 Cancelling a record

| # | What happens |
| --- | --- |
| 1 | The process owner cancels and gives a reason. Nobody else can, and no agent can |
| 2 | If no money was received, the core stops the run at once. It cancels open tasks, timers and waits, refuses late agent results and writes the events, in one transaction |
| 3 | If a payment is confirmed or money has been received, Finance gets an approval task first, due in 24 business hours. The owner cannot approve their own request |
| 4 | While Finance decides, the core holds the steps that the Blueprint marks as impossible to undo: dispatch, delivery and release of goods. Only steps not yet started are held. A delivery in progress may be finished: the record is then marked "Delivered during cancellation review" and Finance is told. All other work continues |
| 5 | Without a decision, the Sales Manager is told after 24 business hours and the Managing Director after 48, or the roles that the Blueprint names. Finance still decides |
| 6 | If Finance refuses, held steps resume by themselves. If Finance approves, step 2 follows |
| 7 | After saving, a worker tells payments to cancel open payment requests, so no new checkout link can be made |
| 8 | Money that still arrives later is recorded, and Finance is told. The record stays cancelled |

The engine knows only the marker `isIrreversible`, never a step's name, so it works for every process.

**Business hours** come from one calendar per tenant: working days, working hours and public holidays. Nigerian public holidays are shared data that operators load each year, and a tenant can add its own exceptions. The core works out due times by rule, in the tenant's time zone, and works them out again when the calendar changes. An alert tells the operator in December if next year's holidays are not loaded.

People handle any refund, outside Swift Lab. No agent takes part, and no service sends money.

## 7. Contracts and code generation

| Contract | Location | Generated for |
| --- | --- | --- |
| Public API | `contracts/openapi/` | Core, web app |
| Payment operations of the public API | `contracts/openapi/core-payments.yaml` | Core, web app |
| Internal payment API | `contracts/openapi/payments-internal.yaml` | Core, payments **only** |
| Blueprint | `contracts/json-schema/` | Core, intelligence, web app |
| Message envelope and messages | `contracts/json-schema/` | Each publisher and consumer |
| AI task inputs and results | `contracts/json-schema/` | Intelligence, and the core where it stores the result |

- Change the contract first, regenerate, then change the services.
- The Go generator (oapi-codegen 2.9.0) still needs the marker `x-go-type: Nullable` on a field that a request can clear with null. Without it, "not sent" and "cleared" look the same. Its template for bodies with several shapes is replaced by our own in `contracts/generator/templates/`, so that no extra runtime package is needed.
- Generated files are committed and never edited by hand. CI regenerates them and fails if they differ.
- One command, `npm run contracts:generate`, runs every generator in one Docker container with pinned versions and no network. Only Node and Docker are needed. The same input always gives the same files.
- `contracts/targets.json` lists the services that get each contract. A contract without an entry fails the build.
- **Payment isolation is part of the build.** Types of the internal payment contracts are generated only for the core and payments. Types for Finance's own screens are generated only for the core and the web app, and hold no provider reference. The check fails if a payment contract is given to any other service, or if an internal payment type or word appears in the web app. It also fails if any payment type, payment word or business amount appears in intelligence or real-time.
- Fields that a request can clear use a type with three states: not sent, `null` and a value.
- Generated types do not replace checking. Incoming API data and messages are validated when they arrive.
- The public API is `/api/v1`. New optional fields are allowed. A breaking change needs `/api/v2`.
- Messages and Blueprints carry a schema version. Consumers support the current and previous versions during a release.

## 8. Events and messaging

**Outbox.** Every change writes its event and outbox message in the same transaction. A relay publishes them at least once. Payments has its own outbox for the same reason.

| Subject | From | To |
| --- | --- | --- |
| `intake.job.requested` | Core | Intelligence |
| `intake.job.progress`, `intake.job.completed` | Intelligence | Core |
| `intake.job.cancelled`, `intake.subjob.requested` | Core | Intelligence |
| `knowledge.article.changed` | Core | Intelligence |
| `agent.task.requested` | Core | Intelligence |
| `agent.task.completed` | Intelligence | Core |
| `events.domain.*` | Core | Core modules, intelligence |
| `payment.status.changed` | Payments | Core |
| `notify.user` | Core | Real-time |

- Every message has the standard envelope: ID, type, schema version, tenant, time, correlation ID and data.
- Consumers remember processed message IDs, so a repeat has no effect.
- Order is kept per record. Do not rely on order between records.
- A message that fails 5 times is set aside, raises an alert and can be replayed.
- Each service has its own NATS account rights. Intelligence cannot read `payment.*` or `events.domain.payment`. Payments can publish only its status and read nothing.
- Messages carry IDs and references instead of content where possible. They are kept for 7 days at most. Agent messages are deleted once handled, and after 24 hours at most.
- **Events hold no personal data and no payment details.** They name actors by ID. This matters twice: events can never be deleted, and intelligence can read them.

## 9. Data access and tenant isolation

- Every tenant table has `tenant_id` and a row-level security policy that also applies to the service's own user.
- Each request or job opens a transaction and sets its tenant there. With no tenant set, queries return nothing.
- The tenant comes from the verified session or message, never from a value the browser chose.
- Repositories offer only tenant-scoped functions, so a developer cannot forget the filter.
- **Two database users per service** (AD-17): one owns the tables and runs migrations, and the other runs the service. The running service cannot switch off a policy or edit the event log.
- Background workers that serve all tenants, such as the relay and timer scheduler, use narrow database functions. These return only the IDs of waiting work. The work itself runs inside that tenant's own transaction.
- Generated record types share one records model. No customer gets their own tables.
- Files are stored under a tenant prefix. Cache keys, search and AI caches always include the tenant.

**File areas**

| Area | Core | Intelligence | Payments | Holds | Added |
| --- | --- | --- | --- | --- | --- |
| SOP uploads | Read and write | Read | No access | Original SOP files | Now |
| Attachments | Read and write | No access | No access | Record attachments and proof of delivery | Now |
| AI input | Write | Read | No access | Copies of attachments that an agent task is allowed to use | Phase 19 |
| AI output | Read | Write | No access | Large results, such as a draft Blueprint | Phase 10 |
| Payment files | No access | No access | Read and write | Proof of payments recorded by Finance, received or made | Phase 21 |

**Storage rules** (AD-20, AD-23)

- Each area is a separate bucket, and every file in it sits under a tenant prefix.
- Each service has its own storage credentials with only the rights in the table. No service uses the administrator credentials, which only create buckets and accounts.
- Intelligence can only read SOP uploads. It has no rights at all on attachments. The AI output area is the only one it writes to.
- Payments can use only the payment files area. Real-time and the web app have no storage credentials. Browsers use short-lived signed links, which they always get from the core. For payment files, the core passes on a link made by payments.
- Browsers may send files to storage only from our own pages. On a laptop, storage is open to that computer only (`127.0.0.1`).
- Payments scans its own files with ClamAV before accepting them.
- **Proof of a payment recorded by Finance is stored only in the payment files area.** Any other file on a payment step, such as one a client uploads, stays in the attachments area. Neither can be read by intelligence.
- The core copies an attachment to the AI input area only if an agent task was granted that file and the file is known not to be payment-related. If it is not certain, it is treated as payment-related and not copied.
- Intelligence receives a file reference only after the file passes its scan.
- Copies in the two AI areas are deleted automatically after 30 days.
- A file that is too large or too deep inside to be scanned completely counts as infected. The limit is 200 MB of unpacked content.
- Tests on every build prove each refusal: intelligence reading attachments, intelligence writing SOP uploads, a payment file being copied for AI, and both the core and intelligence reading the payment files area.

## 10. Authentication and authorization

### 10.1 Sign-in and sessions

Authentication is built into the core (AD-10).

| Topic | Rule |
| --- | --- |
| Methods | Email and password, plus a one-time code (TOTP). Google and Microsoft through OpenID Connect |
| Two-factor | Required for tenant admins, including those using Google or Microsoft. Available to everyone. Ten recovery codes help after a lost phone |
| Passwords | Hashed with Argon2id. Repeated failures lock the account for a time |
| Workspace | Sign-in asks for the workspace address first. Accounts are looked up only inside that tenant |
| Access token | Random, stored only as a hash, valid for 10 minutes, in an HTTP-only cookie |
| Refresh token | Replaced at each use, stored only as a hash. Reusing an old one ends the session |
| Ending a session | Takes effect at once, because the core checks the session on every request |
| Inactivity | Sign-out after 60 minutes idle and 12 hours in total, with a warning one minute before |
| Request forgery | Cookies limited to this site, plus an origin check on every change |
| Real-time | The core sets a separate cookie, valid for 60 seconds, that only opens a live connection |

Signing keys for real-time are asymmetric. The real-time service can check a token but cannot create one.

### 10.2 Permissions

A request passes every check in this order:

1. Is the session valid, and which tenant is it for?
2. Does the user's role allow this action? (PRD section 9)
3. Does the user hold the process role for this step or record?
4. Does a rule forbid it, such as segregation of duties?

- Permissions are read from the database, not from the token, so a change applies immediately.
- Responses include the actions the user may take. The web app uses them only to hide buttons.
- Something the user may not see returns "not found", so its existence is not revealed.
- Message consumers check permission as well, not only HTTP endpoints.
- **Clients and suppliers** use an account or a signed link. A link is a random value stored as a hash. It opens one request, expires and can be revoked.
- **Swift Lab operators** have separate accounts. Their access to tenant data needs a reason and is recorded.
- **Workspaces are created only by an operator in the MVP** (AD-22), with a recorded command that invites the first tenant admin by email. The command runs inside the core and has no public endpoint.
- **Services** use their own credentials for the database, queue, storage and payment API. No credential is shared.

## 11. AI architecture

### 11.1 Model gateway

Every AI call goes through these steps:

| # | Step | Rule |
| --- | --- | --- |
| 1 | Check | The task type must be registered, with an input and output schema |
| 2 | Avoid | Use a rule, a cached answer or a small model if it is good enough |
| 3 | Redact | Remove payment details, account numbers and marked fields. If this fails, do not send |
| 4 | Budget | Check the tenant's monthly tokens. Warn at 80%. Then use cheaper models, or queue work that is not urgent |
| 5 | Route | Choose the cheapest healthy model that meets the task's quality score |
| 6 | Call | Set a time limit. On error or timeout, try the next model once |
| 7 | Validate | Check the output against its schema and sources. Retry once on another model, then ask a person |
| 8 | Record | Save model, tokens, cost, time and reason. Do not save content that holds personal data |

- A failing provider is rested for a time, then returns when healthy.
- A provider is used only if its data terms are approved. A tenant can exclude any provider.
- Each task allows one switch after an error or timeout, and one retry after an invalid result. That is at most three calls, which caps the cost.
- Subquadratic is added as an adapter when access is confirmed (D19).
- Embeddings also go through the gateway. All vectors in one index use the same model.
- CI fails if code outside the gateway imports a provider or LiteLLM.

### 11.2 Defence against prompt injection

Assume that any SOP, email, message or record may contain hostile text. No single defence is trusted alone.

- Source content is sent in a marked data block, separate from instructions.
- Agents cannot browse the web, run code, or query the database or storage freely.
- An agent receives only the data and tools granted for one task. It can only **propose** an action.
- The core checks each proposal as it would check an untrusted user.
- Client commitments and deletions always need a person.
- Outputs must match a strict schema. Free text is shown as plain text, never as HTML or a live link.
- A set of attack examples runs in CI and before every change of model or prompt.

### 11.3 Search and analytics

- Knowledge search filters by tenant **and** the user's permissions before anything reaches a model. Answers cite sources or say that none was found.
- Questions about debt or money received are answered by rule-based reports, never by AI (D7).
- KPIs are calculated by code from events. AI may explain a result but does not calculate it.
- **SOP vs reality is our own code** (AD-21). It compares each run's events with the plan of its own Blueprint version and finds skipped steps, out-of-order steps, rework loops and waiting time per step. It uses no AI.
- Predictions use small models trained on one tenant's data. Payment data is never an input.

## 12. Payment isolation

**The rule keeps payment details away from AI and keeps the internal payment contract private. It does not hide business amounts from people.**

| Kind | What it is | Who has it |
| --- | --- | --- |
| Business amounts | Quote total, invoice amount, amount due, amount paid, payment status | The core. The web app shows them to roles allowed to see them. Never intelligence or real-time |
| Payment details | Provider references and responses, account details, keys, webhook data | Payments only. Never the web app, real-time or intelligence |
| Checkout address | The provider's hosted page | Payments makes it, the core returns it, and the web app only redirects to it |

**Intelligence receives no amounts at all.** Agents get items and quantities. The core adds prices and totals from the price list, and compares amounts, by rule. Files that show prices, such as a purchase order, are not copied to the AI input area. Limits written in an SOP, such as "above ₦5m", are rules and not amounts of a customer, so they may be read.

| Layer | Protection |
| --- | --- |
| Network | Payments has its own network, with routes only to its database, NATS, file storage, ClamAV and the providers. Intelligence, real-time and the web app have no route to it |
| Credentials | Only payments holds provider keys. Only the core holds the service token |
| Database | Separate schema and users. No other service has any rights to it |
| Queue | Status only, with no amount, reference or account detail. Intelligence cannot subscribe |
| Public API | Business amounts are left out unless the caller's role may see them. No answer has a provider's reference |
| Blueprint | Validation refuses an agent on a payment step, or one that is granted a money field |
| Data model | Record fields can be marked as payment data. The core removes them, and every money field, from events, agent tasks and search |
| Gateway | Redaction as a last check |
| Files | Proof files have their own bucket, which only payments can use. Other files on payment steps stay in the attachments area, which intelligence cannot read |
| Code | Internal payment types are generated only for the core and payments. CI fails if they appear elsewhere |
| Tests | A test on every build proves that intelligence cannot reach payments |

- The core stores the amounts asked for and paid, the payment status and the ID of the payment request. Each transaction, reference and provider response stays in payments (DB-1).
- Swift Lab never receives card or bank details. They are entered on the provider's page.
- Payment reminders and escalations come from fixed rules, never from an agent.
- A blocked attempt to reach payments is logged and alerts the operator.

## 13. Security boundaries

| Boundary | Main risk | Protection |
| --- | --- | --- |
| Internet to web app and core | Attack, abuse | TLS, rate limits per user, tenant and address, input checks, strict browser headers |
| Tenant to tenant | Data leak | Row-level security, scoped repositories, cross-tenant tests on every build |
| Uploaded file to system | Malware, hostile documents | Type and size limits, ClamAV, sandboxed conversion, never opened in the page |
| Untrusted text to AI | Prompt injection | Section 11.2 |
| Intelligence to payments | Payment data reaching AI | Section 12 |
| Provider webhook to payments | Forged payment | Signature, confirmation with the provider, each reference counted once |
| Inbound email to core | Forged sender, malware | Provider signature, scanning, content treated as data |
| Service to service | One service compromised | Separate credentials with the least rights, TLS outside the laptop |
| People to production | Misuse | Named accounts, two-factor, logged access, no shared passwords |

- Secrets come from `.env` files outside Git on a laptop and from a secrets manager in the cloud. They never appear in logs, images or browser code.
- Data is encrypted at rest: database, backups and files.
- Logs hold IDs, not personal data, tokens, file content or payment details.
- The audit log records sign-ins, permission changes, approvals, agent actions and operator access.
- **Deleting a person's data** removes it from records, files, search, AI caches and logs. Events keep only an ID that no longer leads to anyone. A lawyer must confirm this approach (D4).

## 14. Errors and reliability

**One error format:** code, message, details and request ID. The code is stable for programs, and the message is safe to show to users.

| Kind | HTTP status | Behaviour |
| --- | --- | --- |
| Invalid input | 400 or 422 | List each field and its problem |
| Not signed in | 401 | Return to sign-in and keep unsaved input |
| Not allowed | 403 | Only when the user may know the item exists |
| Not found, or not visible | 404 | The same answer for both |
| Already changed or already done | 409 | Say what changed, so the user can refresh |
| Too many requests | 429 | Say when to try again |
| Unexpected | 500 | A reference code for the user, full detail in the logs |
| Dependency down | 503 | Say whether work was saved |

**Rules**

- Add context to an error once, log it once, and never hide it behind a success.
- Every outside call has a time limit. Retries use growing delays, and only for actions that are safe to repeat.
- Changes accept an `Idempotency-Key`. The stored result is returned for a repeat.
- A missing required setting stops the service at start-up. It never falls back to a default silently.

**When a part is down**

| Down | Effect |
| --- | --- |
| Intelligence or all AI providers | Agent work goes to people. Intake waits in the queue |
| Real-time | Browsers check every 30 seconds |
| NATS | Actions still work. Messages wait in the outbox |
| Redis | Caches are skipped. Sign-in and other sensitive limits use a stricter limit in memory |
| Payments or a provider | "Payment is not available now". Other work continues |
| Object storage or ClamAV | Uploads are refused with a clear message. Unscanned files are never accepted |
| PostgreSQL | The system is unavailable. Nothing is accepted that cannot be saved |

## 15. Configuration

Settings come from environment variables, checked at start-up. Each service has an `.env.example` with names and no values.

| Service | Settings |
| --- | --- |
| All | Environment name, log level, telemetry address |
| Core | Listening address, database, NATS, Redis, storage, ClamAV, public address, two-factor encryption key, real-time signing key, Google and Microsoft sign-in, email, payments address and token |
| Intelligence | Database, NATS, AI file areas, AI provider keys, approved providers, model preferences, limits |
| Payments | Two listening addresses, database, NATS, its own storage account, ClamAV, service token, provider keys and webhook secrets |
| Real-time | Listening address, NATS, public key for tokens |
| Web app | Core address for server-side use. Nothing secret |

- Test and live keys are never used in the same environment. A service refuses to start in development with a live payment key.
- Tenant settings, such as budgets and excluded providers, are data in the database and not environment variables.

## 16. Observability

- Every request gets a request ID and a correlation ID. The correlation ID follows the work through the queue and into every service.
- Logs are structured, with service, tenant ID, correlation ID and duration.
- OpenTelemetry carries traces and metrics. Sentry collects errors, with personal and payment data removed first.
- **Dashboards and alerts:** errors, response times, queue and outbox backlog, failed jobs, late timers, provider health, and AI cost per tenant. An alert arrives within 5 minutes.
- On a laptop, logs are enough. Dashboards are needed from staging onwards.

## 17. Testing

| Level | Covers | When |
| --- | --- | --- |
| Unit | Domain rules, conditions, Blueprint validation, splitting and labelling | Every pull request |
| Engine | Every step type, joins, loops, timers, restarts, two people acting at once | Every pull request |
| Integration | Each service with real PostgreSQL and NATS | Pull requests that touch it, and every merge |
| Contract | Generated code is current. Samples validate in all languages | Every pull request |
| Security | Cross-tenant access, payment isolation, prompt injection | Every pull request |
| Web | Components with all states, accessibility, main journeys | Components on pull requests, journeys before deployment |
| AI quality | Drafts compared with hand-made Blueprints, with cost | Before changing a model or prompt |
| Load and recovery | 50 tenants, 2,000 users, 1 million events a month, restore in 4 hours | On staging before release |

- Domain and engine code has at least 80% line coverage.
- Builds use fake AI, payment and email providers. Tests with real test keys run on demand.
- Time comes from a clock that tests can control.

## 18. Environments and deployment

| Environment | Where | Data | Keys |
| --- | --- | --- | --- |
| Development | Laptop, Docker Compose, with SeaweedFS for files | Test or anonymised | Test keys in `.env` |
| Staging | Cloud | Test and rehearsal | Test keys in a secrets manager |
| Production | Same cloud provider | Real tenant data | Live keys in a secrets manager |

**Pipeline**

1. A pull request runs formatting, types, tests, contract check, secret scan and dependency scan.
2. A merge to `main` runs integration tests, builds and scans images, and deploys to staging.
3. A person releases the same images to production after checks on staging.
4. Database migrations run first, as a separate step with the migration user.

- A release must work with the previous database version, so it can be rolled back. Removing a column takes two releases.
- Providers cannot send webhooks to a laptop. Development uses recorded webhooks and the scheduled status check.
- **What the cloud must offer** (provider still open, D25): private networks, managed PostgreSQL with pgvector, S3-compatible storage, a secrets manager, a container service, and backups in a second region.
- Backups run daily and are kept for 30 days. A restore is tested every month.

## 19. Folder structure

```text
swift-lab/
  apps/web/
    src/app/              (auth), app, studio, portal, admin
    src/features/         one folder per feature
    src/lib/              api-client, realtime, theme
    src/generated/        from contracts
    messages/             interface text
    tests/e2e/
  services/core/
    cmd/api/              start-up
    cmd/operator/         recorded commands for Swift Lab operators
    internal/modules/     one folder per module, with handlers, services, domain, repositories
    internal/ports/       interfaces to the outside
    internal/adapters/    postgres, nats, storage, email, payments, scanner
    internal/platform/    start-up settings, logs and request IDs, connections
    internal/generated/   from contracts
    migrations/  queries/
  services/payments/
    cmd/api/
    internal/             handlers, services, domain, repositories, providers, platform, generated
    migrations/  queries/
  services/intelligence/
    src/swift_lab_intelligence/
                          intake, gateway, agents, analytics, generated
    migrations/  tests/
  services/realtime/
    src/  tests/
  contracts/
    openapi/  json-schema/  samples/
    targets.json          which service gets which contract
    generator/            the container with the pinned generators
    scripts/              generate and check
  tests/fixtures/sops/    synthetic SOPs, each with its hand-made Blueprint
  deploy/                 Compose files, database and NATS set-up, cloud configuration
  docs/
```

This follows the existing repository. The web app uses `src/`, where the Frontend SRS shows the same folders without it.

## 20. MVP and later scaling

| Area | MVP | Later, when measurements show a need |
| --- | --- | --- |
| Core | One container that also runs the relay and timers. Safe to run as two | More instances. Workers separated from the API |
| Intelligence | One worker with limits per tenant | More workers. Separate pools for intake and agents |
| Real-time | One instance | Several instances. Each already reads every message |
| Database | One managed instance. Events split by month | Read replica for reports. Archive for old events |
| NATS | One server with saved data. The outbox protects against loss | Three servers |
| Search | pgvector | A dedicated search service, only if pgvector is too slow |
| Modules | Inside the core | Split out a module only if it needs its own scale or team |

**Not in the MVP:** more services, Kubernetes, a service mesh, an API gateway product, customer API keys, outgoing webhooks, self-service sign-up, WhatsApp, an operator console and offline use.

## 21. Decisions

AD-1 to AD-8 come from the Backend SRS and are unchanged. The product owner approved AD-9 to AD-24 on 25 December 2026, and AD-25 on 26 December 2026.

| # | Decision | Reason |
| --- | --- | --- |
| AD-1 | A modular monolith in Go for the core | One codebase for a small team. Modules can be split later |
| AD-2 | One engine runs Blueprints stored as data | One engine to test. Publishing needs no deployment |
| AD-3 | Ports and adapters for AI, payments, storage and messaging | Providers can change without touching business rules |
| AD-4 | Events with an outbox | No event is lost between the database and the queue |
| AD-5 | Python only for intelligence work | Its libraries are strongest there |
| AD-6 | Payments in a separate service | AI and other parts cannot reach payment details |
| AD-7 | Shared contracts with generated types | Three languages stay in step |
| AD-8 | Containers everywhere | The same set-up on a laptop and in the cloud |
| AD-9 | NATS JetStream, not Redis Streams | Rights per subject support payment isolation. Redis can then stay disposable |
| AD-10 | Authentication built into the core, with the session times in section 10.1 | One less system to run. An identity server can be added later through OpenID Connect |
| AD-11 | chi in both Go services | Small, uses standard Go handlers, and is already in the repository |
| AD-12 | One public address: `/api` goes to the core, `/live` to real-time and the rest to the web app | Cookies work without cross-site rules. The laptop uses forwarding in Next.js, and the cloud uses its load balancer |
| AD-13 | Add the `intake`, `agents` and `insights` modules to the core | Each has its own data and rules, and would overload an existing module |
| AD-14 | Convert documents in a sandboxed process from the intelligence image | Meets the no-network rule without adding a service |
| AD-15 | Provider webhooks go straight to a separate entrance on payments | The core never handles provider data. The internal API stays unreachable from the internet |
| AD-16 | Services read each other's data only through published views | Allows the read access in the Backend SRS without depending on private tables |
| AD-17 | Separate database users for migrations and for running | A table's owner can switch off its protection, so the running service must not be the owner |
| AD-18 | The core alone sends browser updates, through `notify.user` | Only the core knows who may see a job or record |
| AD-19 | SeaweedFS for local files, and the cloud provider's object storage elsewhere, behind one storage port and a standard S3 client | It is maintained, and MinIO's community edition is not. No code may use features of one storage product |
| AD-20 | One bucket per area and separate storage credentials per service | A mistake or break-in at one service cannot expose files it does not need, and payment files stay away from AI |
| AD-21 | Our own SOP vs reality analysis, not pm4py | The compiled plan already lists every allowed path. pm4py's open-source version is AGPL-3.0, which can require publishing the source of software offered over a network |
| AD-22 | Only an operator creates workspaces in the MVP, by invitation, on a free `pilot` plan | Pilots are chosen, and there is no billing yet. Self-service sign-up comes later (API-2) |
| AD-23 | A separate file area for proof of payment, which only payments can use | Payment files stay with the payment data they prove (API-3) |
| AD-24 | Process owners can cancel a record. Finance must approve if money was received, and steps that cannot be undone and have not started are held meanwhile. Deadlines use the tenant's working calendar | A cancelled order would otherwise stay open for ever (API-7) |
| AD-25 | Business amounts are core data for people. Payment details never leave payments, and intelligence receives no amounts at all | People need amounts to work. AI does not (API-10) |
| AD-26 | Conditions can compare two fields, decision paths and late steps can open a case for a named role, and a record's state changes when its step starts | The hand-made Blueprint could not say that a purchase order total must equal the quote, or open a case on a mismatch, and the documents did not say when the state changes |
| AD-27 | `asyncpg` connects Python to PostgreSQL | Works with SQLAlchemy and Alembic, and its Apache-2.0 licence sets no conditions on our code. The main alternative, `psycopg`, is LGPL-3.0 |
| AD-28 | Sessions use random tokens checked in the database, not signed ones | The core reads the session on every request anyway. Ending it works at once, and there is no key to protect (API-20) |
| AD-29 | `aws-sdk-go-v2` is the S3 client in Go | Amazon's official client (Apache-2.0) works with SeaweedFS and with cloud storage. Approved on 28 December 2026 |
| AD-30 | No payouts in the MVP. Payments to suppliers are recorded by hand, in payments only and in their own table | Sending money needs stronger controls than receiving it. Money in and money out can never be added together by mistake (API-44) |

**How the technical items in `docs/PLAN.md` section 5 are settled**

| PLAN item | Answer |
| --- | --- |
| 1, generated tables | One shared records model (section 9) |
| 2, money units | Explicit unit, compiled to kobo (section 4.4) |
| 3, conditions | Structured, compiled to CEL. A field can be compared with a value or with another field (section 4.4) |
| 4, events and deletion | No personal data in events (section 8). Legal confirmation is needed before the first real pilot |
| 5, quote and payment data | Section 12 |
| 7, real-time messages | AD-18 |
| 9, message queue | AD-9 |
| 10, authentication | AD-10 |
| 11, Go HTTP library | AD-11 |

## 22. Open items

| # | Item | Proposal | Decide before |
| --- | --- | --- | --- |
| O-1 | PDF conversion tool | Test Docling and MarkItDown on about five real SOPs | Phase 5 |
| O-2 | Email provider (D26) | Compare cost, delivery in Nigeria and inbound support | Phase 18 |
| O-3 | Charting library | The smallest stable one that meets the accessibility and palette rules in `DESIGN.md` | Phase 23 |
| O-4 | OPay access (D24) and Subquadratic access (D19) | Apply early | Phases 22 and 27 |
| O-5 | Cloud provider and region (D25) | Compare against the list in section 18 | Phase 27 |

## 23. Changes needed in the current code

The repository already has a skeleton. These points differ from this document and are fixed in the phase shown.

| Item now | Change | Phase |
| --- | --- | --- |
| Compose has limited storage accounts for the core only | Add one for intelligence | 5 |
| Payments has no route to the internet | Add an outgoing route for payments only | 21 |
| Payments has no route to storage or ClamAV, and there is no payment files bucket | Add both routes, the bucket and a limited account | 21 |
