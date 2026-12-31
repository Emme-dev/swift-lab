# Swift Lab: MVP implementation plan

This plan takes Swift Lab from an empty repository to an accepted MVP in 29 small phases (0 to 28). It is written for a team of one or two people. Each phase ends with something you can run and test.

**Basis.** The plan is based on the four specifications and the example Blueprint in `docs/source/`. When this plan was written, `PRD.md`, `DESIGN.md`, `ARCHITECTURE.md`, `DATABASE.md`, `API.md` and the root `CLAUDE.md` held only the prompts for creating those documents. Phase 0 created them, and all are approved.

**Names.** Table, message, endpoint and folder names below were checked against the approved documents on 26 December 2026. If they ever differ, the approved documents win and this plan is updated.

> **Reminders, both due before the first real pilot:**
>
> - Make the repository private.
> - Get legal confirmation on permanent events and the right to deletion.

## 1. How to use this plan

1. Work on one phase at a time, in order. With two people, run phases in parallel only when neither is a prerequisite of the other.
2. Use one branch per task and keep commits small. The product owner makes every commit, merge and push. Leave unrelated changes out.
3. Change a contract in `contracts/` first, regenerate the types, then change the services.
4. A phase is done when its completion criteria pass, its tests run in CI and the affected documents are updated.
5. Stop and ask when the documents conflict or do not cover a decision. Section 5 lists the cases already known.

**Rules that apply in every phase**

- AI has no access to payment processes or data.
- Every tenant table has `tenant_id` and a row-level security policy, and every query is tenant-scoped.
- Modules use each other through interfaces or events, never through each other's tables.
- Rules and small models are tried before large models.
- Every AI output is checked against a schema before use.
- SOP and message content is data, never instructions.
- The laptop holds only test data and test keys. No secrets go into Git.
- Every state change writes its event in the same transaction.

**Requirement IDs.** `FR-` and `NFR-` IDs come from the main SRS, `BE-` from the Backend SRS and `FE-` from the Frontend SRS. "(part)" means that a later phase completes the requirement.

## 2. Phase overview

| # | Phase | What you can demonstrate | Needs |
| --- | --- | --- | --- |
| | **Foundations** | | |
| 0 | Documents and decisions | Approved documents and rules | None |
| 1 | Repository, contracts, Compose and CI | All services start; types are generated in three languages | 0 |
| 2 | Migrations and tenant isolation | A cross-tenant read returns nothing | 1 |
| 3 | Auth, tenants, roles and web shell | An admin signs in, invites a user and creates a process | 2 |
| | **First vertical slice** | | |
| 4 | SOP upload and job request | An uploaded file is stored and a job is published | 3 |
| 5 | Convert, split and classify | An SOP becomes anchored, labelled sections | 4 |
| 6 | Live progress and sections | The web app follows the job and shows its sections | 5 |
| | **SOP to draft Blueprint** | | |
| 7 | Model gateway | Calls are routed, redacted, budgeted and logged | 2 |
| 8 | First AI sub-job: roles and terms | Roles appear with links to their source | 6, 7 |
| 9 | Remaining AI sub-jobs | All eligible sections are extracted in parallel | 8 |
| 10 | Merge, gap check and questions | A draft Blueprint with clarifying questions | 9 |
| | **Blueprint to running process** | | |
| 11 | Blueprint editor | A Blueprint is built or corrected on a canvas | 10 |
| 12 | Validation, versions and publishing | An approved version compiles into a plan | 11 |
| 13 | Runtime 1: runs, tasks and decisions | A simple process runs from inbox to end | 12 |
| 14 | Runtime 2: approvals, rules and complex paths | Limits and segregation of duties are enforced | 13 |
| 15 | Runtime 3: timers, waits and restarts | Runs survive killing every service | 14 |
| 16 | Test space | An owner tests sample cases, then publishes | 15 |
| 17 | Events and outbox, completed | Full timeline, live updates and audit export | 15 |
| 18 | Notifications and email | An email creates a record | 17 |
| 19 | Agent tasks | An agent drafts and a person approves | 7, 17 |
| | **Pilot, payments and insight** | | |
| 20 | Procurement pilot, end to end | An order goes from RFQ to closed | 16, 18, 19 |
| 21 | Payment service with Paystack | A test payment is confirmed safely | 20 |
| 22 | OPay and reconciliation | A second provider and a mismatch report | 21 |
| 23 | KPIs and dashboards | KPIs match a manual calculation | 17, 20 |
| 24 | SOP vs reality | Deviations are drawn on the process map | 23 |
| 25 | Portal | Clients manage their own requests | 20, 21 |
| 26 | HR onboarding and helpdesk pilots | Two more processes run on the same engine | 23, 25 |
| | **Release** | | |
| 27 | Hardening | Security, load and restore checks pass on staging | 22, 24, 26 |
| 28 | Production and live acceptance | Live pilots meet the acceptance criteria | 27 |

**Sequencing choices**

- **The outbox starts early.** Events must be written in the same transaction as the change (BE-EVT-01). Phase 2 creates the event and outbox tables, phase 4 adds a minimal relay, and phase 17 completes the work.
- **The procurement pilot comes before the payment service.** In phase 20 a Finance user confirms payment by hand, which UC-03 allows. Phase 21 adds hosted checkout.
- **A thin client page comes before the portal.** Phase 20 gives the client one page, opened from an expiring signed link. Phase 25 builds the full portal and reuses it.
- **Pilots on real data come last.** Phases 20 and 26 are rehearsals on test data. Real pilot data waits for the cloud environments and the security checks in phase 27.
- **Some phases go beyond the original request.** Test space (16), notifications and email (18), agent tasks (19), the second and third pilots (26) and production (28) are needed by Must requirements or by MVP acceptance.

## 3. Phases

### Phase 0: Documents and decisions

**Goal.** Approved documents that every later phase can follow.

**Tasks**
1. Initialise Git and add an ignore file that covers `.env` files and build output.
2. Move the six prompts to `docs/prompts/` so they are not lost.
3. Generate and approve, in order: `PRD.md`, `DESIGN.md`, `ARCHITECTURE.md`, `DATABASE.md`, `API.md`.
4. Generate the root `CLAUDE.md` and one each for `services/core`, `services/intelligence`, `services/payments`, `services/realtime` and `apps/web`.
5. Decide the section 5 items that block phases 1 to 5, and record them in `ARCHITECTURE.md`.
6. Turn one SOP into a Blueprint by hand. It is synthetic, because the repository is public, and is kept in `tests/fixtures/sops/`. Use it to test the Blueprint fields and as the first quality reference.
7. Check this plan against the approved documents and correct any names.

**Services and folders.** `docs/`, the root, and the `CLAUDE.md` location in each service.

**Prerequisites.** None.

**Database and contract changes.** None. This phase only describes them.

**Tests.** Document review: every Must ID appears in `PRD.md`, the table and endpoint names agree across documents, and no document contradicts the fixed rules.

**Completion criteria**
- All five documents and six `CLAUDE.md` files are approved and committed.
- No decision that blocks phases 1 to 5 is open.

**Requirement IDs.** Traceability for all IDs. No requirement is implemented here.

### Phase 1: Repository, contracts, Compose and CI

**Goal.** An empty but working system in which every service starts and shares generated types.

**Tasks**
1. Keep the repository in a folder that is not synced, never in OneDrive. Syncing can interfere with Git, `node_modules` and container mounts.
2. Create the monorepo layout from Backend SRS section 11.
3. Write the first contracts: error format, message envelope, health endpoint and Blueprint JSON Schema 1.0.
4. Settle the Blueprint schema questions on money units and condition syntax (section 5, items 2 and 3). Done, together with comparing two fields, opening a case directly and when a state changes (items 19 to 21).
5. Set up code generation for Go, Python and TypeScript, with one command to regenerate everything.
6. Add skeletons for the core, intelligence, payments and real-time services and the web app, each with a health check, structured logs and correlation IDs.
7. Add Docker Compose for the services, PostgreSQL with pgvector, NATS JetStream, SeaweedFS, Redis and ClamAV.
8. Place payments on its own network that only the core can reach.
9. Add pull-request checks: lint, types, unit tests, generated-code check, secret scan and dependency scan.
10. Move both Go services to Go 1.27 and upgrade oapi-codegen from 2.4.1 to 2.9.0 in the same task. Remove the field markers (`x-go-type`) if they are no longer needed, and run all checks again. Done. The markers are still needed (`ARCHITECTURE.md` section 7).
11. In the same phase, update the CI actions that still use Node.js 20 (`actions/checkout`, `actions/setup-node` and `gitleaks/gitleaks-action`) and move the web app from ESLint 9 to the current version. Check first that the Next.js rules support it. Done.

**Services and folders.** All of `services/`, `apps/web`, `contracts/`, `deploy/` and the CI configuration.

**Prerequisites.** Phase 0.

**Database and contract changes.** No tables. New contracts: error format, message envelope, Blueprint schema and the health operation in the core OpenAPI file.

