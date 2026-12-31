# Swift Lab: Database

**Status:** Approved by the product owner on 25 December 2026, including decisions DB-1 to DB-8. DB-9 to DB-13 were approved with `API.md` the same day. DB-1 was changed, and DB-14 and DB-15 were added, on 26 December 2026. DB-3 was changed, and DB-17 to DB-24 were approved, on 27 December 2026. DB-25 to DB-28 were added on 28 December 2026, DB-29 on 29 December 2026, and DB-30 to DB-32 on 30 December 2026. DB-Q1 stays open until phase 21.
**Based on:** `docs/PRD.md`, `docs/ARCHITECTURE.md` and the data sections of `docs/source/`.

This document defines what Swift Lab stores, who can read it and how it is protected. Table and column names here replace the provisional names in `docs/PLAN.md`.

## Contents

1. Overview
2. Conventions
3. Schemas, users and rights
4. Tenant isolation
5. Relationships
6. Tables: core
7. Tables: events
8. Tables: intel, analytics and payments
9. Files in object storage
10. How the main things are stored
11. Copied data and why
12. Indexes
13. Sensitive data
14. Keeping and deleting data
15. Migrations
16. Seed data
17. Backup and recovery
18. Approved decisions

## 1. Overview

There is one PostgreSQL 16 database with five schemas. Each service reaches only its own schemas, plus a few read-only views.

| Schema | Owner | Holds | Tables |
| --- | --- | --- | --- |
| `core` | Core | Tenants, users, Blueprints, records, runs, tasks, agents and notifications | 59 |
| `events` | Core | Event log and outbox | 3 |
| `intel` | Intelligence | Intake jobs, model gateway and search | 13 |
| `analytics` | Intelligence | KPI and SOP vs reality results | 4 |
| `payments` | Payments | Payment requests, transactions, supplier payments, proof files and reconciliation | 10 |