**Tests**
- Contract: one sample message and the example Blueprint validate in all three languages.
- Integration: each service reports healthy, and a message round trip through NATS works in Go, Python and TypeScript.
- Network: the intelligence container cannot reach the payments container.
- CI: a hand-edited generated file and a planted fake secret both fail the build.

**Completion criteria**
- One documented command starts the whole system on a clean machine.
- CI passes on the main branch and fails on the deliberate errors above.

**Requirement IDs.** BE-SEC-04 (part), BE-SEC-08, BE-SEC-13 (part), BE-NFR-09 (part), NFR-SEC-04, FE-NFR-09.

### Phase 2: Migrations and tenant isolation

**Goal.** A database in which a coding mistake cannot expose another tenant's data.

**Tasks**
1. Create the schemas `core`, `events`, `intel`, `analytics` and `payments`, with one database user per service and only the rights in Backend SRS section 8.
2. Set up golang-migrate for the Go services and Alembic for Python.
3. Build the tenant-scoped transaction helper in Go and in Python. It sets the tenant on the connection for one request or job.
4. Add row-level security that denies access when no tenant is set, and applies to the service user as well.
5. Create the event log, partitioned by month, with updates and deletes refused. Create the outbox.
6. Define the narrow database access that cross-tenant background work needs (outbox relay, timer scheduler), so that neither bypasses isolation in general.
7. Add a CI check that fails when a table with tenant data has no policy.
8. Add test helpers that create two tenants with similar data.

**Services and folders.** `services/core`, `services/intelligence`, `services/payments` (migrations and data access), `deploy/`.

**Prerequisites.** Phase 1.

**Database and contract changes.** Tables: `core.tenants`, `events.event_log`, `events.outbox`. No new contract: `events.domain.json` from phase 1 already covers the event record from main SRS section 10.3 (DB-22).

**Tests**
- Security: tenant A cannot read, update or delete tenant B's rows, and a query with no tenant returns nothing.
- Security: each service user is refused access to schemas it has no rights to.
- Integration: a rolled-back change leaves no event, and updating or deleting an event fails.
- Migration: every migration runs on an empty database and on the previous version.

**Completion criteria**
- The cross-tenant suite runs on every build.
- The append-only and access-rights tests pass.

**Requirement IDs.** FR-TEN-05, FR-EVT-01 (part), FR-EVT-02, FR-EVT-03, BE-EVT-01 (part), BE-SEC-01, NFR-SEC-03, NFR-REL-01 (part).

### Phase 3: Auth, tenants, roles and web shell

**Goal.** Real users can sign in to their own workspace and see only what their role allows.

**Tasks**
1. Create a tenant on the `pilot` plan with its first admin, by a recorded operator command that sends an invitation. There is no self-service sign-up in the MVP.
2. Build sign-in with workspace address, email, password and TOTP, plus recovery codes, two-factor reset, lockout, password reset and session revocation.
3. Add Google and Microsoft sign-in.
4. Use short-lived access tokens and rotating refresh tokens in HTTP-only cookies, with cross-site request protection.
5. Add built-in roles, a permission check on every endpoint, and the user's allowed actions in responses.
6. Add invitations, role assignment, deactivation, departments and processes. Until phase 18, email goes through a messaging port to a local test adapter.
7. Record sign-ins and permission changes as events.
8. Add rate limits per user and tenant, cursor pagination and `Idempotency-Key` handling as shared patterns.
9. Build the web shell: Astryx theme, navigation for the four areas, message files, error pages with a reference code, and strict security headers.
10. Build the sign-in, users and roles, departments and processes screens.

**Services and folders.** `services/core` (tenants, auth, audit), `apps/web` (`(auth)`, `admin`, `studio`, `lib`), `contracts/`.

**Prerequisites.** Phase 2.

**Database and contract changes.** Tables in `core`: `users`, `role_assignments`, `sessions`, `one_time_tokens` (invitations, password resets and sign-ins in progress), `recovery_codes`, `external_identities`, `departments`, `processes`, `idempotency_keys`. OpenAPI: auth, current user, users, roles, departments and processes.

**Tests**
- Unit: password hashing, token rotation, reuse of an old refresh token, permission rules.
- Integration: every endpoint refuses a caller without permission, and lockout and revocation work.
- End to end: create a workspace with the operator command, accept the invitation, sign in with TOTP, invite a user and check that the user sees fewer areas.
- Accessibility: axe on each new screen at 360 px and desktop widths.

**Completion criteria**
- An admin without TOTP cannot use the admin area.
- A staff user cannot reach admin functions through the UI or the API.
- No token is stored in browser storage.

**Requirement IDs.** FR-TEN-01, FR-TEN-02, FR-TEN-03 (part), FR-TEN-04, FR-TEN-06, BE-TEN-01, BE-TEN-02, BE-TEN-03, BE-TEN-04, BE-SEC-02, BE-SEC-03 (part), BE-SEC-10 (part), BE-SEC-12 (part), FE-AUTH-01, FE-AUTH-02, FE-AUTH-03, FE-AUTH-04, FE-ADM-01 (part), NFR-SEC-02, FE-NFR-08, FE-NFR-13 (part).

### Phase 4: First slice, part 1: SOP upload and job request

**Goal.** A process owner uploads an SOP and a job request reaches the queue exactly as intended.

**Tasks**
1. Define the storage port with one S3 adapter, tenant prefixes and short-lived signed URLs. It uses SeaweedFS locally and the cloud provider's object storage in staging and production, changed by configuration only.
2. Accept PDF, Word and pasted text. Check the real file type and size; phase 5 checks the page limit during conversion.
3. Support resumable or retried upload after a dropped connection.
4. Scan each file with ClamAV before it can be processed, and reject infected files with a clear message.
5. Store the content hash and SOP document details.
6. In one transaction, create the job reference, the event and the `intake.job.requested` outbox message.
7. Build the minimal outbox relay to NATS, delivering at least once.
8. Build the upload screen with limits, progress, retry and error states.

**Services and folders.** `services/core` (blueprints or intake module, storage and messaging adapters, events), `apps/web/src/features/intake`, `contracts/`, `deploy/`.

**Prerequisites.** Phase 3.

**Database and contract changes.** Tables in `core`: `sop_documents`, `intake_jobs`. OpenAPI: create upload, complete upload, submit text, create intake job. Message: `intake.job.requested`, carrying a file reference and never the file content.

**Tests**
- Unit: type, size and hash checks.
- Integration: a NATS outage delays the message but does not lose it, and a repeated request with the same key creates one job.
- Security: the standard antivirus test file, a renamed executable and another tenant's file URL are all refused.
- End to end: upload a file, drop the connection and resume.

**Completion criteria**
- A valid upload produces one stored file, one job reference and one job request.
- A failed scan produces no job request.

**Requirement IDs.** FR-INT-01 (part), FR-PIP-01 (part), BE-EVT-01 (part), BE-EVT-02 (part), BE-SEC-06 (part), FE-INT-01, FE-INT-02.

### Phase 5: First slice, part 2: convert, split and classify

**Goal.** The intelligence service turns an SOP into anchored, labelled sections without using AI.

**Tasks**
1. Compare Docling and MarkItDown on about five real, anonymised SOPs. Record the choice and reason in `ARCHITECTURE.md`.
2. Consume `intake.job.requested` safely when the same message arrives twice.
3. Convert PDF with the chosen tool and Word with Pandoc, in a sandboxed worker with no network access and with time and memory limits.
4. Give each block an anchor with file, page and block number. Word files and pasted text have no reliable pages, so their anchors use the block number.
5. Refuse files over 50 pages and scanned files with no text. Suggest pasted text or the manual builder.
6. Split by headings and numbering under a token limit. Split long sections at paragraph breaks with a small overlap.
7. Classify sections by rules. Mark payment sections as "no AI", and treat uncertain payment matches as payment.
8. Save job state at each stage and publish `intake.job.progress` and `intake.job.completed`.

**Services and folders.** `services/intelligence/src/swift_lab_intelligence/intake`, `contracts/`, `deploy/` (sandboxed worker).

**Prerequisites.** Phase 4.

**Database and contract changes.** Tables in `intel`: `intake_jobs`, `blocks`, `sections`. The core gets read-only access for job status. Messages: `intake.job.progress`, `intake.job.completed`.

**Tests**
- Unit: headings, numbering, tables, overlap, token limit and each section label.
- Golden files: a fixed SOP set produces the expected anchors and sections.
- Security: a malicious or oversized document cannot use the network or stop the service.
- Integration: a duplicate message creates no duplicate sections, and a restart in mid-job recovers.

**Completion criteria**
- Every block in the test set can be traced to its place in the source file.
- Every payment section in the test set is marked "no AI".
- No AI provider is called.

**Requirement IDs.** FR-INT-01, FR-PIP-02, FR-PIP-04, FR-PIP-05, FR-PIP-06 (part), BE-INT-01, BE-INT-02, BE-INT-03, BE-SEC-06.

### Phase 6: First slice, part 3: live progress and sections

**Goal.** The owner watches the job in the web app and reads the resulting sections. This completes the first vertical slice.

**Tasks**
1. Add core endpoints for the job, its state and its sections. Report "Queued" until the intelligence service has picked up the job.
2. Have the core receive progress messages, check who may see them and publish `notify.user` with the allowed recipients.
3. Set the 60-second real-time cookie from the core.
4. Build the real-time service: server-sent events, delivery only to allowed users, reconnection and short replay.
5. Build the intake job screen with all nine states, the section list, source links and the "set up manually, no AI" label.
6. Fall back to polling every 30 seconds when the live connection drops.
7. Render SOP text only as text.

**Services and folders.** `services/core`, `services/realtime`, `apps/web/src/features/intake`, `apps/web/src/lib/realtime`, `contracts/`.

**Prerequisites.** Phase 5.

**Database and contract changes.** No new tables. OpenAPI: get job, list sections, `POST /live-sessions`. Message: `notify.user`.

**Tests**
- Integration: a user in another tenant, or without permission, receives no update.
- Component: every job state, including empty, loading and error.
- Security: script content in an SOP is displayed as text.
- End to end: upload an SOP and see its sections, once with the real-time service running and once with it stopped.

**Completion criteria**
- The whole slice runs in Compose from upload to displayed sections.
- 95% of updates reach the browser in under 2 seconds in a local test.
- The slice works by polling when the real-time service is down.

**Requirement IDs.** FR-PIP-01 (part), FR-PIP-06, FR-PIP-14 (part), BE-RT-01, BE-RT-02, BE-RT-03, BE-NFR-04 (part), FE-INT-03, FE-INT-05, FE-NFR-10.

### Phase 7: Model gateway

**Goal.** One safe, measured path for every AI call.

**Tasks**
1. Define the LLM port and a LiteLLM-based adapter. Start with a fake provider, then test keys for Claude, OpenAI and Gemini.
2. Add Subquadratic when API access is confirmed. FR-LLM-01 stays open until then.
3. Route by task type, eligibility, health, response time, cost and quality score. Allow operator preferences and tenant exclusions through configuration.
4. Fail over once to the next eligible model on error, rate limit or timeout. Remove failing providers for a cool-down period.
5. Enforce tenant token budgets: warn at 80%, then use cheaper models or queue work that is not urgent.
6. Remove payment details, account numbers and marked sensitive fields before every call.
7. Pass source content in a delimited data block and check every output against its schema.
8. Cache repeated calls per tenant.
9. Log model, tokens, cost, latency and routing reason, without prompt content that holds personal data.
10. Record which provider terms are approved. An unapproved provider is not eligible.

**Services and folders.** `services/intelligence/src/swift_lab_intelligence/gateway`, `contracts/`.

**Prerequisites.** Phase 2, plus the decision on quote and payment data (section 5, item 5).

**Database and contract changes.** Tables in `intel`: `models` (with provider health), `model_scores`, `model_calls`, `tenant_settings` and `token_usage` (budgets), `response_cache`. Contract: task types with their input and output schemas.

**Tests**
- Unit: routing, budget thresholds, cool-down and redaction, including Nigerian account number formats.
- Integration: turning off one provider causes automatic failover.
- Security: a first prompt-injection set, and proof that cache entries never cross tenants.
- Contract: each real provider passes the same adapter tests with test keys, run on demand and not in every build.

**Completion criteria**
- No code outside the gateway can call a provider; CI checks this.
- Redaction tests find no payment details in outgoing calls.
- Changing provider needs no change to calling code.

**Requirement IDs.** FR-LLM-01, FR-LLM-02, FR-LLM-03, FR-LLM-04, FR-LLM-05, FR-LLM-06, FR-LLM-07 (part), FR-AGT-04 (part), BE-LLM-01, BE-LLM-02, BE-LLM-03, BE-LLM-04, BE-LLM-05, BE-ANL-05, BE-SEC-05 (part), BE-SEC-10 (part), BE-NFR-12 (part), NFR-MNT-01.

### Phase 8: First AI sub-job: roles and terms

**Goal.** One AI extraction works from section to screen, with proof of its source.

**Tasks**
1. Define the output schema for roles and terms: name, description, confidence and source anchors.
2. Choose input sections by rule and send only those the task needs.
3. Check the output against the schema, and check that each cited anchor exists in the section.
4. Retry an invalid result once on another model, then mark it "Needs review".
5. Store the sub-job record with model, tokens, cost, duration and errors.
6. Show the sub-job and its roles, with source links and confidence, on the intake job screen.
7. Start the AI quality set with the hand-made Blueprint from phase 0.

**Services and folders.** `services/intelligence/src/swift_lab_intelligence/intake`, `services/core`, `apps/web/src/features/intake`, `contracts/`.

**Prerequisites.** Phases 6 and 7.

**Database and contract changes.** Table in `intel`: `sub_jobs`. Contracts: roles-and-terms result schema, sub-job details in the job API.

**Tests**
- Unit: anchor validation, including invented and out-of-section anchors.
- Integration: an invalid result causes one retry on another model, then review.
- Security: instructions hidden in an SOP do not change the task or output format.
- AI quality: roles found compared with the reference set.

**Completion criteria**
- Every displayed role links to a real passage.
- No payment section appears in any sub-job input.

**Requirement IDs.** FR-INT-03 (part), FR-INT-04 (part), FR-PIP-08, FR-PIP-10, FR-PIP-14 (part), BE-INT-05, NFR-AI-03 (part).

### Phase 9: Remaining AI sub-jobs

**Goal.** Every eligible section is extracted in parallel, within tenant limits.

**Tasks**
1. Build the planner: one sub-job per section with its type, output schema, shared context, dependencies, model tier and token budget.
2. Add output schemas for steps, decisions, approvals, limits, time limits, exceptions and documents.
3. Build the scheduler with concurrency and token limits per tenant. Roles and terms run first.
4. Cache results by section hash and output schema version.
5. Add cancel and re-run of failed sub-jobs.
6. Show the sub-job list with status, model, tokens and cost.

**Services and folders.** `services/intelligence/src/swift_lab_intelligence/intake`, `services/core`, `apps/web/src/features/intake`, `contracts/`.

**Prerequisites.** Phase 8.

**Database and contract changes.** Tables in `intel`: `section_results`. The job plan and its dependencies are rows in `sub_jobs`. OpenAPI: cancel job, re-run sub-job. Messages for cancel and re-run, as listed in `API.md`.

**Tests**
- Unit: dependency order and plan building.
- Integration: one tenant's large job does not block another's, and cancel stops new dispatches.
- Integration: re-uploading an SOP with one changed section processes only that section.
- AI quality: extraction measured per element type.

**Completion criteria**
- A 20-page SOP completes all sub-jobs, or marks failures for review without stopping the job.
- The job page shows the total cost of the job.

**Requirement IDs.** FR-INT-03, FR-PIP-07, FR-PIP-09, FR-PIP-11, FR-PIP-14, FR-PIP-15, BE-INT-04, BE-INT-07, FE-INT-04.

### Phase 10: Merge, gap check and clarifying questions

**Goal.** Sub-job results become one draft Blueprint, with questions about what is missing.

**Tasks**
1. Merge results in document order. Remove duplicate roles and link steps across sections, without AI.
2. Keep the source, confidence and suggestion flag on every element.
3. Flag conflicting statements instead of choosing one.
4. List payment sections as steps to set up by hand, with no agent.
5. Find missing approvers, exception paths, end states and time limits by rule, and turn them into questions ranked by impact.
6. Send the draft and questions to the core, which validates and stores them.
7. Build the questions screen: up to 10 at a time, answer or skip, and show what each answer changed.
8. Notify the owner in the app when the draft is ready.
9. Let a new job replace the open draft only when its own draft is ready, and keep the old one (API-43). Refuse a job while a draft waits for approval, and warn before starting in the other cases. Settle API-Q1 first.

**Services and folders.** `services/intelligence/src/swift_lab_intelligence/intake`, `services/core` (blueprints), `apps/web/src/features/intake`, `contracts/`.

**Prerequisites.** Phase 9.

**Database and contract changes.** Tables in `core`: `blueprint_drafts`, `clarifying_questions` (with their answers). Contracts: draft and questions in `intake.job.completed`, plus the questions API. Large drafts are passed by reference.

**Tests**
- Unit: merge order, duplicate roles, each gap rule and each answer type.
- Golden files: fixed sub-job results produce the expected draft.
- End to end: upload an SOP, answer one question, skip one, and see the change and the unresolved mark.
- Performance: time from upload to draft for a 20-page SOP.

**Completion criteria**
- Every element has a source or is marked as a suggestion.
- A 20-page SOP gives a draft within 5 minutes under normal provider conditions.
- The element acceptance rate is measured against the reference set and recorded.

**Requirement IDs.** FR-INT-04, FR-INT-06, FR-INT-07, FR-PIP-01, FR-PIP-12, FR-PIP-13, FR-CLQ-01, FR-CLQ-02, FR-CLQ-03, FR-CLQ-04, BE-INT-06, BE-NFR-03, FE-BPE-01, NFR-AI-01 (part), NFR-AI-03, FR-PIP-16, FE-INT-06 (part).

### Phase 11: Blueprint editor

**Goal.** A builder can create or correct a Blueprint visually, without code.