Files are not stored in the database. They are in object storage (SeaweedFS on a laptop, the cloud provider's storage elsewhere), and the database keeps only their place, size and hash.

Queues and caches are not sources of truth. NATS and Redis can be emptied without losing business data.

## 2. Conventions

These rules apply to every table, so the tables below do not repeat them.

| Topic | Rule |
| --- | --- |
| Tenant | Every table has `tenant_id uuid`, unless it is marked **Platform** |
| Key | `id uuid`, created by the application as UUIDv7, so new rows sort by time |
| Primary key | `(tenant_id, id)`. Platform tables use `id`. The event log uses `(tenant_id, id, recorded_at)` (DB-18) |
| Links between tables | A foreign key always includes the tenant: `(tenant_id, record_id)`. PostgreSQL checks foreign keys without applying row-level security, so a key on the ID alone could point into another tenant |
| Links between schemas | No foreign keys. The other service's ID is stored and checked by the application |
| Times | `timestamptz`, stored in UTC. `created_at` is on every table and `updated_at` on every **Editable** table |
| Money | Whole kobo in `bigint`, in a column ending `_kobo`, with a `char(3)` currency. Never a decimal or floating point number |
| Money in custom fields | An object with whole kobo and a currency |
| Choices | `text` with a check on the allowed values. These are easier to change than database enums |
| Empty values | Columns are required unless marked "Can be empty" |
| JSON | Only for content that has its own schema, such as a Blueprint, or that varies per process. It is validated before saving |

**Kinds of table**

| Kind | The service may |
| --- | --- |
| Editable | Read, add and change rows |
| Add only | Read and add rows. Changes and deletions are refused |
| Platform | Shared by all tenants, with no tenant data. Protected by rights instead of row-level security |

The service may delete rows only from `idempotency_keys`, `process_role_members`, `role_assignments`, `recovery_codes`, `record_links`, unused `attachments` and `proof_files`, `response_cache`, `search_chunks`, `analytics` tables being recalculated, and outbox messages already published. Section 14 covers erasing a person or a tenant.

## 3. Schemas, users and rights

Each service has two database users, as AD-17 requires.

| User | Can sign in | Used for | Rights |
| --- | --- | --- | --- |
| `swiftlab_core_owner` | Yes | Core migrations | Owns `core` and `events` |
| `swiftlab_core` | Yes | Running the core | Reads and writes `core` and `events` as in section 2. Reads the `intel` and `analytics` views |
| `swiftlab_intelligence_owner` | Yes | Intelligence migrations | Owns `intel` and `analytics` |
| `swiftlab_intelligence` | Yes | Running intelligence | Reads and writes `intel` and `analytics`. Reads the `events` views |
| `swiftlab_payments_owner` | Yes | Payments migrations | Owns `payments` |
| `swiftlab_payments` | Yes | Running payments | Reads and writes `payments` only |
| `swiftlab_core_dispatch`, `swiftlab_payments_dispatch` | No | Finding waiting work across tenants (section 4.3) | Runs the listed functions. No rights on any table |
| `swiftlab_core_finder`, `swiftlab_payments_finder` | No | Owning those functions | Reads the few columns that the functions need. No service or person uses it directly |
| `swiftlab_purge` | No | Deleting a closed tenant (section 14) | Deletes one tenant's rows at a time |

- No service user is a superuser, owns a table or can bypass row-level security.
- Every user that can sign in has its own password. The database accepts no connection without one.
- Migration users are used only by the release step, never by a running service.
- Real-time and the web app have no database user.
- The core has no rights on `payments`, and payments has none on anything else.

**Views that services share**

| View | Reader | Shows |
| --- | --- | --- |
| `events.v_events` | Intelligence | Events, for KPIs and SOP vs reality. Leaves out events about payments |
| `events.v_process_plans` | Intelligence | Steps, transitions and time limits of each compiled version, so runs can be compared with their own Blueprint |
| `events.v_kpi_definitions` | Intelligence | Which KPIs to calculate, and how |
| `intel.v_job_status`, `intel.v_sections`, `intel.v_blocks`, `intel.v_sub_jobs` | Core | Job progress, sections, source passages, and cost per sub-job |
| `intel.v_ai_usage` | Core | Tokens and cost per tenant |
| `analytics.v_kpi_results`, `analytics.v_conformance`, `analytics.v_deviations`, `analytics.v_step_times` | Core | Dashboards and insights |

The views obey row-level security, because the tables' owner is also bound by it. A reader sees only the tenant it has set.

## 4. Tenant isolation

### 4.1 The policy

Every tenant table has row-level security switched on **and forced**, so it also applies to the table's owner. One policy covers reading and writing:

- A row is visible only if its `tenant_id` equals the tenant set for the current transaction.
- A row can be added or changed only if its `tenant_id` equals that tenant.
- If no tenant is set, nothing is visible and nothing can be written.

`core.tenants` uses the same policy on its `id`.

### 4.2 Setting the tenant

1. A request or job starts a transaction.
2. The service sets `app.tenant_id` for **that transaction only**, from the verified session, token or message.
3. The setting ends with the transaction, so a reused connection never carries the previous tenant.

Refresh tokens, invitations and signed links contain the tenant ID next to the secret. The service sets that tenant and then looks for the hash of the secret. A false tenant ID finds nothing.

### 4.3 Work that spans tenants

Some work must be found before the tenant is known. A small set of database functions does this. The service switches to its `dispatch` user to run them. That user has no right on any table. Each function belongs to a `finder` user and runs with its rights, which cover only the columns the function needs. They return IDs, never content.

A table that such a function reads has one extra policy, which lets the finder user read the rows it may find and nothing else. No other table has an extra policy (DB-19). No function finds accounts: sign-in starts with the workspace address, and `core.find_tenant_by_slug` returns only the ID of a workspace that is not suspended (DB-23).

| Function | Finds |
| --- | --- |
| `core.find_due_timers`, `core.find_due_schedules`, `core.find_due_emails` | Work whose time has come |
| `core.find_unused_attachments`, `payments.find_unused_proofs` | Files not used within 24 hours |
| `core.find_unused_sop_files` | Refused SOP files that are still in storage, and uploads not finished within 24 hours |
| `core.find_tenant_by_slug`, `core.find_inbound_address` | The tenant for a workspace address or an incoming email |
| `events.find_unpublished`, `payments.find_unpublished` | Outbox messages to publish |
| `payments.find_checkout_link` | The tenant for a payment reference |
| `payments.find_links_to_check` | Open links to check with the provider |

The worker then opens a transaction for that tenant, locks the row, checks that it is still waiting, and does the work. Two workers can never both take it.

### 4.4 Checks on every build

`npm run test:database` runs these checks on a new database, on every build. The lists of tables, policies, rights and functions are in `services/core/internal/databasetest`. Anything that is not on them fails the build.

- Every table is either protected by a forced policy or on the short Platform list.
- With two similar tenants, one cannot read, add, change or delete the other's rows in **any** table.
- Every service user is refused where section 3 gives it no right.
- No partition can be read directly.
- The dispatch users have no right on any table, and the finder users only the listed columns (DB-19).
- Every migration runs on an empty database and on one with rows, and undoing it restores the previous version exactly.

## 5. Relationships

These diagrams show the main links. The tables in sections 6 to 8 are complete.

**People, processes and Blueprints**

```mermaid
erDiagram
  tenants ||--o{ departments : has
  tenants ||--o{ users : has
  departments ||--o{ processes : holds
  users ||--o{ role_assignments : has
  users ||--o{ sessions : opens
  users ||--o{ recovery_codes : keeps
  processes ||--o{ process_roles : defines
  process_roles ||--o{ process_role_members : includes
  users ||--o{ process_role_members : joins
  processes ||--o{ sop_documents : receives
  sop_documents ||--o{ intake_jobs : starts
  intake_jobs ||--o{ clarifying_questions : raises
  processes ||--o{ blueprint_drafts : edits
  processes ||--o{ blueprint_versions : approves
  blueprint_versions ||--o{ compiled_plans : compiles_to
  processes ||--o{ record_types : defines
  processes ||--o{ agents : uses
  processes ||--o{ kpi_definitions : measures
```

**Records and runs**

```mermaid
erDiagram
  record_types ||--o{ records : describes
  organisations ||--o{ records : requests
  organisations ||--o{ people : employs
  records ||--o{ comments : has
  records ||--o{ attachments : has
  records ||--o{ runs : follows
  records ||--o{ record_cancellations : may_have
  compiled_plans ||--o{ runs : guides
  runs ||--o{ run_steps : visits
  runs ||--o{ run_counters : counts
  run_steps ||--o{ tasks : creates
  run_steps ||--o{ timers : sets
  run_steps ||--o{ event_waits : waits_for
  run_steps ||--o| payment_steps : may_be
  tasks ||--o{ approvals : records
  tasks ||--o{ task_assignments : moves
  runs ||--o{ cases : raises
  agents ||--o{ agent_actions : proposes
  records ||--o{ agent_actions : concerns
```

**Intake, model gateway and analytics**

```mermaid
erDiagram
  intel_intake_jobs ||--o{ blocks : converts_to
  intel_intake_jobs ||--o{ sections : splits_into
  intel_intake_jobs ||--o{ sub_jobs : plans
  sections ||--o{ sub_jobs : feeds
  sub_jobs ||--o{ model_calls : makes
  models ||--o{ model_scores : earns
  run_conformance ||--o{ deviations : proves
```

**Payments**

```mermaid
erDiagram
  payment_requests ||--o{ checkout_links : opens
  payment_requests ||--o{ transactions : receives
  checkout_links ||--o{ transactions : confirms
  proof_files ||--o| transactions : proves
  proof_files ||--o| supplier_payments : proves
  reconciliation_runs ||--o{ reconciliation_items : finds
```

## 6. Tables: core

Every table also has the standard columns in section 2. "Links to" means a foreign key.

### 6.1 Tenants and settings (module `tenants`)

**`core.tenants`** (Editable). One row per customer. Its `id` is the tenant ID, so it has no separate `tenant_id`.

| Column | Type | Notes |
| --- | --- | --- |
| `name` | text | Company name, shown in the header and portal. |
| `slug` | text | Workspace address. Unique across all tenants. Lowercase letters, digits and single hyphens between them, 3 to 40 characters. `admin`, `api`, `app`, `www`, `support`, `status` and `docs` are reserved (DB-17). |
| `industry` | text |  |
| `country` | char(2) |  |
| `plan` | text | One of `pilot`, `health_check`, `starter`, `growth`, `business`, `enterprise`. Set by the operator. `pilot` is free, has no billing and is the only plan used in the MVP. |
| `status` | text | One of `active`, `suspended`, `closing`. |
| `time_zone` | text | Default `Africa/Lagos`. |
| `data_region` | text |  |
| `logo_key` | text | Can be empty. Place of the logo in storage. |
| `working_days` | jsonb | Start and end of work for each working weekday. Default Monday to Friday, 09:00 to 17:00. |
| `default_notifications` | jsonb | Tenant defaults for the seven notification kinds that have a choice. All on at first. |
| `monthly_token_budget` | bigint | Copied to `intel` by an event. |
| `excluded_ai_providers` | text[] | Copied to `intel` by an event. |
| `agents_disabled_at` | timestamptz | Can be empty. Tenant kill switch. Set means all agents are off. |
| `agents_disabled_by` | uuid | Can be empty. Links to `users`. Who used the tenant kill switch. |
| `closes_at` | timestamptz | Can be empty. Start of the 90-day export period. |

**Unique:** `slug` across all tenants.

**`core.public_holidays`** (Platform). Public holidays per country, loaded by operators. No tenant data.

| Column | Type | Notes |
| --- | --- | --- |
| `country` | char(2) | `NG` in the MVP. |
| `holiday_on` | date |  |
| `name` | text |  |

**Unique:** `country`, `holiday_on` across all tenants.

**`core.calendar_exceptions`** (Editable). Days on which a tenant differs from its usual week or a public holiday.

| Column | Type | Notes |
| --- | --- | --- |
| `exception_on` | date |  |
| `name` | text |  |
| `is_working_day` | boolean | False closes a working day. True opens a public holiday. |

**Unique:** `exception_on` within a tenant.

**`core.departments`** (Editable). Holds processes, and serves as the "team" filter on dashboards.

| Column | Type | Notes |
| --- | --- | --- |
| `name` | text |  |
| `owner_user_id` | uuid | Can be empty. Links to `users`. |

**Unique:** `name` within a tenant.

**`core.branches`** (Editable). Locations, for the "branch" filter and manager scope.

| Column | Type | Notes |
| --- | --- | --- |
| `name` | text |  |

**Unique:** `name` within a tenant.

### 6.2 Sign-in and permissions (module `auth`)

**`core.users`** (Editable). Staff and external people with an account.

| Column | Type | Notes |
| --- | --- | --- |
| `kind` | text | One of `staff`, `external`. |
| `email` | text | Stored in lower case. Personal data. |
| `name` | text | Personal data. |
| `phone` | text | Can be empty. Personal data. |
| `password_hash` | text | Can be empty. Argon2id. Empty for Google or Microsoft only. |
| `totp_secret` | bytea | Can be empty. Encrypted by the application. |
| `totp_enabled_at` | timestamptz | Can be empty. Required before a tenant admin can use Admin. |
| `totp_last_step` | bigint | Can be empty. Time step of the last accepted code, so that a code works once. |
| `status` | text | One of `invited`, `active`, `deactivated`, `erased`. |
| `time_zone` | text | Can be empty. |
| `department_id` | uuid | Can be empty. Links to `departments`. |
| `branch_id` | uuid | Can be empty. Links to `branches`. Added with that table. |
| `organisation_id` | uuid | Can be empty. Links to `organisations`. For external users. Added with that table. |
| `failed_sign_ins` | smallint |  |
| `locked_until` | timestamptz | Can be empty. |

**Unique:** `email` within a tenant.

**`core.external_identities`** (Editable). Links a user to Google or Microsoft.

| Column | Type | Notes |
| --- | --- | --- |
| `user_id` | uuid | Links to `users`. |
| `provider` | text | One of `google`, `microsoft`. |
| `subject` | text | The provider's ID for the person. For Microsoft it starts with the ID of the organisation, because the rest is unique only inside it. |

**Unique:** `provider`, `subject` within a tenant, and `user_id`, `provider` within a tenant. Rows are added when an invitation is accepted, and never changed.

**`core.sessions`** (Editable). One row per signed-in device.

| Column | Type | Notes |
| --- | --- | --- |
| `user_id` | uuid | Links to `users`. |
| `access_hash` | bytea | Hash of the current access token. |
| `access_expires_at` | timestamptz | 10 minutes after each renewal. |
| `refresh_hash` | bytea | Hash of the current refresh token. |
| `previous_refresh_hash` | bytea | Can be empty. Use of an old token ends the session. |
| `last_seen_at` | timestamptz | For the idle limit. |
| `expires_at` | timestamptz | For the total limit. |
| `revoked_at` | timestamptz | Can be empty. |
| `user_agent` | text | Can be empty. |

**Unique:** `access_hash` within a tenant, and `refresh_hash` within a tenant.

**`core.recovery_codes`** (Editable). Ten codes for a person who has lost their phone. Deleted when two-factor sign-in is reset or set up again.

| Column | Type | Notes |
| --- | --- | --- |
| `user_id` | uuid | Links to `users`. |
| `code_hash` | bytea | SHA-256 of a code with 80 random bits. |
| `used_at` | timestamptz | Can be empty. A code works once. |

**Unique:** `code_hash` within a user.

**`core.one_time_tokens`** (Editable). Invitations, password resets, and sign-ins that wait for the second step.

| Column | Type | Notes |
| --- | --- | --- |
| `user_id` | uuid | Links to `users`. |
| `purpose` | text | One of `invitation`, `password_reset`, `sign_in_challenge`. |
| `token_hash` | bytea | SHA-256 of a random 32-byte secret. |
| `expires_at` | timestamptz | 7 days for an invitation, 1 hour for a reset, 5 minutes for a sign-in. A newer link ends the earlier ones. |
| `used_at` | timestamptz | Can be empty. |
| `created_by` | uuid | Can be empty. Links to `users`. |

**Unique:** `token_hash` within a tenant.

**`core.role_assignments`** (Editable). Built-in roles held by a user.

| Column | Type | Notes |
| --- | --- | --- |
| `user_id` | uuid | Links to `users`. |
| `role` | text | One of `tenant_admin`, `process_owner`, `builder`, `manager`, `staff`, `external`. |
| `department_id` | uuid | Can be empty. Links to `departments`. Limits a manager to a team. |
| `branch_id` | uuid | Can be empty. Links to `branches`. Limits a manager to a branch. Added with that table. |

**Unique:** `user_id`, `role`, `department_id`, `branch_id` within a tenant.

**`core.process_roles`** (Editable). Roles that come from a Blueprint, such as Finance.

| Column | Type | Notes |
| --- | --- | --- |
| `process_id` | uuid | Links to `processes`. |
| `role_key` | text | The role's ID in the Blueprint. Stays the same across versions. |
| `name` | text |  |
| `is_external` | boolean |  |
| `can_see_amounts` | boolean | From the Blueprint. Lets the role see the quote total and invoice amount, but not what is due or paid (API-30). |

**Unique:** `process_id`, `role_key` within a tenant.

**`core.process_role_members`** (Editable). Who holds each process role.

| Column | Type | Notes |
| --- | --- | --- |
| `process_role_id` | uuid | Links to `process_roles`. |
| `user_id` | uuid | Links to `users`. |

**Unique:** `process_role_id`, `user_id` within a tenant.

**`core.access_links`** (Editable). Expiring signed links that open one request.

| Column | Type | Notes |
| --- | --- | --- |
| `record_id` | uuid | Links to `records`. |
| `person_id` | uuid | Can be empty. Links to `people`. |
| `token_hash` | bytea | The link itself is never stored. |
| `expires_at` | timestamptz |  |
| `revoked_at` | timestamptz | Can be empty. |
| `last_used_at` | timestamptz | Can be empty. |

**Unique:** `token_hash` within a tenant.

**`core.idempotency_keys`** (Editable). Makes a repeated request safe. Rows last 24 hours. The next request with a key in the same tenant deletes the expired ones.

| Column | Type | Notes |
| --- | --- | --- |
| `actor_id` | uuid | User or access link. |
| `idempotency_key` | text |  |
| `request_hash` | bytea | Keyed hash, because a request can hold a password. The same key with a different request is refused. |
| `response_status` | smallint | Can be empty. Empty while the first request is running. |
| `response_body` | jsonb | Can be empty. |
| `expires_at` | timestamptz |  |

**Unique:** `actor_id`, `idempotency_key` within a tenant.

### 6.3 SOP intake (module `intake`)

**`core.sop_documents`** (Editable). An uploaded SOP file or pasted text.

| Column | Type | Notes |
| --- | --- | --- |
| `process_id` | uuid | Links to `processes`. |
| `name` | text |  |
| `storage_key` | text | Place in the SOP uploads bucket. |
| `content_type` | text |  |
| `size_bytes` | bigint |  |
| `sha256` | bytea |  |
| `scan_status` | text | One of `pending`, `clean`, `infected`, `rejected`. Only clean files can start a job. |
| `upload_id` | text | Can be empty. The upload in storage. Pasted text has none. |
| `file_deleted_at` | timestamptz | Can be empty. Only refused files are deleted. |
| `uploaded_by` | uuid | Links to `users`. |

**`core.intake_jobs`** (Editable). The core's copy of an intake job.

| Column | Type | Notes |
| --- | --- | --- |
| `process_id` | uuid | Links to `processes`. |
| `sop_document_id` | uuid | Links to `sop_documents`. |
| `state` | text | One of `queued`, `converting`, `planning`, `running`, `waiting_for_answers`, `ready_for_review`, `needs_review`, `cancelled`, `error`. |
| `progress` | jsonb | Sections done and total. |
| `draft_id` | uuid | Can be empty. Links to `blueprint_drafts`. |
| `error_code` | text | Can be empty. |
| `requested_by` | uuid | Links to `users`. |
| `finished_at` | timestamptz | Can be empty. |

**`core.clarifying_questions`** (Editable). Gaps found in an SOP.

| Column | Type | Notes |
| --- | --- | --- |
| `intake_job_id` | uuid | Links to `intake_jobs`. |
| `draft_id` | uuid | Links to `blueprint_drafts`. |
| `element_id` | text | The Blueprint element it concerns. |
| `question` | text |  |
| `gap_kind` | text | One of `missing_approver`, `missing_exception`, `missing_end`, `missing_time_limit`, `conflict`. |
| `answer_type` | text | One of `role`, `step`, `duration`, `choice`, `yes_no`. |
| `options` | jsonb | Can be empty. The choices offered. |
| `impact_rank` | smallint | Decides which 10 are shown first. |
| `source_anchor` | jsonb | Can be empty. |
| `status` | text | One of `open`, `answered`, `skipped`. |
| `answer` | jsonb | Can be empty. |
| `change_summary` | jsonb | Can be empty. What the answer changed. |
| `answered_by` | uuid | Can be empty. Links to `users`. |

### 6.4 Processes and Blueprints (module `blueprints`)

**`core.processes`** (Editable). One workflow of a department.

| Column | Type | Notes |
| --- | --- | --- |
| `department_id` | uuid | Links to `departments`. |
| `name` | text |  |
| `owner_user_id` | uuid | Links to `users`. |
| `status` | text | One of `draft`, `testing`, `live`, `paused`. |
| `live_version_id` | uuid | Can be empty. Links to `blueprint_versions`. Added with that table. |
| `test_version_id` | uuid | Can be empty. Links to `blueprint_versions`. Added with that table. |
| `next_record_number` | bigint | For references such as ORD-000123. |
| `record_prefix` | text |  |

**Unique:** `department_id`, `name` within a tenant.

**`core.blueprint_drafts`** (Editable). The working copy. One open draft per process.

| Column | Type | Notes |
| --- | --- | --- |
| `process_id` | uuid | Links to `processes`. |
| `based_on_version_id` | uuid | Can be empty. Links to `blueprint_versions`. |
| `schema_version` | text |  |
| `content` | jsonb | Validated against the Blueprint schema. |
| `revision` | integer | Goes up with each save. A stale save is refused. |
| `status` | text | One of `preparing`, `editing`, `submitted`, `approved`, `discarded`, `replaced`. Open means `editing` or `submitted`. `preparing` belongs to a job that still asks questions. |
| `updated_by` | uuid | Can be empty. Links to `users`. Empty when intake created it. |

**Unique:** `process_id` within a tenant, for open drafts only.

**`core.blueprint_versions`** (Add only). Approved Blueprints. Never change.

| Column | Type | Notes |
| --- | --- | --- |
| `process_id` | uuid | Links to `processes`. |
| `version_number` | integer |  |
| `schema_version` | text |  |
| `content` | jsonb | The complete Blueprint. |
| `content_hash` | bytea |  |
| `source_document_ids` | uuid[] | SOP files it came from. |
| `approved_by` | uuid | Links to `users`. |
| `approved_at` | timestamptz |  |

**Unique:** `process_id`, `version_number` within a tenant.

**`core.blueprint_reviews`** (Add only). Approval history, including rejections and versions sent back.

| Column | Type | Notes |
| --- | --- | --- |
| `draft_id` | uuid | Links to `blueprint_drafts`. |
| `version_id` | uuid | Can be empty. Links to `blueprint_versions`. Set when approved or sent back. |
| `decision` | text | One of `approved`, `changes_requested`, `sent_back`. |
| `comment` | text | Can be empty when approved. Required otherwise. |
| `decided_by` | uuid | Links to `users`. |

**`core.blueprint_releases`** (Add only). History of versions going to test or live.

| Column | Type | Notes |
| --- | --- | --- |
| `version_id` | uuid | Links to `blueprint_versions`. |
| `stage` | text | One of `test`, `live`, `withdrawn`. |
| `released_by` | uuid | Links to `users`. |

**`core.compiled_plans`** (Add only). The version turned into steps, transitions, rules and forms.

| Column | Type | Notes |
| --- | --- | --- |
| `version_id` | uuid | Links to `blueprint_versions`. |
| `compiler_version` | text | A new compiler adds a row and never changes an old one. |
| `plan` | jsonb |  |

**Unique:** `version_id`, `compiler_version` within a tenant.

**`core.blueprint_templates`** (Platform). Starting points for all tenants. No tenant data.

| Column | Type | Notes |
| --- | --- | --- |
| `template_key` | text |  |
| `name` | text |  |
| `schema_version` | text |  |
| `content` | jsonb |  |

**Unique:** `template_key` across all tenants.

### 6.5 Records and the people around them (module `records`)

**`core.record_types`** (Editable). The kinds of record a process has.

| Column | Type | Notes |
| --- | --- | --- |
| `process_id` | uuid | Links to `processes`. |
| `type_key` | text |  |
| `name` | text |  |
| `graph_entity` | text | Can be empty. Such as Order or Case. |
| `fields` | jsonb | Fields of the live version, for lists and filters. |

**Unique:** `process_id`, `type_key` within a tenant.

**`core.records`** (Editable). Every business record of every process.

| Column | Type | Notes |
| --- | --- | --- |
| `process_id` | uuid | Links to `processes`. |
| `record_type_id` | uuid | Links to `record_types`. |
| `blueprint_version_id` | uuid | Links to `blueprint_versions`. The version its fields follow. |
| `reference` | text | Such as ORD-000123. |
| `title` | text |  |
| `state` | text | Current Blueprint state. Set when a step starts, not when it ends. |
| `status` | text | One of `open`, `closed`, `cancelled`. |
| `owner_user_id` | uuid | Can be empty. Links to `users`. |
| `department_id` | uuid | Links to `departments`. |
| `branch_id` | uuid | Can be empty. Links to `branches`. |
| `organisation_id` | uuid | Can be empty. Links to `organisations`. The client or supplier. |
| `person_id` | uuid | Can be empty. Links to `people`. The contact. |
| `fields` | jsonb | Custom fields, validated against the record type. |
| `search_text` | text | Reference, title, client and searchable fields. |
| `row_version` | integer | Detects two people editing at once. |
| `is_test` | boolean |  |
| `closed_at` | timestamptz | Can be empty. |

**Unique:** `process_id`, `reference` within a tenant.

**`core.record_links`** (Editable). Links between two records.

| Column | Type | Notes |
| --- | --- | --- |
| `from_record_id` | uuid | Links to `records`. |
| `to_record_id` | uuid | Links to `records`. |
| `relation` | text | Such as "return of". |

**Unique:** `from_record_id`, `to_record_id`, `relation` within a tenant.

**`core.organisations`** (Editable). Clients and suppliers.

| Column | Type | Notes |
| --- | --- | --- |
| `name` | text |  |
| `kind` | text | One of `client`, `supplier`, `both`. |

**`core.people`** (Editable). Contacts who may have no account.

| Column | Type | Notes |
| --- | --- | --- |
| `organisation_id` | uuid | Can be empty. Links to `organisations`. |
| `user_id` | uuid | Can be empty. Links to `users`. |
| `name` | text | Personal data. |
| `email` | text | Can be empty. Personal data. |
| `phone` | text | Can be empty. Personal data. |
| `erased_at` | timestamptz | Can be empty. |

**`core.comments`** (Editable). Comments on a record.

| Column | Type | Notes |
| --- | --- | --- |
| `record_id` | uuid | Links to `records`. |
| `author_user_id` | uuid | Can be empty. Links to `users`. |
| `author_person_id` | uuid | Can be empty. Links to `people`. |
| `body` | text | May hold personal data. |
| `visibility` | text | One of `internal`, `shared`. Shared means the client can see it. |
| `removed_at` | timestamptz | Can be empty. The text is cleared and the row stays. |

**`core.attachments`** (Editable). Files on a record.

| Column | Type | Notes |
| --- | --- | --- |
| `record_id` | uuid | Can be empty. Links to `records`. Empty until the file is used, for 24 hours at most. |
| `task_id` | uuid | Can be empty. Links to `tasks`. |
| `field_key` | text | Can be empty. The form field it answers. |
| `name` | text |  |
| `storage_key` | text | Place in the attachments bucket. |
| `content_type` | text |  |
| `size_bytes` | bigint |  |
| `sha256` | bytea |  |
| `scan_status` | text | One of `pending`, `clean`, `infected`. |
| `ai_use` | text | One of `blocked`, `allowed`. Starts as blocked. See section 9. |
| `visibility` | text | One of `internal`, `shared`. |
| `uploaded_by_user_id` | uuid | Can be empty. Links to `users`. |
| `uploaded_by_person_id` | uuid | Can be empty. Links to `people`. |

**`core.price_lists`** (Editable). Prices for quotes.

| Column | Type | Notes |
| --- | --- | --- |
| `name` | text |  |
| `currency` | char(3) |  |
| `valid_from` | date |  |
| `valid_to` | date | Can be empty. |

**`core.price_items`** (Editable). Lines of a price list.

| Column | Type | Notes |
| --- | --- | --- |
| `price_list_id` | uuid | Links to `price_lists`. |
| `item_code` | text |  |
| `name` | text |  |
| `unit` | text |  |
| `unit_price_kobo` | bigint |  |
| `unit_cost_kobo` | bigint | Can be empty. For the margin rule. |

**Unique:** `price_list_id`, `item_code` within a tenant.

**`core.knowledge_articles`** (Editable). Answers that agents may quote.

| Column | Type | Notes |
| --- | --- | --- |
| `process_id` | uuid | Can be empty. Links to `processes`. Empty means the whole tenant. |
| `title` | text |  |
| `body` | text |  |
| `audience` | text | One of `staff`, `external`. |
| `status` | text | One of `draft`, `published`, `archived`. |

### 6.6 Runs and work (module `runtime`)

**`core.runs`** (Editable). One execution of a process for a record.

| Column | Type | Notes |
| --- | --- | --- |
| `record_id` | uuid | Links to `records`. |
| `process_id` | uuid | Links to `processes`. |
| `blueprint_version_id` | uuid | Links to `blueprint_versions`. Stays the same unless migrated. |
| `plan_id` | uuid | Links to `compiled_plans`. |
| `parent_run_id` | uuid | Can be empty. Links to `runs`. For sub-processes. |
| `parent_step_id` | uuid | Can be empty. Links to `run_steps`. |
| `state` | text | One of `running`, `waiting`, `complete`, `cancelled`, `error`. |
| `is_test` | boolean |  |
| `test_clock_offset` | interval | Moves time forward in the test space. |
| `started_at` | timestamptz |  |
| `ended_at` | timestamptz | Can be empty. |

**`core.run_steps`** (Editable). Each visit to a step. Together they are the run's log.

| Column | Type | Notes |
| --- | --- | --- |
| `run_id` | uuid | Links to `runs`. |
| `step_key` | text | The step's ID in the Blueprint. |
| `visit` | integer | Second and later visits are loops. |
| `from_step_id` | uuid | Can be empty. Links to `run_steps`. |
| `branch_key` | text | Can be empty. Which parallel path. |
| `state` | text | One of `active`, `waiting`, `done`, `skipped`, `failed`, `cancelled`. |
| `held_since` | timestamptz | Can be empty. Set while a cancellation waits for Finance, if the step cannot be undone and has not started. |
| `outcome` | text | Can be empty. |
| `error_code` | text | Can be empty. |
| `entered_at` | timestamptz |  |
| `finished_at` | timestamptz | Can be empty. |

**Unique:** `run_id`, `step_key`, `visit`, `branch_key` within a tenant.

**`core.run_counters`** (Editable). Counts loops, and arrivals at parallel joins.

| Column | Type | Notes |
| --- | --- | --- |
| `run_id` | uuid | Links to `runs`. |
| `kind` | text | One of `loop`, `join`. |
| `element_key` | text |  |
| `used` | integer |  |
| `limit_or_required` | integer |  |

**Unique:** `run_id`, `kind`, `element_key` within a tenant.

**`core.tasks`** (Editable). Work waiting for a person.

| Column | Type | Notes |
| --- | --- | --- |
| `run_id` | uuid | Links to `runs`. |
| `run_step_id` | uuid | Links to `run_steps`. |
| `record_id` | uuid | Links to `records`. |
| `process_id` | uuid | Links to `processes`. |
| `kind` | text | One of `task`, `approval`, `agent_review`, `payment_confirmation`, `case`, `cancellation`. |
| `title` | text |  |
| `process_role_id` | uuid | Can be empty. Links to `process_roles`. Empty only when an approval goes to the process owner because the approver cannot decide. |
| `assignee_user_id` | uuid | Can be empty. Links to `users`. Empty means anyone with the role. Always set when there is no role. |
| `status` | text | One of `open`, `done`, `cancelled`. |
| `outcome` | text | Can be empty. |
| `form_data` | jsonb | Can be empty. Saved draft of a form. |
| `started_at` | timestamptz | Can be empty. Set when the assignee starts a step that cannot be undone. |
| `remind_at` | timestamptz | Can be empty. When it becomes "at risk". |
| `due_at` | timestamptz | Can be empty. |
| `stuck_since` | timestamptz | Can be empty. Set while nobody may decide an approval. Cleared when an admin gives it to a person. |
| `completed_by_user_id` | uuid | Can be empty. Links to `users`. |
| `completed_by_person_id` | uuid | Can be empty. Links to `people`. |
| `completed_at` | timestamptz | Can be empty. |
| `is_test` | boolean |  |

**`core.task_assignments`** (Add only). History of assigning, reassigning and delegating.

| Column | Type | Notes |
| --- | --- | --- |
| `task_id` | uuid | Links to `tasks`. |
| `kind` | text | One of `assigned`, `reassigned`, `delegated`. |
| `from_user_id` | uuid | Can be empty. Links to `users`. |
| `to_user_id` | uuid | Links to `users`. |
| `reason` | text | Can be empty. |
| `changed_by` | uuid | Can be empty. Links to `users`. |

**`core.approvals`** (Add only). Each approval decision.

| Column | Type | Notes |
| --- | --- | --- |
| `task_id` | uuid | Links to `tasks`. |
| `decision` | text | One of `approved`, `rejected`. |
| `comment` | text | Can be empty. Required to reject. |
| `rule_key` | text | Can be empty. The limit that made approval necessary. |
| `facts` | jsonb | The values shown to the approver. |
| `decided_by_user_id` | uuid | Can be empty. Links to `users`. |
| `decided_by_person_id` | uuid | Can be empty. Links to `people`. |

**`core.timers`** (Editable). Reminders, breaches and timed waits.

| Column | Type | Notes |
| --- | --- | --- |
| `run_id` | uuid | Links to `runs`. |
| `run_step_id` | uuid | Links to `run_steps`. |
| `task_id` | uuid | Can be empty. Links to `tasks`. |
| `kind` | text | One of `reminder`, `breach`, `escalation`, `final_escalation`, `wait`. |
| `due_at` | timestamptz |  |
| `status` | text | One of `pending`, `paused`, `fired`, `cancelled`. Paused while its step is held. |
| `fired_at` | timestamptz | Can be empty. |

**`core.event_waits`** (Editable). Steps waiting for a named event.

| Column | Type | Notes |
| --- | --- | --- |
| `run_id` | uuid | Links to `runs`. |
| `run_step_id` | uuid | Links to `run_steps`. |
| `event_name` | text |  |
| `match_key` | text | Such as the record ID. |
| `status` | text | One of `waiting`, `received`, `expired`, `cancelled`. |

**`core.schedules`** (Editable). Processes that start at set times.

| Column | Type | Notes |
| --- | --- | --- |
| `process_id` | uuid | Links to `processes`. |
| `rule` | text |  |
| `time_zone` | text |  |
| `next_run_at` | timestamptz |  |
| `is_enabled` | boolean |  |

**`core.cases`** (Editable). Exceptions that need a person.

| Column | Type | Notes |
| --- | --- | --- |
| `record_id` | uuid | Links to `records`. |
| `run_id` | uuid | Links to `runs`. |
| `task_id` | uuid | Can be empty. Links to `tasks`. The task names the role that the case goes to. |
| `exception_key` | text | The ID in the Blueprint of the exception, or of the transition that opened the case. |
| `summary` | text |  |
| `status` | text | One of `open`, `resolved`. |
| `resolution` | text | Can be empty. |
| `resolved_by` | uuid | Can be empty. Links to `users`. |
| `resolved_at` | timestamptz | Can be empty. |

**`core.record_cancellations`** (Editable). A process owner's request to cancel a record.

| Column | Type | Notes |
| --- | --- | --- |
| `record_id` | uuid | Links to `records`. |
| `reason` | text | Always required. May hold personal data. |
| `status` | text | One of `waiting_for_finance`, `done`, `refused`. |
| `task_id` | uuid | Can be empty. Links to `tasks`. Set when Finance must approve. |
| `requested_by` | uuid | Links to `users`. |
| `decided_by` | uuid | Can be empty. Links to `users`. The Finance user. |
| `delivered_during_review_at` | timestamptz | Can be empty. When a delivery already in progress was finished while Finance was deciding. |
| `decision_comment` | text | Can be empty. |
| `decided_at` | timestamptz | Can be empty. |

**Unique:** `record_id` within a tenant, for requests that are not refused.

**`core.run_migrations`** (Add only). Open runs moved to a newer version. A record moves with all its current steps or not at all (API-34). A preview adds no row.

| Column | Type | Notes |
| --- | --- | --- |
| `run_id` | uuid | Links to `runs`. |
| `from_version_id` | uuid | Links to `blueprint_versions`. |
| `to_version_id` | uuid | Links to `blueprint_versions`. |
| `result` | text | One of `migrated`, `refused`. |
| `reason` | text | Can be empty. |
| `approved_by` | uuid | Links to `users`. |

**`core.payment_steps`** (Editable). The core's side of a payment: business amounts and status, but no reference or provider detail.

| Column | Type | Notes |
| --- | --- | --- |
| `record_id` | uuid | Links to `records`. |
| `run_step_id` | uuid | Links to `run_steps`. |
| `payment_request_id` | uuid | Can be empty. ID in the payments service. No foreign key. |
| `amount_kobo` | bigint | What the client is asked to pay for this step. |
| `paid_kobo` | bigint | Total confirmed so far. Read from payments after each status message. |
| `currency` | char(3) |  |
| `status` | text | One of `not_paid`, `checking`, `part_paid`, `paid`, `failed`, `overdue`, `cancelled`. |
| `due_on` | date | Can be empty. |
| `confirmed_by` | uuid | Can be empty. Links to `users`. The Finance user. |
| `confirmed_at` | timestamptz | Can be empty. |

**Unique:** `run_step_id` within a tenant.

### 6.7 Agents (module `agents`)

**`core.agents`** (Editable). Agents created from a Blueprint.

| Column | Type | Notes |
| --- | --- | --- |
| `process_id` | uuid | Links to `processes`. |
| `agent_key` | text |  |
| `name` | text |  |
| `goal` | text |  |
| `is_lead` | boolean |  |
| `tools` | jsonb | Tools and data it may use. |
| `autonomy` | jsonb | For each agent step: action type, level 0 to 3, and the limits at level 3. Copied from the Blueprint version. |
| `lowered_steps` | jsonb | Steps that dropped to level 1 by themselves, with the time and reason, and when the owner restored them. |
| `fallback_role_id` | uuid | Links to `process_roles`. |
| `disabled_at` | timestamptz | Can be empty. Agent kill switch. |
| `disabled_by` | uuid | Can be empty. Links to `users`. |
| `disabled_as` | text | Can be empty. One of `process_owner`, `tenant_admin`. An owner cannot restart an agent that an admin stopped. |

**Unique:** `process_id`, `agent_key` within a tenant.

**`core.agent_actions`** (Editable). Every request to an agent and what came of it.

| Column | Type | Notes |
| --- | --- | --- |
| `agent_id` | uuid | Links to `agents`. |
| `record_id` | uuid | Can be empty. Links to `records`. |
| `run_step_id` | uuid | Can be empty. Links to `run_steps`. |
| `action` | text | The action type of the step. |
| `autonomy_level` | smallint | Level when it was requested. |
| `is_test` | boolean | Shown as "Test" in the execution record. |
| `is_simulated` | boolean | No AI was used. Only in a test. |
| `status` | text | One of `requested`, `awaiting_approval`, `applied`, `rejected`, `failed`, `expired`, `late`. |
| `input` | jsonb | Exactly what was sent, after filtering. |
| `output` | jsonb | Can be empty. Draft or proposed action. |
| `final_output` | jsonb | Can be empty. After a person's edits. |
| `reasoning_summary` | text | Can be empty. |
| `sources` | jsonb | Can be empty. |
| `expires_at` | timestamptz |  |
| `decided_by` | uuid | Can be empty. Links to `users`. |
| `decided_at` | timestamptz | Can be empty. |

### 6.8 Notifications and email (module `notifications`)

**`core.notifications`** (Editable). Messages shown in the app.

| Column | Type | Notes |
| --- | --- | --- |
| `user_id` | uuid | Links to `users`. |
| `kind` | text | One of `task_assigned`, `due_soon`, `overdue`, `escalated`, `record_completed`, `draft_ready`, `version_live`, `important`. |
| `record_id` | uuid | Can be empty. Links to `records`. |
| `params` | jsonb | Values for the message text. Never payment details. |
| `read_at` | timestamptz | Can be empty. |

**`core.notification_preferences`** (Editable). A user's choices.

| Column | Type | Notes |
| --- | --- | --- |
| `user_id` | uuid | Links to `users`. |
| `kind` | text | The same kinds, without `important`, which is always sent. |
| `in_app` | boolean | Always true for `task_assigned` and `escalated`. |
| `email` | boolean |  |

**Unique:** `user_id`, `kind` within a tenant.

**`core.email_deliveries`** (Editable). Outgoing email and its status.

| Column | Type | Notes |
| --- | --- | --- |
| `notification_id` | uuid | Can be empty. Links to `notifications`. |
| `to_user_id` | uuid | Can be empty. Links to `users`. |
| `to_person_id` | uuid | Can be empty. Links to `people`. |
| `template_key` | text |  |
| `params` | jsonb |  |
| `status` | text | One of `pending`, `sent`, `delivered`, `bounced`, `failed`. |
| `attempts` | smallint |  |
| `next_attempt_at` | timestamptz | Can be empty. |
| `provider_message_id` | text | Can be empty. |

### 6.9 Incoming email (module `integrations`)

**`core.inbound_addresses`** (Editable). The email address of a process.

| Column | Type | Notes |
| --- | --- | --- |
| `process_id` | uuid | Links to `processes`. |
| `address` | text | Unique across all tenants. |
| `is_enabled` | boolean |  |

**Unique:** `address` across all tenants.

**`core.inbound_messages`** (Editable). Email received. Always treated as data.

| Column | Type | Notes |
| --- | --- | --- |
| `inbound_address_id` | uuid | Links to `inbound_addresses`. |
| `provider_message_id` | text |  |
| `from_email` | text | Personal data. |
| `subject` | text |  |
| `body_text` | text |  |
| `status` | text | One of `received`, `rejected`, `processed`. |
| `record_id` | uuid | Can be empty. Links to `records`. |

**Unique:** `provider_message_id` within a tenant.

### 6.10 KPIs (module `insights`)

**`core.kpi_definitions`** (Editable). KPIs from the Blueprint or added by a manager.

| Column | Type | Notes |
| --- | --- | --- |
| `process_id` | uuid | Links to `processes`. |
| `kpi_key` | text |  |
| `name` | text |  |
| `origin` | text | One of `blueprint`, `manager`. |
| `formula` | jsonb | Structured, never free code. |
| `unit` | text | One of `duration`, `percent`, `count`. |
| `target` | numeric | Can be empty. |
| `lower_is_better` | boolean |  |
| `alert_after_days` | smallint | Can be empty. |
| `missed_since` | date | Can be empty. |
| `last_alert_at` | timestamptz | Can be empty. |
| `is_active` | boolean |  |

**Unique:** `process_id`, `kpi_key` within a tenant.

### 6.11 Privacy and operator access (module `audit`)

**`core.consents`** (Add only). Consent given or withdrawn.

| Column | Type | Notes |
| --- | --- | --- |
| `subject_user_id` | uuid | Can be empty. Links to `users`. |
| `subject_person_id` | uuid | Can be empty. Links to `people`. |
| `purpose` | text |  |
| `granted` | boolean |  |
| `recorded_by` | uuid | Can be empty. Links to `users`. |

**`core.data_requests`** (Editable). Requests to export or erase a person's data.

| Column | Type | Notes |
| --- | --- | --- |
| `subject_user_id` | uuid | Can be empty. Links to `users`. |
| `subject_person_id` | uuid | Can be empty. Links to `people`. |
| `kind` | text | One of `export`, `erase`. |
| `status` | text | One of `open`, `done`, `refused`. |
| `refusal_reason` | text | Can be empty. |
| `handled_by` | uuid | Can be empty. Links to `users`. |
| `completed_at` | timestamptz | Can be empty. |

**`core.operators`** (Platform). Swift Lab staff accounts. Not tenant users.

| Column | Type | Notes |
| --- | --- | --- |
| `email` | text |  |
| `name` | text |  |
| `password_hash` | text |  |
| `totp_secret` | bytea | Encrypted. Always required. |
| `status` | text | One of `active`, `deactivated`. |

**Unique:** `email` across all tenants.

**`core.operator_access`** (Add only). Each time an operator opened tenant data.

| Column | Type | Notes |
| --- | --- | --- |
| `operator_id` | uuid | Refers to `core.operators`. |
| `reason` | text |  |
| `ended_at` | timestamptz | Can be empty. |

## 7. Tables: events

**`events.event_log`** (Add only). Permanent record of every action. Split by month.

| Column | Type | Notes |
| --- | --- | --- |
| `recorded_at` | timestamptz | Decides the monthly partition. |
| `process_id` | uuid | Can be empty. |
| `blueprint_version_id` | uuid | Can be empty. |
| `record_id` | uuid | Can be empty. |
| `run_id` | uuid | Can be empty. |
| `step_key` | text | Can be empty. |
| `step_visit` | integer | Can be empty. |
| `subject_type` | text | The kind of item the event is about, from the list in `API.md` section 19.4. |
| `subject_id` | uuid | That item. |
| `actor_type` | text | One of `person`, `agent`, `system`, `operator`. |
| `actor_id` | uuid | Can be empty. An ID only, never a name. |
| `role_key` | text | Can be empty. The process role used. |
| `action` | text | Such as `transitioned` or `approved`. |
| `from_state` | text | Can be empty. |
| `to_state` | text | Can be empty. |
| `started_at` | timestamptz | Can be empty. |
| `ended_at` | timestamptz | Can be empty. |
| `outcome` | text | Can be empty. |
| `department_id` | uuid | Can be empty. Copied from the record. See section 11. |
| `branch_id` | uuid | Can be empty. Copied from the record. |
| `organisation_id` | uuid | Can be empty. Copied from the record. |
| `correlation_id` | uuid |  |
| `is_test` | boolean |  |
| `metadata` | jsonb | Only keys on the allowed list for the action. The list started empty (DB-21). Now allowed: `addedRoles`, `removedRoles` and `departmentId` when roles change, and `ownerUserId` when a process gets a new owner. |

**`events.outbox`** (Editable). Messages waiting to be published.

| Column | Type | Notes |
| --- | --- | --- |
| `subject` | text | NATS subject. |
| `ordering_key` | uuid | Usually the record. Keeps its messages in order. |
| `payload` | jsonb | The full message envelope. Its ID, tenant and type must match the row. |
| `attempts` | smallint |  |
| `next_attempt_at` | timestamptz |  |
| `published_at` | timestamptz | Can be empty. Deleted 7 days after publishing. |
| `failed_at` | timestamptz | Can be empty. Set aside after 5 attempts. |

**`events.processed_messages`** (Add only). Messages the core has already handled.

| Column | Type | Notes |
| --- | --- | --- |
| `message_id` | uuid |  |
| `consumer` | text |  |

**Unique:** `message_id`, `consumer` within a tenant.

## 8. Tables: intel, analytics and payments

### 8.1 intel

**`intel.tenant_settings`** (Editable). The gateway's copy of a tenant's AI settings.

| Column | Type | Notes |
| --- | --- | --- |
| `monthly_token_budget` | bigint |  |
| `excluded_providers` | text[] |  |
| `max_parallel_jobs` | smallint |  |

**Unique:** `tenant_id`.

**`intel.intake_jobs`** (Editable). The working record of a job. Uses the same ID as the core's job.

| Column | Type | Notes |
| --- | --- | --- |
| `storage_key` | text |  |
| `sha256` | bytea |  |
| `state` | text | One of `converting`, `planning`, `running`, `waiting_for_answers`, `ready_for_review`, `needs_review`, `cancelled`, `error`. |
| `error_code` | text | Can be empty. |
| `draft_storage_key` | text | Can be empty. Place in the AI output bucket. |
| `started_at` | timestamptz |  |
| `finished_at` | timestamptz | Can be empty. |

**`intel.blocks`** (Add only). Converted text, piece by piece, with its source.

| Column | Type | Notes |
| --- | --- | --- |
| `job_id` | uuid | Links to `intake_jobs`. |
| `page` | integer | Can be empty. Empty for Word and pasted text. |
| `block_number` | integer |  |
| `kind` | text | One of `heading`, `paragraph`, `list`, `table`. |
| `content` | text |  |

**Unique:** `job_id`, `block_number` within a tenant.

**`intel.sections`** (Editable). Groups of blocks with a label.

| Column | Type | Notes |
| --- | --- | --- |
| `job_id` | uuid | Links to `intake_jobs`. |
| `position` | integer |  |
| `title` | text |  |
| `label` | text | One of `roles`, `steps`, `approvals`, `time_limits`, `exceptions`, `documents`, `definitions`, `payment`, `other`. |
| `ai_allowed` | boolean | Always false for payment. |
| `first_block` | integer |  |
| `last_block` | integer |  |
| `token_count` | integer |  |
| `content_hash` | bytea |  |

**Unique:** `job_id`, `position` within a tenant. **Rule:** a payment section can never have `ai_allowed` set.

**`intel.sub_jobs`** (Editable). One AI task for one section.

| Column | Type | Notes |
| --- | --- | --- |
| `job_id` | uuid | Links to `intake_jobs`. |
| `section_id` | uuid | Can be empty. Links to `sections`. |
| `task_type` | text |  |
| `output_schema_version` | integer |  |
| `depends_on` | uuid[] | Other sub-jobs. |
| `model_tier` | text | One of `small`, `standard`, `large`. |
| `token_budget` | integer |  |
| `state` | text | One of `planned`, `running`, `done`, `needs_review`, `failed`, `cancelled`. |
| `attempts` | smallint |  |
| `result` | jsonb | Can be empty. Validated against its schema. |
| `error_code` | text | Can be empty. |
| `started_at` | timestamptz | Can be empty. |
| `finished_at` | timestamptz | Can be empty. |

**`intel.section_results`** (Add only). Saved results, so unchanged sections are not repeated.

| Column | Type | Notes |
| --- | --- | --- |
| `content_hash` | bytea |  |
| `task_type` | text |  |
| `output_schema_version` | integer |  |
| `context_hash` | bytea | Shared context, such as the role list. |
| `result` | jsonb |  |

**Unique:** `content_hash`, `task_type`, `output_schema_version`, `context_hash` within a tenant.

**`intel.model_calls`** (Add only). One row per AI call. No prompt or reply text.

| Column | Type | Notes |
| --- | --- | --- |
| `sub_job_id` | uuid | Can be empty. |
| `agent_action_id` | uuid | Can be empty. ID in the core. No foreign key. |
| `task_type` | text |  |
| `provider` | text |  |
| `model` | text |  |
| `routing_reason` | text |  |
| `input_tokens` | integer |  |
| `output_tokens` | integer |  |
| `cost_micro_usd` | bigint | Provider prices are in US dollars. |
| `latency_ms` | integer |  |
| `outcome` | text | One of `ok`, `invalid`, `error`, `timeout`. |

**`intel.token_usage`** (Editable). Monthly total per tenant.

| Column | Type | Notes |
| --- | --- | --- |
| `month` | date |  |
| `used_tokens` | bigint |  |
| `reserved_tokens` | bigint | Held for calls in progress. |

**Unique:** `month` within a tenant.

**`intel.response_cache`** (Editable). Repeated answers, per tenant.

| Column | Type | Notes |
| --- | --- | --- |
| `cache_key` | bytea |  |
| `task_type` | text |  |
| `response` | jsonb |  |
| `expires_at` | timestamptz |  |

**Unique:** `cache_key` within a tenant.

**`intel.search_chunks`** (Editable). Text pieces and vectors for knowledge search.

| Column | Type | Notes |
| --- | --- | --- |
| `source_type` | text | One of `sop_section`, `knowledge_article`. |
| `source_id` | uuid |  |
| `process_id` | uuid | Can be empty. Used to filter by permission. |
| `audience` | text | One of `staff`, `external`. |
| `chunk_number` | integer |  |
| `content` | text |  |
| `embedding_model` | text |  |
| `embedding` | vector | Size is fixed when the model is chosen. |

**Unique:** `source_type`, `source_id`, `chunk_number`, `embedding_model` within a tenant.

**`intel.models`** (Platform). Models the gateway may use.

| Column | Type | Notes |
| --- | --- | --- |
| `provider` | text |  |
| `model` | text |  |
| `tier` | text | One of `small`, `standard`, `large`. |
| `input_price_micro_usd` | bigint | Per 1,000 tokens. |
| `output_price_micro_usd` | bigint | Per 1,000 tokens. |
| `terms_approved_at` | timestamptz | Can be empty. Empty means it cannot be used. |
| `is_enabled` | boolean |  |
| `rests_until` | timestamptz | Can be empty. Set when a provider keeps failing. |

**Unique:** `provider`, `model` across all tenants.

**`intel.model_scores`** (Platform). Measured quality per task type.

| Column | Type | Notes |
| --- | --- | --- |
| `model_id` | uuid | Links to `models`. |
| `task_type` | text |  |
| `score` | numeric |  |
| `sample_count` | integer |  |

**Unique:** `model_id`, `task_type` across all tenants.

**`intel.processed_messages`** (Add only). Messages intelligence has already handled.

| Column | Type | Notes |
| --- | --- | --- |
| `message_id` | uuid |  |
| `consumer` | text |  |

**Unique:** `message_id`, `consumer` within a tenant.

### 8.2 analytics

These tables can be rebuilt from events at any time.

**`analytics.kpi_results`** (Editable). Daily totals for each KPI.

| Column | Type | Notes |
| --- | --- | --- |
| `kpi_id` | uuid | ID in the core. |
| `process_id` | uuid |  |
| `day` | date | In the tenant's time zone. |
| `department_id` | uuid | Can be empty. |
| `branch_id` | uuid | Can be empty. |
| `organisation_id` | uuid | Can be empty. |
| `numerator` | numeric | Such as total hours. |
| `denominator` | numeric | Such as number of quotes. |

**Unique:** `kpi_id`, `day`, `department_id`, `branch_id`, `organisation_id` within a tenant.

**`analytics.run_conformance`** (Editable). How closely one run followed its own Blueprint version.

| Column | Type | Notes |
| --- | --- | --- |
| `run_id` | uuid |  |
| `record_id` | uuid |  |
| `process_id` | uuid |  |
| `blueprint_version_id` | uuid |  |
| `follows_blueprint` | boolean |  |
| `skipped_count` | integer |  |
| `out_of_order_count` | integer |  |
| `rework_count` | integer |  |
| `finished_at` | timestamptz |  |

**Unique:** `run_id` within a tenant.

**`analytics.deviations`** (Editable). Each difference found, as proof.

| Column | Type | Notes |
| --- | --- | --- |
| `run_conformance_id` | uuid | Links to `run_conformance`. |
| `process_id` | uuid |  |
| `record_id` | uuid | Opened as the example. |
| `kind` | text | One of `skipped`, `out_of_order`, `rework`. |
| `step_key` | text |  |
| `expected_after` | text | Can be empty. For a step out of order. |
| `visits` | integer | Can be empty. For rework. |

**`analytics.step_times`** (Editable). Waiting and working time for each visit to a step.

| Column | Type | Notes |
| --- | --- | --- |
| `process_id` | uuid |  |
| `blueprint_version_id` | uuid |  |
| `run_id` | uuid |  |
| `record_id` | uuid |  |
| `step_key` | text |  |
| `visit` | integer |  |
| `role_key` | text | Can be empty. |
| `actor_id` | uuid | Can be empty. Shown only to permitted roles. |
| `waiting_seconds` | bigint |  |
| `working_seconds` | bigint | Can be empty. Empty when the start of work is not known. |
| `finished_at` | timestamptz |  |

**Unique:** `run_id`, `step_key`, `visit` within a tenant.

### 8.3 payments

This is the only schema that holds transactions, payment references or provider responses.

**`payments.provider_accounts`** (Editable). Which providers a tenant uses.

| Column | Type | Notes |
| --- | --- | --- |
| `provider` | text | One of `paystack`, `opay`. |
| `is_enabled` | boolean |  |
| `secret_ref` | text | Name of the key in the secrets manager, never the key. |
| `webhook_secret_ref` | text | Can be empty. Name of the webhook signing secret, never the secret. Required for Paystack. |

**Unique:** `provider` within a tenant.

**`payments.payment_requests`** (Editable). An amount a client should pay.

| Column | Type | Notes |
| --- | --- | --- |
| `record_id` | uuid | ID in the core. |
| `run_step_id` | uuid | Repeating a request returns the same row. |
| `purpose` | text | One of `full`, `down_payment`, `instalment`. |
| `amount_kobo` | bigint |  |
| `currency` | char(3) |  |
| `due_on` | date | Can be empty. |
| `status` | text | One of `open`, `part_paid`, `paid`, `cancelled`. |

**Unique:** `run_step_id` within a tenant. **Rule:** the amount must be above zero.

**`payments.checkout_links`** (Editable). A hosted checkout page for a request.

| Column | Type | Notes |
| --- | --- | --- |
| `payment_request_id` | uuid | Links to `payment_requests`. |
| `provider` | text | One of `paystack`, `opay`. |
| `reference` | text | Created by us and sent to the provider. |
| `url` | text |  |
| `expires_at` | timestamptz | Can be empty. |
| `next_check_at` | timestamptz | Can be empty. For when no webhook arrives. |

**Unique:** `provider`, `reference` across all tenants.

**`payments.proof_files`** (Editable). Proof of a payment made another way. Stored in the payment files bucket.

| Column | Type | Notes |
| --- | --- | --- |
| `payment_request_id` | uuid | Can be empty. Links to `payment_requests`. Empty for a payment to a supplier. |
| `record_id` | uuid | ID in the core. |
| `name` | text |  |
| `storage_key` | text | Place in the payment files bucket. |
| `content_type` | text |  |
| `size_bytes` | bigint |  |
| `sha256` | bytea |  |
| `scan_status` | text | One of `pending`, `clean`, `infected`. |
| `uploaded_by` | uuid | User ID in the core. |

**`payments.transactions`** (Editable). Payments confirmed with the provider, and payments recorded by Finance.

| Column | Type | Notes |
| --- | --- | --- |
| `payment_request_id` | uuid | Links to `payment_requests`. |
| `method` | text | One of `checkout`, `bank_transfer`, `cash`. |
| `checkout_link_id` | uuid | Can be empty. Links to `checkout_links`. |
| `provider` | text | Can be empty. One of `paystack`, `opay`. |
| `provider_transaction_id` | text | Can be empty. |
| `manual_reference` | text | Can be empty. Bank or receipt reference typed by Finance. |
| `proof_file_id` | uuid | Can be empty. Links to `proof_files`. |
| `amount_kobo` | bigint |  |
| `currency` | char(3) |  |
| `status` | text | One of `confirmed`, `failed`, `reversed`. |
| `paid_at` | timestamptz | Can be empty. |
| `verified_at` | timestamptz | Can be empty. When the provider's API confirmed it. |
| `recorded_by` | uuid | Can be empty. User ID in the core. |
| `note` | text | Can be empty. |

**Unique:** `provider`, `provider_transaction_id` across all tenants. `method`, `manual_reference` within a tenant. `proof_file_id` within a tenant. **Rules:** the amount must be above zero. A `checkout` row needs the link, provider, provider ID and `verified_at`. Any other method needs `manual_reference`, `proof_file_id`, `paid_at` and `recorded_by`, and has none of the provider values.

**`payments.supplier_payments`** (Add only). Payments to suppliers, made outside Swift Lab and recorded by Finance.

| Column | Type | Notes |
| --- | --- | --- |
| `record_id` | uuid | ID in the core. |
| `supplier_id` | uuid | Can be empty. ID of the organisation in the core. |
| `method` | text | One of `bank_transfer`, `cash`. |
| `reference` | text | Bank or receipt reference typed by Finance. |
| `proof_file_id` | uuid | Links to `proof_files`. |
| `amount_kobo` | bigint |  |
| `currency` | char(3) |  |
| `paid_at` | timestamptz |  |
| `recorded_by` | uuid | User ID in the core. |
| `note` | text | Can be empty. |

**Unique:** `method`, `reference` within a tenant. `proof_file_id` within a tenant. **Rules:** the amount must be above zero. The proof file is clean, belongs to the same record and has no payment request.

**`payments.webhook_inbox`** (Platform). Raw webhooks. The tenant is not known when they arrive.

| Column | Type | Notes |
| --- | --- | --- |
| `provider` | text | One of `paystack`, `opay`. |
| `body_hash` | bytea |  |
| `payload` | jsonb | Deleted after 90 days. |
| `signature_valid` | boolean |  |
| `received_at` | timestamptz |  |
| `processed_at` | timestamptz | Can be empty. |
| `result` | text | Can be empty. |

**Unique:** `provider`, `body_hash` across all tenants.

**`payments.reconciliation_runs`** (Editable). The daily comparison with a provider.

| Column | Type | Notes |
| --- | --- | --- |
| `provider` | text | One of `paystack`, `opay`. |
| `day` | date |  |
| `status` | text | One of `running`, `matched`, `mismatched`, `failed`. |

**Unique:** `provider`, `day` within a tenant.

**`payments.reconciliation_items`** (Editable). Each mismatch, for Finance.

| Column | Type | Notes |
| --- | --- | --- |
| `reconciliation_run_id` | uuid | Links to `reconciliation_runs`. |
| `kind` | text | One of `missing_here`, `missing_at_provider`, `different_amount`. |
| `reference` | text |  |
| `our_amount_kobo` | bigint | Can be empty. |
| `provider_amount_kobo` | bigint | Can be empty. |
| `resolved_at` | timestamptz | Can be empty. |
| `resolved_by` | uuid | Can be empty. User ID in the core. |

**`payments.outbox`** (Editable). Payment status messages waiting to be published.

| Column | Type | Notes |
| --- | --- | --- |
| `subject` | text |  |
| `ordering_key` | uuid |  |
| `payload` | jsonb | Status only. |
| `attempts` | smallint |  |
| `next_attempt_at` | timestamptz |  |
| `published_at` | timestamptz | Can be empty. |
| `failed_at` | timestamptz | Can be empty. |

## 9. Files in object storage

| Bucket | Path | Database row | Who can read it |
| --- | --- | --- | --- |
| SOP uploads | `{tenant}/sops/{document}` | `core.sop_documents` | Core, intelligence |
| Attachments | `{tenant}/attachments/{attachment}` | `core.attachments` | Core only |
| Attachments, for the logo | `{tenant}/branding/{file}` | `core.tenants` | Core only |
| Payment files (phase 21) | `{tenant}/proofs/{file}` | `payments.proof_files` | Payments only |
| AI input (phase 19) | `{tenant}/actions/{action}/{file}` | `core.agent_actions` | Core, intelligence |
| AI output (phase 10) | `{tenant}/jobs/{job}/{file}` | `intel.intake_jobs` | Core, intelligence |

- Paths contain IDs only, never a person's name or the original file name.
- **Every attachment starts with `ai_use` set to `blocked`.** The core sets `allowed` only when the Blueprint says that the field is not payment-related and an agent needs it. A file that shows prices, such as a purchase order, stays blocked. Proof of payment and files on payment steps stay blocked, and a file with no known field, such as an email attachment, also stays blocked until a person classifies it.
- The core copies a file to AI input only if it is `clean` and `allowed`.
- An attachment that is not linked to a record within 24 hours is deleted, with its row.
- **Proof of a manual payment goes to the payment files bucket.** Only payments can read or write it. The core and intelligence have no rights on it.
- A daily job removes files that have no row, and reports rows whose file is missing.

## 10. How the main things are stored

**Blueprint versions.** A draft is one row, saved with a revision number so that a stale save is refused. Approval copies it to `blueprint_versions`, which cannot be changed. `blueprint_releases` records when a version went to test or live, and `processes.live_version_id` points to the live one.

**Compiled plans.** One JSON plan per version and compiler version. A run keeps the plan it started with, so a newer compiler never changes work in progress.

**Generic records.** One `records` table serves every process. Fields that every record needs, such as state, owner and client, are typed columns. The rest are in `fields`, validated against the record type before saving. No customer gets their own table.

**Runs.** `runs` holds the current state and `run_steps` holds each visit to a step. A run can have several active steps at once, one per parallel path. An action locks the run's row first, so two actions cannot move it together.

**Cancelling a record.** In one transaction, the core sets the record and its open runs to `cancelled`, cancels their steps, tasks, timers and event waits, resolves open cases, expires waiting agent requests and writes the events. If money was received, it first creates a `cancellation` task for Finance on the payment step, due in 24 business hours, with an `escalation` timer at that time and a `final_escalation` timer at 48 business hours. Until Finance decides, steps marked `isIrreversible` in the plan that have not started have `held_since` set and their timers are `paused`. A task with `started_at` set is not held. Finishing it sets `delivered_during_review_at` and notifies Finance. A held step that had not started has the state `waiting` and no task. If Finance refuses, one transaction clears `held_since`, moves the due times by the length of the hold and starts the waiting steps. The request locks the open runs first, like every other action. The reason is in `record_cancellations`, never in an event.

**Cases.** A case and its task, of kind `case` and with the role named in the Blueprint, are saved in one transaction. When a decision path opens the case, the decision's row in `run_steps` stays `waiting`. Resolving the case ends that step and starts the next one on the path. When a late step opens it, the late step keeps its own state.

**Tasks.** A task belongs to a process role and may be assigned to one person. Status such as "at risk" is not stored. It is worked out from `remind_at` and `due_at`, so it can never be out of date.

**Stuck approvals.** When the fallback may not decide either, the task stays `open` and gets `stuck_since`. Its timers go on. An admin's choice is a row in `task_assignments`, and clears `stuck_since` in the same transaction. Each handover, by rule or by an admin, also writes an event for the timeline.

**Replacing a draft.** The draft of a job is `preparing` until the job reaches `ready_for_review` or `needs_review`. One transaction then sets the open draft to `replaced` and the new one to `editing`, so the rule of one open draft always holds. Cancelling the job sets its draft to `discarded`.

**Business hours.** The core works out a due time from `tenants.working_days`, `public_holidays` for the tenant's country and `calendar_exceptions`, in the tenant's time zone, and stores it in UTC. When the calendar changes, pending timers that use business hours are worked out again in the same transaction.

**Timers.** Each reminder, breach or wait is a row with its due time. When a step ends, its waiting timers are cancelled in the same transaction.

**Events and outbox.** Both are written in the same transaction as the change. The event is the permanent record. The outbox row is only a message to deliver, and is removed 7 days after publishing. An event and its message have the same ID. The service may change only a message's delivery columns, never its content. The right to delete published messages comes with the relay in phase 4.

**Agent limits.** The core counts a step's actions of the day, and its errors and rejections, from `agent_actions`. Counting errors starts again when the owner restores the level. A step skipped because its condition is not met has no row there, only an event without the amount. The tenant's switch and each agent's switch are separate columns, so turning on all agents does not turn on one that was stopped by itself.

**Test cases.** Whether a version may go live is worked out from its finished test runs, and is not stored. `runs.test_clock_offset` moves time for one test case.

**The event log is add-only.** The service has no right to change or delete events. A trigger also refuses it, even for the table's owner.

**Monthly partitions.** The event log is split by `recorded_at`. Months are counted in UTC. The core keeps the next three months ready when it starts and once a day. It runs a function that belongs to the tables' owner, because a service may not create tables. If that fails, it logs an error and tries again after an hour, so there are three months to act on the alert. Services read and write through the main table and have no rights on a partition.

**SOP vs reality.** Intelligence reads a finished run's events and its plan through the views. It writes one row to `run_conformance`, one to `deviations` for each difference, and one to `step_times` for each visit. Parallel paths and loops within their limits are not deviations. Test runs are left out.

## 11. Copied data and why

| Copy | Original | Reason | Kept correct by |
| --- | --- | --- | --- |
| Department, branch and client on events | `records` | Intelligence cannot read `core`, and reports must show the team at the time of the event | Never updated, on purpose |
| `is_test` on tasks and events | `runs` | Keeps test work out of lists and KPIs without a join | Never changes |
| `state` on records | `runs` | Lists filter by it | Same transaction |
| `process_id` and `record_id` on tasks | `runs` | The inbox is the most used query | Never changes |
| `search_text` on records | Record and client name | Search in one place | Same transaction, and a job when a client is renamed |
| Total paid in `core.payment_steps` | `payments.transactions` | Lists and pages show it without calling payments | Read again after each status message, and by the daily reconciliation |
| Job state in `core.intake_jobs` | `intel.intake_jobs` | "Queued" and "Cancelled" exist before or without intelligence | Progress messages |
| AI budget in `intel.tenant_settings` | `core.tenants` | The gateway checks it on every call | An event when it changes |
| KPI and SOP vs reality results | Events | Too slow to calculate for each page | Can be rebuilt |

## 12. Indexes

Each index serves a real query. Primary keys and unique rules already have one.

| Query | Table | Index |
| --- | --- | --- |
| My tasks in the inbox, most urgent first | `core.tasks` | `(tenant_id, assignee_user_id, due_at) where status = 'open' and not is_test` |
| Unassigned tasks for my roles | `core.tasks` | `(tenant_id, process_role_id, due_at) where status = 'open' and assignee_user_id is null and not is_test` |
| Tasks on a record or run | `core.tasks` | `(tenant_id, record_id)` |
| Record list by process, status and date | `core.records` | `(tenant_id, process_id, status, created_at desc) where not is_test` |
| Records of a client | `core.records` | `(tenant_id, organisation_id, created_at desc)` |
| Records of an owner | `core.records` | `(tenant_id, owner_user_id, created_at desc)` |
| Steps of a run, in order | `core.run_steps` | `(tenant_id, run_id, entered_at)` |
| Runs of a record | `core.runs` | `(tenant_id, record_id)` |
| Open runs on an old version | `core.runs` | `(tenant_id, blueprint_version_id) where state in ('running', 'waiting')` |
| Due timers, all tenants | `core.timers` | `(due_at) where status = 'pending'` |
| Timers to cancel with a step | `core.timers` | `(tenant_id, run_step_id) where status = 'pending'` |
| Runs waiting for an event | `core.event_waits` | `(tenant_id, event_name, match_key) where status = 'waiting'` |
| Due schedules, all tenants | `core.schedules` | `(next_run_at) where is_enabled` |
| Files and comments on a record | `core.attachments` | `(tenant_id, record_id)` |
| Files and comments on a record | `core.comments` | `(tenant_id, record_id, created_at)` |
| Unread notifications | `core.notifications` | `(tenant_id, user_id, created_at desc) where read_at is null` |
| Email to send, all tenants | `core.email_deliveries` | `(next_attempt_at) where status = 'pending'` |
| Find a person by email at sign-in | `core.users` | `(tenant_id, email)`, unique |
| Agent actions on a record | `core.agent_actions` | `(tenant_id, record_id, created_at desc)` |
| Agent requests that have expired | `core.agent_actions` | `(expires_at) where status = 'requested'` |
| Intake jobs of a process | `core.intake_jobs` | `(tenant_id, process_id, created_at desc)` |
| Intake jobs of the last 24 hours | `core.intake_jobs` | `(tenant_id, created_at)` |
| One working job for each document (API-42) | `core.intake_jobs` | `(tenant_id, sop_document_id)`, unique, while the job is working |
| SOP documents of a process | `core.sop_documents` | `(tenant_id, process_id, created_at desc)` |
| Record timeline and replay | `events.event_log` | `(tenant_id, record_id, recorded_at)` |
| Audit log by date | `events.event_log` | `(tenant_id, recorded_at desc)` |
| KPIs and audit by process | `events.event_log` | `(tenant_id, process_id, recorded_at)` |
| Events of one run, for SOP vs reality | `events.event_log` | `(tenant_id, run_id, recorded_at)` |
| Messages to publish | `events.outbox` | `(next_attempt_at) where published_at is null and failed_at is null` |
| Order of messages for a record | `events.outbox` | `(tenant_id, ordering_key, id) where published_at is null` |
| Sub-jobs of a job | `intel.sub_jobs` | `(tenant_id, job_id, state)` |
| AI cost by tenant and month | `intel.model_calls` | `(tenant_id, created_at)` |
| Search within a process | `intel.search_chunks` | `(tenant_id, process_id)` |
| Dashboard for a period | `analytics.kpi_results` | `(tenant_id, process_id, day)` |
| Deviations by kind | `analytics.deviations` | `(tenant_id, process_id, kind, step_key)` |
| Slowest steps | `analytics.step_times` | `(tenant_id, process_id, step_key, finished_at)` |
| Payments of an order | `payments.payment_requests` | `(tenant_id, record_id)` |
| Supplier payments of a record | `payments.supplier_payments` | `(tenant_id, record_id)` |
| Stuck approvals of a tenant | `core.tasks` | `(tenant_id, stuck_since) where stuck_since is not null` |
| Unused files to delete, all tenants | `core.attachments` | `(created_at) where record_id is null` |
| Unused SOP files to delete, all tenants | `core.sop_documents` | `(created_at) where file_deleted_at is null and scan_status <> 'clean'` |
| Links to check with the provider | `payments.checkout_links` | `(next_check_at) where next_check_at is not null` |
| Status messages to publish | `payments.outbox` | `(next_attempt_at) where published_at is null and failed_at is null` |

**Text search and custom fields.** PostgreSQL does not use GIN indexes for text or JSON filters on tables with row-level security, because those operators are not proven safe against leaking hidden rows. A test on PostgreSQL 16 confirmed it. So:

- Searches first narrow by tenant, process and status with the indexes above, then filter the rest.
- In that test, a text filter over one tenant's 20,000 records took about 7 ms on a laptop. This suits the pilots.
- If a tenant grows too large for this, add a small table of searchable values with ordinary indexes. Do not weaken row-level security.

**Vector search.** Each search covers one tenant and the permitted processes, so an exact scan is fast enough at pilot size and misses nothing. Add an approximate index only when measurements show the need.

**Before a release,** the inbox, record list, timeline and dashboard queries are checked on staging with 50 tenants and 12 months of events.

## 13. Sensitive data

| Data | Where it is | Protection |
| --- | --- | --- |
| Transactions, payment references and provider responses | `payments` only | No other service has any right to the schema |
| Business amounts | `core.payment_steps`, record fields | Shown only to roles allowed to see them. Never in events, messages or views for intelligence |
| Payment status in messages | Events, messages | Status only, with no amount |
| Card and bank details | Nowhere | Entered on the provider's page |
| Proof of a manual payment | Payment files bucket | Only payments has access |
| Other files on a payment step | Attachments bucket | Never readable by intelligence |
| Passwords | `core.users`, `core.operators` | Argon2id hash |
| Two-factor secrets | `core.users`, `core.operators` | Encrypted by the application, with the key in the secrets manager |
| Session, invitation and link tokens | Several tables in `core` | Only a hash is stored |
| Provider keys | Secrets manager | The database holds the key's name only |
| Personal data | `users`, `people`, `inbound_messages`, `comments`, record fields, files | Row-level security, permissions, erasure in section 14 |
| AI prompts and replies | Not logged | `model_calls` holds counts and cost only |

- **Business amounts are core data** (D34). Item prices, quote totals and invoice amounts may be stored in `records.fields` and `price_items`. No view for intelligence shows them.
- **A field marked as payment data cannot be stored in a record.** Blueprint validation refuses it.
- **Where the amount comes from.** When a payment step starts, the core works out the amount from the approved quote, saves it in `payment_steps` and sends it to payments. After each status message it reads the total paid from payments and saves that too. To show single transactions to Finance, it asks payments at that moment.
- **Event metadata uses an allowed list.** Names, email addresses, comment text, field values and amounts are refused.

## 14. Keeping and deleting data

The periods come from PRD section 10 and still need a lawyer's confirmation (D5).

| Data | Kept for |
| --- | --- |
| Tenant records, files and events | Life of the subscription, then 90 days, then deleted. Gone from backups within 30 more days |
| Published outbox messages | 7 days |
| Processed message IDs | 30 days, which is longer than the queue can repeat one |
| Idempotency keys | 24 hours |
| Refused SOP files, and parts of unfinished uploads | Deleted at once, or after 24 hours. The row stays |
| Expired sessions, tokens and links | 90 days |
| Raw payment webhooks | 90 days |
| Files in the AI buckets | 30 days |
| AI response cache | Until it expires, at most 30 days |
| Model call log | 13 months, to compare one year with the next |

**Erasing a person**

1. Their name, email, phone and sign-in details are cleared from `users` and `people`. The rows and IDs stay, so history still makes sense.
2. Their messages, comments, personal record fields and files are cleared or deleted, unless the tenant has a legal duty to keep them.
3. Search text, search chunks and AI caches that contain them are deleted.
4. Events are not touched. They hold only an ID that now leads to no one.

**Deleting a closed tenant.** After the 90 days, an operator runs a recorded procedure. It takes the `swiftlab_purge` role, sets that one tenant, and deletes its rows and files. This is the only way events are ever deleted. No user or admin can do it.

## 15. Migrations

| Service | Tool | Schemas | Location |
| --- | --- | --- | --- |
| Set-up | SQL run once per database | Users, schemas and extensions | `deploy/postgres/init/` |
| Core | golang-migrate | `core`, `events` | `services/core/migrations/` |
| Payments | golang-migrate | `payments` | `services/payments/migrations/` |
| Intelligence | Alembic | `intel`, `analytics` | `services/intelligence/migrations/` |

- They run in this order: set-up, core, intelligence, payments. The release step runs them as the owner users before new code starts.
- A migration that adds a tenant table also adds its policy, rights and indexes. The build fails without them.
- **Tables are created in the phase that needs them,** as `docs/PLAN.md` sets out, not all at once.
- Each migration must work with the previous version of the code. Removing or renaming a column takes two releases.
- Large tables get new indexes without blocking writes, and new checks in two steps: add, then validate.
- Every migration is tested on an empty database and on the previous version with data.
- To undo a release, go back to the old code and fix the database with a new migration. Down migrations are for development only.
- The set-up script runs only when a database is created. After a change to it, a development database must be recreated.

## 16. Seed data

| Set | Contains | Where it runs |
| --- | --- | --- |
| Platform | Blueprint templates and the list of AI models | Everywhere |
| Pilot test data | One made-up tenant per pilot, as below | Laptop and staging only. It refuses to run in production |

| | Procurement | HR onboarding | Customer service |
| --- | --- | --- | --- |
| Departments | Sales, Finance, Logistics | HR, IT, Finance | Support |
| Process roles | Client, Inside Sales, Sales Manager, Managing Director, Fulfilment, Finance, Finance Manager, Logistics | HR, IT, Finance, Line manager, New employee | Requester, Support agent, Support lead |
| Business data | 5 organisations, 1 price list with 20 items | 5 new employees | 20 order questions |
| Records | 10 orders in different states, including a mismatch and an overdue instalment | 5 onboardings, one late | 20 requests of different priority |
| Agents | RFQ Intake, Quotation, PO Validation, Logistics, Customer Support | Onboarding, HR Assistant | Triage, Resolution, Knowledge |

- A second similar tenant exists for each pilot, so isolation tests always have something to leak.
- All names, emails and amounts are invented. Email addresses use `example.com`.
- Records are created by running the process through the core, not by inserting rows, so their events are real.
- Pilot values come from PRD section 13.3 and need the pilot company's confirmation. Agent levels for the second and third pilots are not specified, so seeds use level 0.

## 17. Backup and recovery

| Topic | Rule |
| --- | --- |
| Database | Full backup every day, kept for 30 days, encrypted, with a copy in a second region |
| Between backups | Continuous archiving where the cloud provider includes it, to lose minutes and not a day |
| Files | Versioning in the SOP, attachments and payment files buckets, with a copy in a second region |
| AI buckets, NATS, Redis | Not backed up. They can be rebuilt or resent |
| Targets | Restored within 4 hours, losing at most 24 hours of data |
| Practice | A restore test every month, with the result recorded |

**After a restore**

1. Check that row-level security, rights and triggers are in place, using the checks in section 4.4.
2. Compare file rows with the files in storage.
3. Start the outbox relay and timers. Consumers ignore repeats, and overdue timers fire once.
4. Ask payment providers about every open link, because payments may have arrived after the backup.
5. Repeat any erasure requests completed after the backup was taken.

On a laptop there are no backups. Test data can be created again from the seeds.

## 18. Approved decisions

| # | Decision | Reason |
| --- | --- | --- |
| DB-1 | **Transactions, references and provider responses are stored only in `payments`.** The core keeps business amounts, the status and an ID | API-10. `docs/ARCHITECTURE.md` section 12 says the same |
| DB-2 | Attachments are blocked from AI until known to be safe | Applies the rule that payment files must never reach a bucket that intelligence can read |
| DB-3 | An email address is unique within a tenant, not across Swift Lab | A client may deal with two companies that both use Swift Lab. Sign-in asks for the workspace first (API-19) |
| DB-4 | Foreign keys always include the tenant | Stops a link into another tenant, which row-level security does not catch |
| DB-5 | No GIN indexes for search | They have no effect with row-level security. See section 12 |
| DB-6 | Only the `swiftlab_purge` procedure can delete a closed tenant's events | Events are add-only, but closed tenants must be deleted. A lawyer should confirm it with D4 and D5 |
| DB-7 | A `branches` table | FR-KPI-02 filters by branch and the permission table limits managers by branch, but no source defines one |
| DB-8 | Foreign keys are allowed between modules inside `core` | They protect the data. Modules still never read each other's tables |
| DB-9 | Finance can record a bank transfer or cash payment, with a reference and proof file, in `payments` | API-3. The same reference cannot be counted twice |
| DB-10 | Proof of a manual payment has its own bucket, which only payments can use | API-3. Payment files stay away from intelligence |
| DB-11 | `record_cancellations` holds who cancelled a record and why | API-7. Reasons may hold personal data, so they cannot be in events |
| DB-12 | A `pilot` plan, given by the operator | API-2 |
| DB-13 | Files may exist for 24 hours without a record, and questions have a fixed answer type | API-4 and API-5 |
| DB-14 | `run_steps.held_since` and paused timers hold steps that cannot be undone while Finance decides. `tasks.started_at` lets a delivery in progress be finished | API-7 |
| DB-15 | A working calendar per tenant, with public holidays shared by all tenants | API-7. Finance's deadline counts business hours |
| DB-16 | A case opened by a decision path holds that path until it is resolved, and `records.state` changes when a step starts | AD-26 and PRD D35. No table changes |
| DB-17 | Workspace addresses use lowercase letters, digits and single hyphens, are 3 to 40 characters long, and cannot be `admin`, `api`, `app`, `www`, `support`, `status` or `docs` | API-14. An address may later become part of a web address |
| DB-18 | The event log's primary key is `(tenant_id, id, recorded_at)`. Event IDs are UUIDv7, and every consumer still skips an event ID it has handled | PostgreSQL needs the partition column in the key, so it cannot refuse the same ID in two months. Skipping makes a repeat harmless |
| DB-19 | A dispatch user has no right on any table. It may only run the listed functions, which belong to a finder user. Only the tables those functions read have an extra, read-only policy for that user | A mistake in a service cannot read across tenants. The build fails if this changes |
| DB-20 | `subject_type` and `subject_id` are required on every event | The contract `events.domain.json` already requires them |
| DB-21 | The list of allowed metadata keys starts empty, so all metadata is refused. Each phase adds the keys it needs | Personal data, amounts and references cannot enter the permanent log by accident |
| DB-22 | There is no second contract for the event record. `events.domain.json` and `events.domain.payment.json` cover it | Two contracts for one thing would drift apart |
| DB-23 | No function finds accounts across tenants. `core.find_tenant_by_slug` gives sign-in the tenant ID and nothing else | API-19. Every account lookup stays under row-level security |
| DB-24 | `sessions` holds the hash of the access token, and `recovery_codes` holds the hashes of recovery codes | API-20 and API-21 |
| DB-25 | `agents` holds the limits of each step, the steps that dropped to level 1, and whether an owner or an admin stopped the agent. `agent_actions` marks tests and simulated agents | API-31, API-32 and API-35 |
| DB-26 | An approval task can belong to the process owner without a process role | API-37. The process owner is not a role in the Blueprint |
| DB-27 | A version sent back is a row in `blueprint_reviews` and a `withdrawn` release. The version itself does not change | API-33 |
| DB-28 | Notification kinds are a fixed list | API-38. A free text could name a kind that nobody can turn off |
| DB-29 | `sop_documents` can be `rejected`, holds the ID of its upload, and says when its file was deleted. `core.find_unused_sop_files` finds what must go, and returns IDs only | API-39. A file that could not be deleted the first time is found again |
| DB-30 | A draft can be `preparing` or `replaced`, and neither counts as open | API-43. The current draft stays usable until the new one is ready, and is kept afterwards |
| DB-31 | Payments to suppliers have their own table in `payments`, and a proof file may belong to one | API-44. A sum of money received can never include money paid out |
| DB-32 | `tasks.stuck_since` marks an approval that nobody may decide | API-45. Admins find it without any right to read records |

**Open question**

**DB-Q1. Whose Paystack and OPay account receives the money?** The sources do not say. The proposal is that each tenant uses its own merchant account, so that client money never passes through Swift Lab. `payments.provider_accounts` is designed this way. One shared Swift Lab account would mean holding customers' money, which may need a licence and legal advice. Decide before phase 21.