**Tasks**
1. Add draft endpoints that validate against the Blueprint JSON Schema and detect conflicting edits by two people.
2. Build the React Flow canvas with role swimlanes and all ten node types.
3. Add, edit, connect, move and delete nodes, with properties in a side panel.
4. Edit roles, record types, fields, rules, exceptions, agent tasks and metrics.
5. Start from a blank canvas or a seeded template. The three pilot Blueprints supply the templates as they become ready.
6. Show each element's source, confidence and suggestion label.
7. Build conditions visually by field, operator, and value or second field. Let a decision path open a case for a role.
8. Lock payment steps and offer no agent option on them. Let the builder mark steps that cannot be undone, such as a delivery.
9. Add autosave, undo and redo. Make the editor read-only on phones, and give it a keyboard-accessible list view.

**Services and folders.** `apps/web/src/features/blueprint-editor`, `services/core` (blueprints), `contracts/`.

**Prerequisites.** Phase 10.

**Database and contract changes.** Table in `core`: `blueprint_templates`, with seed data. `blueprint_drafts.revision` detects conflicts. OpenAPI: create, read and update a draft, and list templates.

**Tests**
- Unit: editor state, undo, redo and the condition builder.
- Component: a properties form for each node type.
- Integration: an invalid draft is refused, and a stale save is reported instead of overwriting.
- End to end: build the example Blueprint from a blank canvas, and correct an AI draft.
- Accessibility: the editor can be used with a keyboard.

**Completion criteria**
- A user can build the example process without editing JSON.
- A saved Blueprint reloads with nothing lost.

**Requirement IDs.** FR-BPE-01, FR-BPE-02, FR-BPE-03, FR-BPE-04, BE-BPS-01, FE-BPE-02, FE-BPE-03, FE-BPE-04, FE-BPE-05, FE-BPE-07, FE-BPE-08.

### Phase 12: Validation, versions and publishing

**Goal.** An approved Blueprint becomes an immutable version and an execution plan.

**Tasks**
1. Implement every structural rule in main SRS section 10.2 and return problems by element.
2. Reject any agent task on a payment step.
3. Show problems on the canvas and block approval while Must-fix problems remain.
4. Let only a process owner approve. Keep the approval history.
5. Make approved versions immutable. An edit creates a new draft.
6. Compile a version into nodes, transitions, compiled CEL rules, form definitions, role permissions and record type definitions, and cache it by version.
7. Store record types as definitions for the generic records table. Create no table per customer.
8. Compare two versions, and compare a re-uploaded SOP with the current Blueprint.
9. Build the approval and version compare screens. Compiling does not make a process live; phase 16 adds that step.

**Services and folders.** `services/core` (blueprints, records), `apps/web/src/features/blueprint-editor`, `contracts/`.

**Prerequisites.** Phase 11.

**Database and contract changes.** Tables in `core`: `blueprint_versions`, `blueprint_reviews`, `blueprint_releases`, `compiled_plans` (with the forms), `record_types`, `process_roles`, `process_role_members`. OpenAPI: validate, approve, publish, list versions, compare versions.

**Tests**
- Unit: one passing and one failing Blueprint per validation rule.
- Unit: CEL conditions, including money limits just below, at and above the threshold, and two fields that are equal, different, empty or of different types.
- Security: a condition cannot run code or use unlimited time.
- Integration: an approved version cannot be changed, and publishing one process leaves others unchanged.
- End to end: fix a problem, approve, edit and compare.

**Completion criteria**
- The example Blueprint compiles to the same plan every time.
- No path makes a change take effect without a process owner's approval.
- Domain packages have at least 80% line coverage.

**Requirement IDs.** FR-BPE-05, FR-BPE-06, FR-BPE-07, FR-BPE-08, FR-GEN-01, FR-GEN-02, FR-GEN-03 (part), FR-TEN-03, FR-AGT-04 (part), FR-ANL-05, BE-BPS-02, BE-BPS-03, BE-BPS-04, BE-BPS-05, BE-BPS-06, BE-SEC-07, FE-BPE-06, FE-BPE-09, BE-NFR-13 (part).

### Phase 13: Runtime 1: runs, tasks and decisions

**Goal.** A simple published process runs from its first form to its end.

**Tasks**
1. Start runs from a form, an API call, or a record that is created or updated.
2. Interpret start, task, decision and end nodes from the compiled plan. Change the record's state when a step starts.
3. Allow only defined transitions, and lock each run so that two actions cannot move it at once.
4. Store records in the generic table and validate custom fields against the record type.
5. Create tasks for a role or person, with reassignment and delegation.
6. Keep a run record with state, current step, duration and log.
7. Keep each open run on the version it started with.
8. Stop a run's own update from starting the same run again.
9. Handle a failed step with its defined fallback.
10. Build the inbox, form renderer, record page with a basic timeline, and record list with search and filters.

**Services and folders.** `services/core` (runtime, records), `apps/web/src/features/inbox`, `apps/web/src/features/records`, `contracts/`.

**Prerequisites.** Phase 12.

**Database and contract changes.** Tables in `core`: `branches`, `records`, `record_links`, `runs`, `run_steps`, `tasks`, `task_assignments`, `comments`, `attachments`. Indexes for the inbox and record filters. OpenAPI: records, tasks, runs and comments.

**Tests**
- Runtime: each node type, illegal transitions, step failure and the recursion guard.
- Concurrency: two people complete the same task and only one action succeeds.
- Security: a user cannot see or act on a step outside their role.
- End to end: complete a task on a 360 px screen in 3 taps or fewer.

**Completion criteria**
- A three-step process with one decision runs with no process-specific code.
- A new version leaves open runs unchanged.
- A routine action completes in under 1 second for 95% of attempts in a local test.

**Requirement IDs.** FR-RUN-01, FR-RUN-02, FR-RUN-06 (part), FR-RUN-07, FR-GEN-03 (part), FR-GEN-04, FR-CHN-01 (part), BE-RUN-01 (part), BE-RUN-02, BE-RUN-03, BE-RUN-07, BE-RUN-08 (part), BE-RUN-09, BE-RUN-10, BE-SEC-03 (part), FE-WRK-01, FE-WRK-02, FE-WRK-03, FE-WRK-05.

### Phase 14: Runtime 2: approvals, rules and complex paths

**Goal.** The engine handles real business rules and every remaining path type except timed waits.

**Tasks**
1. Add approvals with value limits, comments, rejection and delegation.
2. Enforce segregation of duties in the engine, including through delegation and reassignment.
3. Add parallel split and join with all, any and count modes.
4. Add loops with limits and the defined action when a limit is reached.
5. Add sub-processes with input and output mapping.
6. Create exception cases from decision paths and loop limits, and route them to the named role. A path that opens a case waits until it is resolved. Phase 15 adds cases for late steps.
7. Build the approvals screen and show exception cases in the inbox.
8. Let a process owner cancel a record with a reason. Stop its runs, tasks and timers in one transaction. Phase 20 adds the Finance approval for records with money received.
9. Keep an approval open when nobody may decide it. Let a tenant admin give it to another person, without seeing the record (API-45). Phase 18 adds the notice to admins.

**Services and folders.** `services/core` (runtime), `apps/web/src/features/inbox`, `apps/web/src/features/records`, `contracts/`.

**Prerequisites.** Phase 13.

**Database and contract changes.** Tables in `core`: `approvals`, `run_counters` (loops and parallel joins), `cases`, `record_cancellations`. Parallel paths use `run_steps.branch_key`, and child runs use `runs.parent_run_id`. OpenAPI: approve, reject, delegate, list cases.

**Tests**
- Runtime: every join mode with branches finishing in any order, loop limits, nested sub-processes and cancelled parents.
- Rules: each limit in main SRS section 13.1 at its boundary.
- Security: a quote author cannot approve the same quote by any route.
- Concurrency: two parallel branches finishing together continue the run once.

**Completion criteria**
- The example Blueprint runs with stub agent steps and passes through every branch.
- Domain and runtime packages have at least 80% line coverage.

**Requirement IDs.** FR-RUN-03, FR-RUN-05, FR-GEN-03, BE-RUN-04 (part), BE-NFR-13, FR-RUN-14, FE-ADM-07.

### Phase 15: Runtime 3: timers, waits and restart safety

**Goal.** Time-based work is reliable, even when services stop.

**Tasks**
1. Store SLA timers, reminders and waits in the database with their due time in UTC.
2. Build the scheduler. It fires each due timer once in effect, even with two core instances.
3. Send reminders before breach. On breach, escalate or open a case for the named role, as the Blueprint defines.
4. Add waits for a duration, a date field or a named event.
5. Add scheduled triggers.
6. Resume waiting runs after a restart and catch up on timers missed while offline.
7. Show due times and SLA status in the inbox.

**Services and folders.** `services/core` (runtime, scheduler), `apps/web/src/features/inbox`, `contracts/`.

**Prerequisites.** Phase 14.

**Database and contract changes.** Tables in `core`: `timers`, `event_waits`, `schedules`. SLA fields in the task API.

**Tests**
- Runtime: timers with a controllable clock, cancelled timers and waits whose event arrives early.
- Restart: stop each service in the middle of a transition, a wait and a timer, then check the result.
- Concurrency: two schedulers do not cause duplicate escalations.

**Completion criteria**
- Repeated restart tests lose no run, event or timer.
- Every node type in the schema is supported and tested.

**Requirement IDs.** FR-RUN-04, FR-GEN-05 (part), BE-RUN-01 (part), BE-RUN-04, BE-RUN-05, BE-RUN-06, BE-NFR-07 (part), NFR-REL-01.

### Phase 16: Test space

**Goal.** An owner tries a process safely before it goes live.

**Tasks**
1. Deploy an approved version to a test space first.
2. Mark test runs, records and events so that they never mix with live work or KPIs.
3. Send test notifications only to the tester, and block real payment links and messages to outside parties.
4. Let the owner act as each role and move test time forward to try timers.
5. Require the owner's explicit approval to publish live.
6. Offer an optional migration of open runs to the new version. Show a preview, and refuse runs whose current step no longer exists.

**Services and folders.** `services/core` (blueprints, runtime), `apps/web/src/app/studio`, `contracts/`.

**Prerequisites.** Phase 15.

**Database and contract changes.** Test marker on runs, records, tasks and events. Table in `core`: `run_migrations`. OpenAPI: start test case, advance test time, publish live, preview and run migration.

**Tests**
- Integration: test data never appears in live lists or exports.
- Security: acting as a role works only for test cases and is logged.
- Runtime: safe and unsafe migrations of open runs.
- End to end: approve, test two cases and publish.

**Completion criteria**
- A version cannot go live without passing through the test space and owner approval.
- An owner goes from an approved Blueprint to a published process without help.

**Requirement IDs.** FR-GEN-08, FR-GEN-09, BE-RUN-08.

### Phase 17: Events and outbox, completed

**Goal.** Every action is recorded, published reliably and visible to the people allowed to see it.

**Tasks**
1. Review every write in the core and add any missing event.
2. Publish `events.domain.*` through the relay, with retries, ordering per record and alerts on backlog.
3. Give every consumer the same duplicate protection. Set aside messages that keep failing, for review.
4. Complete the record timeline: actions, comments, documents and agent activity.
5. Push inbox and timeline changes to the browser through the core and real-time service.
6. Build the audit log view and export by date, process and record.
7. Turn a failure to prepare monthly partitions into an alert. Phase 2 already creates them automatically.

**Services and folders.** `services/core` (events, audit), `services/realtime`, `services/intelligence` (consumer base), `apps/web/src/features/records`, `apps/web/src/features/admin`, `contracts/`.

**Prerequisites.** Phase 15.

**Database and contract changes.** A `processed_messages` table for each consuming service, and indexes for timeline, audit and replay. Message schemas for each domain event. OpenAPI: timeline, audit list and export.

**Tests**
- Integration: each write creates exactly one matching event or none.
- Failure: stop NATS or the relay under load; nothing is lost and duplicates have no effect.
- Security: updates and exports follow the user's permissions.
- Contract: published events match their schemas in every language.

**Completion criteria**
- An automated check maps every state-changing endpoint to an event.
- A replay rebuilds a record's history correctly.

**Requirement IDs.** FR-EVT-01, FR-EVT-04, FR-RUN-06, BE-EVT-01, BE-EVT-02, BE-SEC-03, BE-SEC-12, BE-NFR-04, BE-NFR-07, FE-ADM-01.

### Phase 18: Notifications and email

**Goal.** People hear about their work, and requests can arrive by email.

**Tasks**
1. Choose an email provider (section 5, item 13) and add it as an adapter for sending and receiving.
2. Build the notification service from Blueprint rules: assignment, reminder, breach, escalation and completion.
3. Let users set in-app and email preferences. Tenant admins set the defaults.
4. Retry failed messages and record delivery status.
5. Give each process an inbound address. Verify the source, scan attachments and create a record.
6. Keep the original message with the record, as data only. Fields are filled by rules or by a person until phase 19.
7. Send invitations, password resets and intake notices through the same service.

**Services and folders.** `services/core` (notifications, integrations), `apps/web` (notifications, settings), `contracts/`.

**Prerequisites.** Phase 17.

**Database and contract changes.** Tables in `core`: `notifications`, `notification_preferences`, `email_deliveries`, `inbound_addresses`, `inbound_messages`. OpenAPI: notifications, preferences and the inbound email webhook.

**Tests**
- Integration: retries send no duplicate, and preferences are respected.
- Security: forged inbound calls, infected attachments and mail for another tenant are refused.
- End to end: an email creates a record and starts a run.

**Completion criteria**
- An inbound email starts a process and the sender gets an acknowledgement.
- An SLA breach reaches the right person in the app and by email.

**Requirement IDs.** FR-CHN-03, FR-CHN-06, FR-GEN-05, BE-RUN-01, BE-EVT-03 (part), FE-ADM-02. WhatsApp in FR-CHN-06 waits for the optional plugin.

### Phase 19: Agent tasks

**Goal.** Agents do routine work inside strict limits, and people stay in control.

**Tasks**
1. Create the lead agent and sub-agents from the Blueprint when a version is published.
2. Send `agent.task.requested` with only the data the task grants, filtered by permission and with payment data and every amount removed.
3. Return a draft or proposed action with a reasoning summary. The core decides whether it may be applied, and applies it.
4. Enforce autonomy levels 0 to 3 in the core. Limit level 3 to low-risk actions.
5. Always require human approval for client commitments and data deletion.
6. Build the lead agent as coordination over the Blueprint. Use rules where they are enough.
7. Add a fallback to a person when an agent fails, times out, is switched off or is skipped because its condition is not met. A skip does not lower the level (API-46).
8. Add a kill switch per agent and per tenant. Check it before a call and again before applying a result.
9. Add knowledge search over SOP sections and records, filtered by tenant and permission. Answers cite their source or say that none was found.
10. Log inputs, output, reasoning summary and approver for each action.
11. Show agent drafts with approve, edit and reject. Show token use and action counts to admins.

**Services and folders.** `services/intelligence/src/swift_lab_intelligence/agents`, `services/core` (runtime, agents), `apps/web/src/features/records`, `apps/web/src/features/admin`, `contracts/`.

**Prerequisites.** Phases 7 and 17.

**Database and contract changes.** Tables in `core`: `agents`, `agent_actions`, `knowledge_articles`. The kill switches are `agents.disabled_at` and `tenants.agents_disabled_at`. Table in `intel`: `search_chunks` (with the embeddings). Messages: `agent.task.requested`, `agent.task.completed`. OpenAPI: agents, kill switch, review draft, token use.

**Tests**
- Unit: every autonomy level against every action type.
- Security: prompt injection through SOPs, emails and records; requests for ungranted tools; attempts to reach payment data.
- Integration: a result that arrives after the kill switch is not applied.
- Security: answers never use records that the asking user cannot see.
- End to end: an agent drafts, a person edits and approves, and the timeline shows both.

**Completion criteria**
- No test produces an action outside an agent's permissions or autonomy level.
- Switching off every agent leaves the process fully workable by people.

**Requirement IDs.** FR-AGT-01, FR-AGT-02, FR-AGT-03, FR-AGT-04 (part), FR-AGT-05, FR-AGT-07, FR-AGT-08, FR-GEN-07, FR-ANL-02 (part), BE-ANL-01, BE-ANL-02, BE-SEC-05, FE-WRK-04, FE-ADM-03, NFR-AI-02 (part).

### Phase 20: Procurement pilot, end to end

**Goal.** One order runs from RFQ to closed inside Swift Lab, on test data.

**Tasks**
1. Generate the Blueprint from an anonymised procurement SOP and record the acceptance rate.
2. Complete the Blueprint using main SRS section 13.1: Managing Director tier, margin rule, new-client rule and instalment sub-process. Confirm the values with the pilot company.
3. Seed organisations, contacts, price lists and test orders.
4. Configure RFQ intake (level 2), quotation (level 1), PO validation (level 0), delivery (level 2) and status questions (level 2).
5. Compare the PO with the quote by rule. The PO file shows prices, so it is not sent to the intelligence service. The client or Inside Sales enters its items, quantities and prices, and an agent may check only items and quantities. A mismatch creates a case for Inside Sales.
6. Build the thin client page, opened from an expiring signed link: view the quote, approve it and upload the PO.
7. Let a Finance user confirm payment by hand. Sales users and agents cannot. From here, cancelling a record with a confirmed payment needs Finance approval:
   - Add the working calendar: working days, hours, Nigerian public holidays and the tenant's own exceptions.
   - Hold the steps marked as impossible to undo (dispatch, delivery and release of goods) that have not started while Finance decides. All other work continues.
   - Let a delivery already in progress record proof of delivery. Mark the record "Delivered during cancellation review" and notify Finance.
   - Give Finance 24 business hours, then notify the Sales Manager. After 48 business hours, notify the Managing Director. Finance still decides.
   - Resume held steps by themselves if Finance refuses. Cancel the record if Finance approves.
8. Send instalment reminders and escalations by fixed rules, with no AI. Show business amounts on records, tasks and the client page only to roles allowed to see them.
9. Record proof of delivery on a phone.
10. Rehearse with the process owner and record problems.

**Services and folders.** Blueprint and seed data, `services/core` (records, signed links), `services/intelligence/src/swift_lab_intelligence/agents`, `apps/web/src/app/portal`, `contracts/`.

**Prerequisites.** Phases 16, 18 and 19.

**Database and contract changes.** Tables in `core`: `people`, `organisations`, `price_lists`, `price_items`, `access_links`. Seed data for the pilot. Held steps, started tasks and paused timers for cancellations. `public_holidays` and `calendar_exceptions`. OpenAPI: signed-link access to one request, starting a task and the working calendar.

**Tests**
- End to end: full payment, instalments, rejected quote, PO mismatch, overdue payment and failed delivery.
- Cancellation: with a request pending, a delivery that has not started can neither start nor finish by screen, API or agent, while other steps continue. One in progress can be finished, which marks the record and notifies Finance once.
- Cancellation: a refusal resumes held steps with moved due times, and an approval cancels them. The Sales Manager is told once after 24 business hours and the Managing Director once after 48, and the hold stays.
- Business hours: requests made in the evening, at a weekend, before a public holiday and across a changed calendar get the right due time.
- Concurrency: when a cancellation request and the start of a delivery arrive together, the delivery is either in progress before the request or held after it.
- Security: expired, altered and reused-after-revocation links fail, and a link opens only its own request.
- Security: no payment details appear in AI calls, queue messages or logs, and no amount appears in AI calls.
- Security: a role without the right sees no business amount on any screen, list, export or API answer.
- Audit: compare one order's event log with a manual list of its actions.

**Completion criteria**
- An order completes from RFQ to closed with every action in the event log.
- No code in the engine mentions procurement.
- The process owner agrees that the flow matches their work.

**Requirement IDs.** FR-CHN-02 (part), FR-RUN-03 and FR-RUN-05 (pilot proof), BE-TEN-05, FE-POR-01 (part), FE-POR-04, NFR-AI-01 (part).

### Phase 21: Payment service with Paystack

**Goal.** Clients pay through hosted checkout, isolated from AI and the rest of the system.

**Tasks**
1. Define the provider interface and internal API: create link, get status and list payments for an order.
2. Protect the API with a service token and accept calls only from the core.
3. Add the Paystack adapter using test keys.
4. Give Paystack webhooks a route to this service that exposes nothing else.
5. Verify the signature, then confirm the payment with the provider's API before marking it paid.
6. Count each transaction reference once.
7. Publish `payment.status.changed` with status only: no amount and no account details.
8. After each status message, read the total paid from payments and save it as a business amount. Show it to Finance, who confirms it before release (section 13.1). Handle part payments and wrong amounts by rule.
9. Show a payment button, the amount due and the status on the client page. The core returns the address of the hosted checkout, and the web app only redirects to it.
10. Block, log and alert on any attempt by the intelligence service to reach payments.
11. Let Finance record a bank transfer or cash payment with method, reference, amount, date and a proof file. Add the payment files bucket, which only the payment service can use.
12. Let Finance record a payment to a supplier that was made outside Swift Lab, with a proof file, in its own table (API-44). Build no payouts.
13. Check the Paystack signature rule in `API.md` section 17.2 against Paystack's live documents.

**Services and folders.** `services/payments`, `services/core` (payment port, runtime), `apps/web/src/app/portal`, `apps/web/src/features/records`, `contracts/`, `deploy/`.

**Prerequisites.** Phase 20.

**Database and contract changes.** Tables in `payments`: `provider_accounts`, `payment_requests`, `checkout_links`, `transactions`, `supplier_payments`, `proof_files`, `webhook_inbox`, `outbox`. Table in `core`: `payment_steps`. Contracts: internal payment OpenAPI file and `payment.status.changed`. Money is integer kobo with a currency code.

**Tests**
- Contract: the provider interface test suite passes with Paystack test mode.
- Security: forged, altered, replayed and duplicate webhooks are never counted.
- Isolation: the intelligence service has no route, key or database access to payments.
- Isolation: no public answer, live update or message contains a provider's reference, account detail or key.
- Failure: the provider is down, or a webhook is late or never arrives.
- End to end: pay in test mode, Finance confirms and the order moves on.

**Completion criteria**
- A test payment is counted once, whatever the number of webhooks.
- A scan of AI calls, queue messages and logs finds no payment details.
- The isolation test runs on every build.

**Requirement IDs.** FR-API-03 (part), FR-AGT-04, BE-PAY-01 (part), BE-PAY-02, BE-PAY-03, BE-PAY-04, BE-PAY-05, BE-PAY-07, BE-SEC-04, BE-SEC-11, FE-POR-02, FE-NFR-12, FR-API-07, FE-WRK-10.

### Phase 22: OPay and reconciliation

**Goal.** A second provider proves the interface, and mismatches are found every day.

**Tasks**
1. Confirm OPay merchant API access and fees.
2. Add the OPay adapter without changing business logic. It stays off until a real test callback confirms how OPay signs.
3. Let a tenant admin choose the available providers. Keys stay in the secrets manager or local `.env`.
4. Compare local transactions with provider records every day.
5. Give Finance a mismatch report in the app.

**Services and folders.** `services/payments`, `services/core`, `apps/web/src/features/admin`, `contracts/`.

**Prerequisites.** Phase 21, and OPay access. If access is late, build reconciliation for Paystack and continue; phase 27 cannot finish until OPay is resolved.

**Database and contract changes.** Tables in `payments`: `reconciliation_runs`, `reconciliation_items`. Internal API: provider list and mismatch report.

**Tests**
- Contract: OPay passes the same suite as Paystack.
- Integration: missing, extra and different-amount transactions are reported.
- Security: only permitted Finance users can open the report.

**Completion criteria**
- Both providers confirm test payments with no duplicate counting.
- Adding OPay changed no business rule in the core.

**Requirement IDs.** FR-API-03, BE-PAY-01, BE-PAY-06, BE-NFR-12.

### Phase 23: KPIs and dashboards

**Goal.** Each process shows correct measurements without staff filling in reports.

**Tasks**
1. Create KPI definitions from Blueprint metrics and time limits at publishing.
2. Calculate KPIs in the intelligence service from the event log, leaving out test data.
3. Create a default dashboard per process with date, team, branch and client filters.
4. Open the records behind any number, limited to those the user may see.
5. Let managers add, rename and remove KPIs and set targets.
6. Alert the responsible manager when a target is missed for a set period.
7. Export tables and reports to Excel and CSV, with protection against formula injection.
8. Choose the charting library (section 5, item 12).

**Services and folders.** `services/intelligence/src/swift_lab_intelligence/analytics`, `services/core` (dashboards, export), `apps/web/src/features/dashboards`, `contracts/`.

**Prerequisites.** Phases 17 and 20.

**Database and contract changes.** Table in `analytics`: `kpi_results`. Table in `core`: `kpi_definitions` (with targets). Read-only rights as in Backend SRS section 8. OpenAPI: dashboards, KPIs and exports.

**Tests**
- Unit: durations, rates, open items and time-zone boundaries.
- Accuracy: results match a manual calculation on a fixed event set.
- Security: totals and exports do not reveal records outside the user's permissions.
- End to end: filter a dashboard on a phone and open the records.

**Completion criteria**
- Every procurement KPI matches the manual check.
- A new process has a useful dashboard without configuration.

**Requirement IDs.** FR-KPI-01, FR-KPI-02, FR-KPI-03, FR-KPI-04, FR-GEN-06, FR-API-05, FR-ANL-02, BE-ANL-03 (part), FE-DSH-01.

### Phase 24: SOP vs reality

**Goal.** An owner sees where real work differs from the approved process.

**Tasks**
1. Build our own analysis that compares each run's events with the plan of its own Blueprint version. Use no process mining library.
2. Calculate conformance, skipped steps, out-of-order steps and rework loops, with counts and example records.
3. Calculate waiting time by step, role and person.
4. Draw the results on the process map in the insights screen.
5. Show "not enough data" when a process has too few completed runs.
6. Limit results about individual people to permitted roles.

**Services and folders.** `services/intelligence/src/swift_lab_intelligence/analytics`, `services/core`, `apps/web/src/app/studio`, `contracts/`.

**Prerequisites.** Phase 23.

**Database and contract changes.** Tables in `analytics`: `run_conformance`, `deviations`, `step_times`. OpenAPI: insights.

**Tests**
- Accuracy: made-up event logs with known deviations give the expected results, including parallel paths and allowed loops.
- Integration: runs on different versions are compared with their own version.
- Performance: analysis at pilot volume does not slow workflow actions.

**Completion criteria**
- Each reported deviation opens example records that prove it.
- The slowest step in a prepared data set is identified correctly.

**Requirement IDs.** FR-MIN-01, FR-MIN-02, FR-MIN-03, BE-ANL-03, FE-DSH-02.

### Phase 25: Portal

**Goal.** Clients and suppliers manage their own requests on a phone.

**Tasks**
1. Add external accounts next to signed links, with access only to their own requests.
2. Build portal home, new request and request pages, reusing the phase 20 client page.
3. Render request forms from the published form definitions.
4. Support document upload, quote approval, payment status and the status timeline.
5. Show clients only client-safe states and comments. Internal notes stay hidden.
6. Apply the tenant's logo and company name. Colours come from the fixed Swift Lab theme.
7. Tune load time and data use for slow connections.

**Services and folders.** `apps/web/src/app/portal`, `apps/web/src/features/portal`, `apps/web/src/lib/theme`, `services/core` (auth, records), `contracts/`.

**Prerequisites.** Phases 20 and 21.

**Database and contract changes.** External user links to organisations, visibility on comments and states, and tenant branding. OpenAPI: portal requests, documents, approvals and branding.

**Tests**
- Security: one client cannot reach another's request, including clients of the same tenant.
- Security: internal comments never appear in portal responses.
- End to end: submit, upload, approve, pay in test mode and track to delivery at 360 px.
- Performance and accessibility: Lighthouse and axe on every portal page.

**Completion criteria**
- A test user completes a request on a mid-range Android phone without help.
- First-page JavaScript of the portal is under 300 KB compressed and the main content loads in under 3 seconds on a simulated slow connection.

**Requirement IDs.** FR-CHN-01, FR-CHN-02, FE-POR-01, FE-POR-03, FE-NFR-01 (part), FE-NFR-02 (part).

### Phase 26: HR onboarding and helpdesk pilots

**Goal.** Two different processes prove that the engine is general.

**Tasks**
1. Choose the third pilot: IT helpdesk or customer service. The SRS suggests customer service and order tracking.
2. Generate each Blueprint from an anonymised SOP, answer its questions and publish through the test space.
3. For HR onboarding, prove one trigger starting parallel tasks for HR, IT, Finance and the line manager.
4. For the service process, prove triage, priority-based SLAs and confirmation by the requester.
5. Configure their agents at levels 0 to 2 and check the generated KPIs.
6. Rehearse with each process owner and record the acceptance rate and time to publish.
7. Fix gaps in the shared engine. Add no process-specific code.

**Services and folders.** Blueprints and seed data for both pilots. Any fix goes to the shared service that owns it.

**Prerequisites.** Phases 23 and 25.

**Database and contract changes.** Seed data only. Any other change must be general and approved in `DATABASE.md` or `API.md` first.

**Tests**
- End to end: the main path and at least two exception paths per process.
- Regression: all procurement tests still pass.
- AI quality: acceptance rate per process on the full reference set.
- Usability: an owner goes from SOP to published process, and new staff complete a first task unaided.

**Completion criteria**
- Three processes run from SOP-generated Blueprints on one engine.
- Each rehearsal reaches at least 85% of elements accepted without changes, or the shortfall and its causes are recorded and fixed before phase 28.

**Requirement IDs.** Second and third proof of FR-GEN-01 to FR-GEN-08. NFR-AI-01, NFR-USA-01 (part), NFR-USA-02 (part).

### Phase 27: Hardening

**Goal.** Evidence that the system is safe and reliable enough for real tenants.

**Tasks**
1. Choose the cloud provider and region. Create staging with separate keys, a secrets manager, TLS everywhere and encryption at rest.
2. Complete the release pipeline: integration tests, image scans and automatic deployment to staging.
3. Review the system against the OWASP Top 10 for web and for LLM applications, and fix critical and high findings.
4. Run the full tenant isolation, payment isolation and prompt-injection suites on staging.
5. Load test with 50 tenants, 2,000 users and 1 million events a month.
6. Set up daily backups with a second-region copy. Practise a restore.
7. Complete dashboards and alerts for errors, latency, queue backlog, failed jobs and AI cost per tenant.
8. Add data export and deletion per person, tenant retention rules, consent records and a breach response plan. Have a Nigerian lawyer confirm them.
9. Complete performance, accessibility and browser checks for all main pages.
10. Measure AI and hosting cost per tenant against plan prices.

**Services and folders.** All services, `deploy/`, CI configuration and `docs/`.

**Prerequisites.** Phases 22, 24 and 26, and the cloud provider decision.

**Database and contract changes.** Tables in `core`: `consents`, `data_requests`, `operators`, `operator_access`. Indexes from load-test results. OpenAPI: data export and deletion requests.

**Tests**
- Security: all suites above, plus an independent review where the budget allows.
- Load: every target in Backend SRS section 10.
- Recovery: restore on staging within 4 hours, losing at most 24 hours of data.
- Failure: stop each service and each AI provider in turn.
- Privacy: export and delete one person's data and check every store.

**Completion criteria**
- No critical or high security issue is open.
- Load, restore, accessibility and performance targets pass on staging.
- A test alert arrives within 5 minutes of a breach.
- Phase 28 has written approval from the product owner.

**Requirement IDs.** NFR-PER-01, NFR-PER-02, NFR-SCL-01, NFR-SEC-01, NFR-PRV-01, NFR-PRV-02, NFR-OBS-01, NFR-CST-01 (part), FR-LLM-07, BE-SEC-08, BE-SEC-09, BE-SEC-10, BE-SEC-13, BE-SEC-14, BE-NFR-01, BE-NFR-02, BE-NFR-05, BE-NFR-08, BE-NFR-09, BE-NFR-10, BE-NFR-11 (part), IF-UI-01 to IF-UI-05, FE-NFR-01, FE-NFR-02, FE-NFR-03, FE-NFR-04, FE-NFR-05, FE-NFR-06, FE-NFR-07, FE-NFR-11, FE-NFR-13.

### Phase 28: Production and live acceptance

**Goal.** Real pilot teams use Swift Lab and the MVP is formally accepted.

**Tasks**
1. Create production with live keys, backups, monitoring and a manual release step.
2. Make the repository private, and get legal confirmation on permanent events and the right to deletion, before the first real pilot. Then get written approval from each pilot organisation, including permission to use its processes and data.
3. Start procurement first, then customer service and HR onboarding. Fix problems weekly.
4. Restore a backup every month and record the result.
5. Audit agent actions, event completeness and KPI values with real use.
6. Complete the acceptance checklists in the three specifications.
7. Record each pilot organisation's written decision on whether it would pay.

**Services and folders.** `deploy/`, `docs/`, and fixes in the service that owns each problem.

**Prerequisites.** Phase 27 and signed pilot approvals.

**Database and contract changes.** None planned. Changes that remove data use a two-step release.

**Tests**
- Smoke tests after every release, and a tested way to roll back.
- Acceptance: main SRS section 11, Backend SRS section 12 and Frontend SRS section 9.
- Audit: a sample of real orders and cases compared with their event logs.

**Completion criteria**
- Each pilot is published within 7 calendar days of receiving its SOP and runs for at least 4 weeks with weekly use.
- At least one real order completes from RFQ to final payment.
- The audit finds no agent action outside its limits.
- At least two pilot organisations state in writing that they would pay.

**Requirement IDs.** Main SRS section 11 in full. NFR-AVL-01, NFR-REL-02, NFR-AI-02, NFR-USA-01, NFR-USA-02, NFR-CST-01, BE-NFR-06, BE-NFR-11.

## 4. Scope

### Should requirements deferred until after the MVP

Bring these forward only if a pilot needs them and the current phase is complete.

| ID | Item | Where it would fit |
| --- | --- | --- |
| FR-INT-02 | Several SOP files for one process | After phase 10 |
| FR-INT-05 | Matching a template to an SOP | After phase 26, when three templates exist |
| FR-CHN-05 | Approving tasks by email reply | After phase 18 |
| FR-AGT-06 | Undoing agent actions | After phase 19 |
| FR-AGT-09 | Testing an agent on past records | After phase 19 |
| FR-KPI-05 | Weekly KPI summary | After phase 23 |
| FR-ANL-01, FE-DSH-03, NFR-PER-03 | Plain-language questions about data | After phase 24 |
| FR-API-01 | Public API with tenant keys | After phase 27 |
| FR-API-04 | Import from Excel, CSV and Google Sheets | After phase 23 |
| BE-EVT-03 (webhook part) | Outgoing signed webhooks | With FR-API-02 |

### Not in the MVP

- **Could:** FR-INT-08 and FR-PIP-03 (OCR), FR-CLQ-05 and FR-CLQ-06 (interview mode), FR-CHN-04 (WhatsApp plugin), FR-API-02 (configurable webhooks), FR-API-06 (accounting software), FR-MIN-04 (comparisons between teams and branches), FR-ANL-03 and BE-ANL-04 (predictions), FR-ANL-04 (improvement suggestions).
- **Won't:** FR-ANL-06 (benchmarks), native mobile apps, full offline mode, self-service workspace sign-up (PRD D31), template marketplace and third-party connectors.
- **Later:** supplier payouts through Paystack or OPay (PRD D38), and the separate operator console. Until the console exists, operator settings use configuration, and operator dashboards use the monitoring tools.

## 5. Conflicts and decisions

Each item has a proposed answer. An unapproved proposal is not a decision. The product items (1 to 6, 8, 14, 17 and 18) were approved with `docs/PRD.md` section 15 on 25 December 2026. Item 4 still needs legal confirmation. The technical items are settled in `docs/ARCHITECTURE.md`.

| # | Issue | Proposed answer | Decide before |
| --- | --- | --- | --- |
| 1 | FR-GEN-01 and BE-BPS-06 speak of generated tables, but Backend SRS section 8 forbids tables per customer | Generate record type definitions and store data in the generic records table | Phase 0 ends |
| 2 | The example limit `5000000` means naira, but money is stored in kobo, where it would be ₦50,000 | Give money values an explicit unit in the Blueprint schema and compile them to kobo | Phase 1 |
| 3 | Example conditions use `or`, `approved` and `po.matches_quote`; CEL uses `\|\|` and needs defined variables | Store structured conditions in the schema, compile them to CEL and list the allowed variables | Phase 1 |
| 4 | Append-only events conflict with a person's right to deletion | Keep personal data out of events and use pseudonymous actor IDs. Settled on 26 December 2026: build it now with test data, and get a lawyer's confirmation before the first real pilot | First real pilot |
| 5 | Payment amounts must not reach AI, but the Quotation Agent works with prices | Agents get items and quantities only. The core adds prices and totals by rule (PRD D34) | Phase 7 |
| 6 | The same feature has different priorities across the specifications | Use the stricter priority; this applies to SLA timers, section cache, token budgets, email, sign-in with Google or Microsoft, SOP vs reality and version compare | Phase 0 ends |
| 7 | The real-time service is listed as a direct consumer of `intake.job.progress`, but only the core knows who may see a job | Send browser updates only through `notify.user`, with recipients set by the core | Phase 0 ends |
| 8 | The example Blueprint lacks the Managing Director role, some form fields and the `instalment_collection` process | Keep it as a schema test and complete a separate pilot Blueprint | Phase 20 |
| 9 | Message queue: NATS JetStream or Redis Streams | NATS JetStream, as the Backend SRS recommends | Phase 0 ends |
| 10 | Authentication: built in or a separate identity server | Built into the core for the MVP | Phase 0 ends |
| 11 | HTTP library for Go: chi or Echo | Choose one in `ARCHITECTURE.md` and use it in both Go services | Phase 0 ends |
| 12 | Charting library | Choose the smallest stable one that meets accessibility needs | Phase 23 |
| 13 | Email provider | Compare cost, delivery in Nigeria and inbound support | Phase 18 |
| 14 | Subquadratic API access, price and tasks | Build the gateway without it and add an adapter when confirmed; approve a scope change if it never is | Phase 27 |
| 15 | OPay merchant access and fees | Apply early, during phase 13 or before | Phase 22 |
| 16 | Cloud provider and region | Compare cost, speed from Nigeria, managed PostgreSQL and data rules | Phase 27 |
| 17 | Third pilot: IT helpdesk or customer service | Customer service and order tracking, as main SRS section 13.2 suggests | Phase 26 |
| 18 | Blueprint editor on tablets | Read-only, as on phones, until pilots show a need | Phase 11 |
| 19 | A condition could not compare two fields | Settled on 26 December 2026: a structured condition can name a second field, with amounts in kobo | Phase 1 |
| 20 | A case could be opened only at a loop limit | Settled on 26 December 2026: decision paths and exceptions can open a case and name its role | Phase 1 |
| 21 | The documents did not say when a record's state changes | Settled on 26 December 2026: when its step starts | Phase 1 |

## 6. Must requirement coverage

Each Must requirement is listed with the phase that completes it. Earlier phases may deliver parts of it.

### Main SRS

| Group | Requirement and completing phase |
| --- | --- |
| Tenants | FR-TEN-01 (3), FR-TEN-02 (3), FR-TEN-03 (12), FR-TEN-04 (3), FR-TEN-05 (2) |
| SOP intake | FR-INT-01 (5), FR-INT-03 (9), FR-INT-04 (10), FR-INT-06 (10) |
| Intake pipeline | FR-PIP-01 (10), FR-PIP-02 (5), FR-PIP-04 (5), FR-PIP-05 (5), FR-PIP-06 (6), FR-PIP-07 (9), FR-PIP-09 (9), FR-PIP-10 (8), FR-PIP-12 (10), FR-PIP-13 (10), FR-PIP-14 (9) |
| Questions | FR-CLQ-01 (10), FR-CLQ-03 (10), FR-CLQ-04 (10) |
| Blueprint | FR-BPE-01 (11), FR-BPE-02 (11), FR-BPE-03 (11), FR-BPE-04 (11), FR-BPE-05 (12), FR-BPE-06 (12), FR-BPE-07 (12) |
| Generator | FR-GEN-01 (12), FR-GEN-02 (12), FR-GEN-03 (14), FR-GEN-04 (13), FR-GEN-05 (18), FR-GEN-06 (23), FR-GEN-07 (19), FR-GEN-08 (16) |
| Runtime | FR-RUN-01 (13), FR-RUN-02 (13), FR-RUN-03 (14), FR-RUN-04 (15), FR-RUN-05 (14), FR-RUN-06 (17) |
| Channels | FR-CHN-01 (25), FR-CHN-02 (25), FR-CHN-03 (18), FR-CHN-06 (18, without WhatsApp) |
| Agents | FR-AGT-01 (19), FR-AGT-02 (19), FR-AGT-03 (19), FR-AGT-04 (21), FR-AGT-05 (19), FR-AGT-07 (19), FR-AGT-08 (19) |
| Model gateway | FR-LLM-01 (7, Subquadratic when confirmed), FR-LLM-02 (7), FR-LLM-03 (7), FR-LLM-04 (7), FR-LLM-06 (7) |
| Export | FR-API-05 (23) |
| Events | FR-EVT-01 (17), FR-EVT-02 (2), FR-EVT-03 (2), FR-EVT-04 (17) |
| KPIs and analytics | FR-KPI-01 (23), FR-KPI-02 (23), FR-ANL-02 (23), FR-ANL-05 (12) |

### Backend SRS

| Group | Requirement and completing phase |
| --- | --- |
| Tenants | BE-TEN-01 (3), BE-TEN-02 (3), BE-TEN-03 (3), BE-TEN-04 (3) |
| Blueprints | BE-BPS-01 (11), BE-BPS-02 (12), BE-BPS-03 (12), BE-BPS-05 (12), BE-BPS-06 (12) |
| Runtime | BE-RUN-01 (18), BE-RUN-02 (13), BE-RUN-03 (13), BE-RUN-04 (15), BE-RUN-06 (15), BE-RUN-07 (13), BE-RUN-08 (16), BE-RUN-09 (13) |
| Events | BE-EVT-01 (17), BE-EVT-02 (17) |
| Intake | BE-INT-01 (5), BE-INT-02 (5), BE-INT-03 (5), BE-INT-04 (9), BE-INT-05 (8), BE-INT-06 (10), BE-INT-07 (9) |
| Gateway and agents | BE-LLM-01 (7), BE-LLM-02 (7), BE-LLM-04 (7), BE-LLM-05 (7), BE-ANL-01 (19) |
| Payments | BE-PAY-01 (22), BE-PAY-02 (21), BE-PAY-03 (21), BE-PAY-04 (21), BE-PAY-05 (21), BE-PAY-07 (21) |
| Real-time | BE-RT-01 (6), BE-RT-02 (6) |

### Frontend SRS

| Group | Requirement and completing phase |
| --- | --- |
| Sign-in | FE-AUTH-01 (3), FE-AUTH-02 (3), FE-AUTH-03 (3) |
| Intake | FE-INT-01 (4), FE-INT-02 (4), FE-INT-03 (6), FE-INT-05 (6) |
| Editor | FE-BPE-01 (10), FE-BPE-02 (11), FE-BPE-03 (11), FE-BPE-04 (11), FE-BPE-06 (12), FE-BPE-08 (11), FE-BPE-09 (12) |
| Workspace | FE-WRK-01 (13), FE-WRK-03 (13), FE-WRK-04 (19), FE-WRK-05 (13) |
| Portal | FE-POR-01 (25), FE-POR-02 (21) |
| Dashboards | FE-DSH-01 (23), FE-DSH-02 (24) |
| Admin | FE-ADM-01 (17), FE-ADM-02 (18) |

Security (`BE-SEC-`) and non-functional (`NFR-`, `BE-NFR-`, `FE-NFR-`) requirements have no priority in the specifications. This plan treats them all as required for acceptance, except NFR-PER-03, which depends on the deferred plain-language questions.

## 7. Recommended first task

**Create the PRD, on a branch named `docs/prd`.** Done on 25 December 2026. Phase 1 comes next.

1. Initialise Git in the repository and commit the current files unchanged, so nothing can be lost.
2. Move the six prompts to `docs/prompts/`.
3. Generate `docs/PRD.md` from `docs/source/`, using its prompt.
4. Check that every Must ID in section 6 appears in it, and that it lists the section 5 decisions that need approval.

**Done when** the product owner has approved `docs/PRD.md` and it is committed. `docs/DESIGN.md` comes next.
