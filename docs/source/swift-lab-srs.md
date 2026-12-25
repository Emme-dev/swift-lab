# Swift Lab – Software Requirements Specification v0.1

Dec 19, 2026 · @emmy

## 1. Introduction

This SRS defines what the first release (MVP) of Swift Lab must do: turn an uploaded SOP, an interview, or a manual design into a working, data-driven management system run with AI agents.

### 1.1 Purpose

The document is the agreed reference for design, development, testing and pilot acceptance. Its readers are the founder, developers, designers, testers, pilot customers and potential investors or fellowship reviewers.

### 1.2 Scope

Swift Lab is a multi-tenant web platform, with mobile and WhatsApp access, that:

- reads a department’s or company’s SOP and drafts a Process Blueprint, asking clarifying questions where the SOP is unclear
- lets users build or edit a Blueprint manually in a visual editor
- generates a working system from an approved Blueprint (records, forms, workflow, roles, notifications, SLAs, portal, dashboards)
- runs routine steps with a lead AI agent and sub-agents under guardrails
- records every action as an event and turns events into KPIs, SOP vs reality analysis and improvement suggestions

The MVP is proven on three pilot processes: procurement and sales, HR onboarding, and an IT helpdesk or customer service process. Section 3 lists what is in and out of the MVP.

### 1.3 Definitions

| Term | Meaning |
| --- | --- |
| SOP | Standard operating procedure: a document describing how a process should be carried out |
| Process Blueprint | Swift Lab’s structured, versioned model of a process: roles, steps, data, rules, exceptions, agent tasks, metrics and source links |
| Generated system | The working application Swift Lab builds from an approved Blueprint |
| Tenant | One customer organisation, with its own isolated data and users |
| Process owner | The person responsible for a process, who approves its Blueprint |
| Lead agent | The AI agent that coordinates the work of one generated system |
| Sub-agent | A specialist AI agent that performs a task defined in the Blueprint |
| Autonomy level | The degree of independence an agent has for an action, from 0 (suggest) to 3 (fully autonomous) |
| Event | A timestamped record of one action in a generated system |
| Swift Graph | The shared record model that links people, organisations, orders, cases, documents and custom records |
| SOP vs reality | Comparison of the approved Blueprint with what the event data shows actually happened |
| SLA | Service level agreement: a time limit for a step or a process |
| NDPA | Nigeria Data Protection Act 2023 |

### 1.4 Requirement conventions

Each requirement has an ID (for example FR-INT-03), a statement using “shall,” and a priority: **Must** (MVP cannot ship without it), **Should** (MVP target, may slip), **Could** (later if time allows), **Won’t** (not in MVP).

### 1.5 References

- Swift Lab – Platform Structure v0.2 (product structure document)
- Swift Lab – Platform Structure v0.1 (October 2026, original concept)
- ISO/IEC/IEEE 29148, Requirements engineering (used as the structure guide for this SRS)
- Nigeria Data Protection Act 2023

## 2. Overall description

Swift Lab is a new, standalone cloud product used by staff, managers, clients and suppliers of growing organisations, mainly in Nigeria at first.

### 2.1 Product perspective

Swift Lab is not an extension of another system. It connects to tools customers already use (email, WhatsApp, payment providers, spreadsheets, accounting software) instead of replacing them. Internally it has seven layers: Experience, Build, Generated systems, AI agents, Core services, Data and analytics, and Integration and security (see the Platform Structure document).

### 2.2 User classes

| User class | Who | Main needs | Technical skill |
| --- | --- | --- | --- |
| Tenant admin | Owner, manager or IT person who sets up Swift Lab for the company | Create the workspace, invite users, manage roles, billing, integrations | Low to medium |
| Process owner | Head of a department or process | Upload SOPs, answer clarifying questions, approve Blueprints, read insights | Low |
| Builder | Staff member who designs or adjusts processes | Use the visual editor, test generated systems | Low to medium |
| Staff user | Employee who does the work | See and complete assigned tasks quickly, on mobile or WhatsApp | Low |
| Manager | Supervisor of a team or branch | Dashboards, approvals, alerts, plain-language questions | Low |
| External party | Client or supplier | Submit requests, upload documents, check status through the portal or WhatsApp | Low |
| Platform operator | Swift Lab staff | Monitor the platform, support tenants, manage templates | High |

### 2.3 Operating environment

- Web app on current versions of Chrome, Edge, Firefox and Safari, on desktop and mobile
- Usable on low-end Android phones and 3G-quality connections
- WhatsApp Business channel for staff and external parties
- Development runs in containers (Docker) on the founder’s laptop, using test data only; pilots and the live service run on a cloud provider (Google Cloud, AWS or Oracle Cloud, to be chosen) in the nearest suitable region; the same containers run in both, so nothing is redesigned when moving to the cloud

### 2.4 Design and implementation constraints

- Must comply with the NDPA for personal data of Nigerian data subjects
- Must support the naira and Nigerian payment providers, starting with Paystack and OPay, through one payment interface so more providers can be added later
- Must support several LLM providers (Anthropic Claude, OpenAI, Google Gemini and Subquadratic) behind one internal model gateway, switchable per task and per tenant, with token use kept within the cost limits in section 13
- Small founding team: the MVP must reuse one engine for all processes, with no hand-built department modules
- Every AI-generated element must be traceable to its source or marked as a suggestion, and AI must be fully isolated from all payment processes (FR-AGT-04)

### 2.5 Assumptions and dependencies

- Pilot organisations will provide real SOPs and staff time for review
- An LLM provider with document understanding is available at an affordable per-tenant cost
- WhatsApp Business API access, when the plugin is built, can be obtained through Meta or an approved provider
- Customers have at least basic internet access; full offline operation is out of MVP scope

## 3. MVP scope and priorities

The MVP must take an SOP from upload to a working, measured system for the three pilot processes; everything else waits.

| Feature area | MVP priority | Notes |
| --- | --- | --- |
| Tenant workspace, users, roles | Must | Email sign-in; role-based access |
| SOP upload and Blueprint drafting | Must | PDF, Word, pasted text |
| Clarifying questions | Must | Core quality mechanism |
| Visual Blueprint editor and approval | Must | Manual build path included |
| System generator | Must | Records, forms, workflow, roles, notifications, SLAs |
| Workflow runtime, task inbox, portal | Must | Web and mobile web |
| Lead agent and sub-agents, levels 0 to 2 | Must | Level 3 only for low-risk actions |
| Event capture and audit log | Must | Built from day one |
| Auto-generated KPIs and dashboards | Must | From Blueprint rules |
| Email and WhatsApp channels | Must | Email in MVP; WhatsApp as an optional plugin, added on demand |
| Blueprint versioning and SOP re-upload diff | Should |  |
| SOP vs reality analysis | Should | Needs pilot data |
| Plain-language questions on data | Should |  |
| Payment provider integration | Should | Paystack and OPay first; more providers later |
| Excel and Google Sheets import | Should |  |
| Interview mode (no SOP) | Could |  |
| Predictive agents and SOP improvement suggestions | Could | Phase 3 of the roadmap |
| Scanned-image SOPs (OCR) | Could |  |
| Cross-company benchmarks | Won't | Requires consent model and scale |
| Native mobile apps, full offline mode | Won't | Mobile web first |
| Template marketplace and third-party connectors | Won't |  |

## 4. Functional requirements: building systems

This section covers how a tenant is set up and how a Process Blueprint is created, approved and turned into a generated system.

### 4.1 Tenant and user management (TEN)

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-TEN-01 | The system shall let a new organisation create a tenant workspace with a name, industry, country and admin account. | Must |
| FR-TEN-02 | The system shall let a tenant admin invite users by email or phone number and assign them roles. | Must |
| FR-TEN-03 | The system shall support the built-in roles Tenant admin, Process owner, Builder, Manager, Staff user and External party, plus custom roles generated from Blueprints. | Must |
| FR-TEN-04 | The system shall organise a tenant into departments, each holding one or more processes. | Must |
| FR-TEN-05 | The system shall isolate each tenant’s data so no user can read or change another tenant’s records. | Must |
| FR-TEN-06 | The system shall support sign-in with email and password plus a one-time code, and with Google or Microsoft accounts. | Should |

### 4.2 SOP intake (INT)

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-INT-01 | The system shall accept SOPs as PDF, Word (.docx) or pasted text, up to 50 pages per upload. | Must |
| FR-INT-02 | The system shall accept several SOP files for one process and treat them as one source. | Should |
| FR-INT-03 | The Intake Agent shall extract roles, steps, decisions, documents, approvals, time limits and exceptions from the Markdown sections it receives as sub-jobs (section 4.2.1). | Must |
| FR-INT-04 | The system shall link every extracted element to the SOP passage it came from. | Must |
| FR-INT-05 | The system shall suggest a matching template when one exists and label template-sourced elements as suggestions. | Should |
| FR-INT-06 | The system shall flag conflicting or contradictory statements in the SOP instead of resolving them silently. | Must |
| FR-INT-07 | The system shall produce a first draft Blueprint within 5 minutes for an SOP of up to 20 pages. | Should |
| FR-INT-08 | The system shall accept scanned SOP images and read them with OCR. | Could |

### 4.2.1 SOP intake pipeline (PIP)

An uploaded SOP is never sent to AI whole: a conversion engine turns it into Markdown, splits it into small sections and plans one sub-job per section, and only those sub-jobs go to the AI agent. The pattern follows the ServiceNow Flow engine: a job queue, a scheduler, a compiled plan, and an execution record for every run.

*Diagram: An engine prepares the SOP; AI only reads the sections (SOP intake pipeline · engine stages, then AI sub-jobs)*

Conversion engine (no AI)\
Processing: AI is used only in the sub-jobs\
plan queued\
Upload and scan · virus check, file type · stored with a hash\
Convert to Markdown · PDF and Word to text · keeps page anchors\
Split and classify · sections by heading · payment → no AI\
Build job plan · sub-job per section · dependencies, budget\
Job queue · scheduler dispatches · parallel, rate-limited\
AI sub-jobs · roles, steps, rules · exceptions, SLAs\
Validate and merge · schema + source check · joins all results\
Draft Blueprint · gaps → questions · to the editor\
invalid output: retried on another model, then sent for human review

1. **Upload and scan.** The file is virus-scanned, type-checked, stored, and given a content hash. An intake job is added to the job queue.
2. **Convert to Markdown (no AI).** The conversion engine turns PDF and Word into Markdown, keeping headings, numbered lists and tables. Every block gets an anchor (file, page, block number) so each later result can point back to its source.
3. **Split and classify (no AI).** The splitter divides the Markdown into sections by headings and numbering, under a token limit per section. Rules label each section: roles, procedure steps, approvals and limits, time limits, exceptions, forms and documents, definitions, payment, or other.
4. **Build the job plan.** The planner creates one sub-job per section with its type, the JSON format it must return, shared context (the role list and glossary), its dependencies, model tier and token budget. Payment sections get no AI sub-job.
5. **Queue and dispatch.** The scheduler sends ready sub-jobs through the model gateway in parallel, within each tenant’s limits. A first sub-job extracts roles and terms so later sub-jobs use the same names.
6. **Validate and merge (no AI).** Each result is checked against its JSON format and its source anchors. The merger joins all results into one draft Blueprint in document order, removing duplicate roles and linking steps across sections.
7. **Gap check and draft.** Rules find missing approvers, exception paths, end states and time limits and turn them into clarifying questions. The draft Blueprint opens in the editor.

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-PIP-01 | Uploading an SOP shall create an intake job in a job queue; processing shall run in the background and notify the user when the draft is ready. | Must |
| FR-PIP-02 | A conversion engine shall convert PDF and Word files to Markdown without AI, keeping headings, lists and tables, and give every block a source anchor (file, page, block). | Must |
| FR-PIP-03 | The conversion engine shall read scanned pages with OCR before conversion. | Could |
| FR-PIP-04 | A splitter shall divide the Markdown into sections by headings and numbering, keep each section under a set token limit (for example 2,000 tokens), and split longer sections at paragraph breaks with a small overlap. | Must |
| FR-PIP-05 | A rule-based classifier shall label each section by type (roles, steps, approvals and limits, time limits, exceptions, documents, definitions, payment, other). | Must |
| FR-PIP-06 | Sections labelled payment shall never be sent to AI; they shall be listed for the builder to set up manually with rule-based payment steps. | Must |
| FR-PIP-07 | A job planner shall create one sub-job per section, each with its type, required JSON output format, shared context, dependencies, model tier and token budget. | Must |
| FR-PIP-08 | The plan shall run a roles-and-terms sub-job first and pass its results to later sub-jobs as shared context. | Should |
| FR-PIP-09 | A scheduler shall dispatch sub-jobs through the model gateway in parallel, within per-tenant concurrency and token limits. | Must |
| FR-PIP-10 | Each sub-job result shall be checked against its JSON format and must cite source anchors that exist in its section; an invalid result shall be retried once on another model, then marked for human review. | Must |
| FR-PIP-11 | Results shall be cached by section hash, so a re-uploaded SOP reprocesses only the sections that changed. | Should |
| FR-PIP-12 | A merger shall combine all sub-job results into one draft Blueprint in document order, removing duplicate roles and linking steps across sections. | Must |
| FR-PIP-13 | A rule-based gap check shall find missing approvers, exception paths, end states and time limits and create clarifying questions from them. | Must |
| FR-PIP-14 | Every intake job shall have an execution record with its state, each sub-job’s log, model used, tokens, cost, duration and errors, viewable by the process owner. | Must |
| FR-PIP-15 | The process owner shall be able to cancel an intake job and re-run failed sub-jobs. | Should |

**Intake job states**

| State | Meaning |
| --- | --- |
| Queued | Waiting in the job queue |
| Converting | Conversion engine is producing Markdown |
| Planning | Splitting, classifying and building the job plan |
| Running | AI sub-jobs are being processed |
| Waiting for answers | Draft ready; clarifying questions are open |
| Ready for review | Draft Blueprint is in the editor |
| Needs review | One or more sub-jobs failed after retry |
| Cancelled | Stopped by a user |
| Error | The job stopped; the execution record shows why |

### 4.3 Clarifying questions and interview mode (CLQ)

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-CLQ-01 | The system shall generate clarifying questions for gaps in the SOP, such as missing exception handling, unnamed approvers or undefined time limits. | Must |
| FR-CLQ-02 | The system shall rank questions by impact and show no more than 10 at a time. | Should |
| FR-CLQ-03 | The system shall update the draft Blueprint from each answer and show what changed. | Must |
| FR-CLQ-04 | The system shall let the process owner skip a question, leaving the item marked as unresolved. | Must |
| FR-CLQ-05 | In interview mode, the system shall build a draft SOP and Blueprint from a guided chat with the process owner. | Could |
| FR-CLQ-06 | In interview mode, the system shall export the draft SOP as a Word or PDF document. | Could |

### 4.4 Blueprint editor and approval (BPE)

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-BPE-01 | The system shall display a Blueprint visually as roles, steps, branches and states. | Must |
| FR-BPE-02 | The system shall let a builder add, edit, reorder and delete roles, steps, fields, rules, exceptions, agent tasks and metrics without code. | Must |
| FR-BPE-03 | The system shall let a builder create a Blueprint from a blank canvas or a template, without an SOP. | Must |
| FR-BPE-04 | The system shall show each element’s source passage, confidence level and whether it is a suggestion. | Must |
| FR-BPE-05 | The system shall validate a Blueprint before approval (for example, every step has an owner role and every branch has an end) and list problems. | Must |
| FR-BPE-06 | The system shall require a process owner’s approval before a Blueprint is generated into a live system. | Must |
| FR-BPE-07 | The system shall version every approved Blueprint and keep the full approval history. | Must |
| FR-BPE-08 | The system shall compare a re-uploaded SOP with the current Blueprint and show the differences for approval. | Should |

### 4.5 System generator (GEN)

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-GEN-01 | The system shall generate data tables, linked to the Swift Graph, for every record type in the Blueprint. | Must |
| FR-GEN-02 | The system shall generate forms for each step, with field types, required fields and validation rules. | Must |
| FR-GEN-03 | The system shall generate a status pipeline and executable workflow from the Blueprint’s steps, branches and exceptions. | Must |
| FR-GEN-04 | The system shall generate role permissions so users see and act only on steps their role allows. | Must |
| FR-GEN-05 | The system shall generate notifications, SLA timers and escalations from Blueprint rules. | Must |
| FR-GEN-06 | The system shall generate a default dashboard and KPI set for each process. | Must |
| FR-GEN-07 | The system shall generate the lead agent and sub-agents defined in the Blueprint’s agent tasks, with their autonomy levels. | Must |
| FR-GEN-08 | The system shall build into a test space first, let the owner run sample cases, and publish only on approval. | Must |
| FR-GEN-09 | The system shall migrate open records safely when a new Blueprint version is published. | Should |

## 5. Functional requirements: running the work

This section covers how generated systems run day to day: the workflow, the channels people use, the AI agents and the connections to outside tools.

### 5.1 Workflow runtime (RUN)

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-RUN-01 | The system shall execute each process according to its published Blueprint version, moving records through states only by allowed transitions. | Must |
| FR-RUN-02 | The system shall give each user a task inbox showing assigned work, due times and SLA status. | Must |
| FR-RUN-03 | The system shall enforce approval rules, including value limits and segregation of duties. | Must |
| FR-RUN-04 | The system shall start SLA timers, send reminders before breach and escalate on breach as the Blueprint defines. | Must |
| FR-RUN-05 | The system shall create an exception case and route it to the defined role when an exception occurs (for example, a PO mismatch). | Must |
| FR-RUN-06 | The system shall show a timeline for every record with all actions, comments, documents and agent activity. | Must |
| FR-RUN-07 | The system shall let authorised users search and filter records by status, owner, date, client and custom fields. | Should |

### 5.2 Portal and channels (CHN)

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-CHN-01 | The system shall provide a responsive web portal for staff and external parties, usable on mobile browsers. | Must |
| FR-CHN-02 | The system shall let external parties submit requests, upload documents, approve quotes and check status in the portal. | Must |
| FR-CHN-03 | The system shall receive requests by email and create records from them. | Must |
| FR-CHN-04 | The system shall send and receive messages on WhatsApp, create records from them and send status updates, as an optional channel plugin enabled per tenant on demand. | Could |
| FR-CHN-05 | The system shall let staff approve, reject or update simple tasks by replying on WhatsApp or email. | Should |
| FR-CHN-06 | The system shall send in-app, email and WhatsApp notifications according to each user’s preferences. | Must |

### 5.3 AI agents (AGT)

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-AGT-01 | The system shall run a lead agent per generated system that assigns work to sub-agents and tracks progress against the Blueprint. | Must |
| FR-AGT-02 | Each agent shall act only within its defined tools, permission scope and autonomy level per action. | Must |
| FR-AGT-03 | The system shall support autonomy levels 0 (suggest), 1 (act with approval), 2 (act and notify) and 3 (fully autonomous within limits). | Must |
| FR-AGT-04 | AI agents shall have no access to any payment process or flow: they shall not see payment credentials or details, call payment-provider APIs, create payment links, match or confirm payments, release orders on payment, or change payment records. Payment steps are done only by people and by fixed, rule-based automation. Agent actions that commit to a client or delete data require human approval at any autonomy level. | Must |
| FR-AGT-05 | The system shall log every agent action with its inputs, output, reasoning summary and the approving person where one exists. | Must |
| FR-AGT-06 | The system shall let an authorised user undo an agent action where the action is reversible. | Should |
| FR-AGT-07 | The system shall provide a kill switch per agent and per tenant that stops agent actions immediately. | Must |
| FR-AGT-08 | Agents shall answer questions using only the tenant’s SOP, knowledge articles and records, and cite the source. | Must |
| FR-AGT-09 | The system shall let an admin test an agent against past records before switching it on. | Should |

**How payment isolation is enforced (FR-AGT-04)**

- Payments run in a separate payment service that holds the Paystack and OPay keys; the AI agent service has no credentials for it and no network route to it.
- The Blueprint validator rejects any agent task placed on a payment step.
- Payment amounts, account details and transaction references are removed from all data sent to LLMs.
- To answer status questions, agents see only the order’s state name (for example “Payment confirmed”), never payment details; a tenant can hide even that.
- Payment reminders and escalations are sent by the rules engine on fixed schedules, not by AI.
- Any attempt by the AI service to reach payment data is blocked, logged and alerted to the platform operator.

### 5.3.1 Model gateway and token control (LLM)

All AI calls go through one internal model gateway, so providers can be switched and token use stays within cost limits.

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-LLM-01 | The system shall route every AI call through one model gateway that supports Anthropic Claude, OpenAI, Google Gemini and Subquadratic through a common interface. | Must |
| FR-LLM-02 | The system shall switch automatically between providers and models for every AI call, choosing by task type, provider health, response time, cost and measured quality, with no manual switching needed; the platform operator can set preferences and limits. | Must |
| FR-LLM-03 | The system shall send routine tasks (classification, extraction from short messages, reminders) to small, low-cost models and use large models only for complex tasks such as SOP-to-Blueprint drafting. | Must |
| FR-LLM-04 | The system shall enforce a monthly token budget per tenant, warn at 80% use and switch to cheaper models or queue non-urgent AI work when the budget is reached. | Must |
| FR-LLM-05 | The system shall fail over to another provider when the chosen provider errors or times out. | Should |
| FR-LLM-06 | The system shall reduce tokens by caching repeated prompts and results, sending only the relevant SOP passages and records, and using rules instead of AI where a rule is enough. | Must |
| FR-LLM-07 | The system shall record tokens and cost per call, task type, agent and tenant, and show them in an operator dashboard. | Should |

**Automatic routing rules**

1. **Eligible models per task.** Each task type has a list of eligible models by capability: small, fast models for classification and short extraction; long-context models (such as Subquadratic or Gemini) for large SOPs and long-range analysis; strong reasoning models (such as Claude or OpenAI) for Blueprint drafting and agent work.
2. **Cheapest model that meets quality.** For each call, the gateway picks the lowest-cost eligible model whose quality score for that task meets the task’s minimum.
3. **Automatic failover.** On an error, a rate limit or no reply within the task’s time limit (for example 30 seconds), the gateway retries once on the next eligible model.
4. **Health checks.** A provider that keeps failing is removed from rotation for a cool-down period and returned automatically when healthy.
5. **Budget-aware routing.** As a tenant nears its token budget, the gateway shifts to cheaper eligible models, but never below the minimum quality for SOP drafting.
6. **Output checks.** Every output is checked against the expected JSON format; invalid output is retried on another model.
7. **Quality learning.** Scores are updated weekly from real results, such as the share of Blueprint elements accepted without changes and user corrections to agent drafts.
8. **Data rules.** A provider is eligible only if its data-use terms are approved; a tenant can exclude any provider.
9. **Logging.** Every routing decision and switch is logged with the reason, model, tokens and cost (FR-LLM-07).

### 5.4 Integrations (API)

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-API-01 | The system shall provide a documented REST API for records, workflow actions and events, secured by tenant-scoped keys. | Should |
| FR-API-02 | The system shall send webhooks on configurable events, such as a status change. | Could |
| FR-API-03 | The system shall connect to Paystack and OPay to create payment links and confirm payments, through a provider interface that allows more providers later; only the isolated payment service, never an AI agent, calls these providers. | Should |
| FR-API-04 | The system shall import records from Excel, CSV and Google Sheets, with field mapping. | Should |
| FR-API-05 | The system shall export any table and report to Excel and CSV. | Must |
| FR-API-06 | The system shall connect to common accounting software for invoices and payments. | Could |

## 6. Functional requirements: data and insight

This section covers how Swift Lab records what happens and turns it into measurement, comparison with the SOP, and suggestions.

### 6.1 Event capture and audit (EVT)

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-EVT-01 | The system shall record an event for every create, update, state change, approval, comment, message and agent action. | Must |
| FR-EVT-02 | Each event shall include the tenant, Blueprint version, step, record, actor (person or agent), action, timestamps and outcome. | Must |
| FR-EVT-03 | Events shall be append-only; no user, including admins, shall edit or delete them. | Must |
| FR-EVT-04 | The system shall let tenant admins and auditors view and export the audit log for a date range, process or record. | Must |

### 6.2 KPIs and dashboards (KPI)

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-KPI-01 | The system shall turn Blueprint time limits and rules into KPIs automatically (for example, “quote sent within 24 hours” becomes quote time and on-time rate). | Must |
| FR-KPI-02 | The system shall show each process’s KPIs on a dashboard with filters for date, team, branch and client. | Must |
| FR-KPI-03 | The system shall let managers add, remove and rename KPIs and set targets. | Should |
| FR-KPI-04 | The system shall alert the responsible manager when a KPI misses its target for a set period. | Should |
| FR-KPI-05 | The system shall send a weekly summary of KPIs and exceptions to process owners by email or WhatsApp. | Should |

### 6.3 SOP vs reality (MIN)

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-MIN-01 | The system shall compare the paths records actually took with the Blueprint and show conformance per process. | Should |
| FR-MIN-02 | The system shall show skipped steps, out-of-order steps and rework loops, with counts and example records. | Should |
| FR-MIN-03 | The system shall show where work waits longest (bottlenecks) per step, role and person. | Should |
| FR-MIN-04 | The system shall compare performance between teams, branches and clients. | Could |

### 6.4 Analytics, questions and suggestions (ANL)

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-ANL-01 | The system shall answer plain-language questions about a tenant’s data with a short answer, a chart where useful and links to the records used. | Should |
| FR-ANL-02 | The system shall answer only from data the asking user is allowed to see. | Must |
| FR-ANL-03 | The system shall predict risks such as late payments, missed delivery dates and SLA breaches, and show the reason for each prediction. | Could |
| FR-ANL-04 | The system shall propose SOP and Blueprint changes, with the supporting data, when patterns show a step is skipped, always passes, or causes delays. | Could |
| FR-ANL-05 | Proposed changes shall take effect only after the process owner approves them. | Must |
| FR-ANL-06 | The system shall compare a tenant’s KPIs with anonymised benchmarks from consenting tenants in the same industry. | Won't |

## 7. Key use cases

Five use cases cover the MVP’s main paths, from building a system to running it and improving it.

### UC-01: Generate a system from an SOP

**Actor:** Process owner. **Precondition:** the tenant exists and the owner is signed in. **Requirements:** FR-INT, FR-CLQ, FR-BPE, FR-GEN.

1. The owner selects a department, chooses “Upload SOP” and uploads the file.
2. The system extracts the process and shows a draft Blueprint with source links.
3. The system asks clarifying questions; the owner answers or skips them.
4. The owner reviews the Blueprint in the editor, corrects elements and approves it.
5. The system generates the system in a test space; the owner runs two or three sample cases.
6. The owner publishes; users receive invitations and tasks.

**Alternative:** the SOP cannot be read (wrong format, scanned image in the MVP) → the system explains why and offers pasted text or the manual builder.

### UC-02: Build a process manually

**Actor:** Builder. **Requirements:** FR-BPE, FR-GEN.

1. The builder starts from a blank canvas or a template.
2. The builder adds roles, steps, fields, rules and agent tasks.
3. The system validates the Blueprint and lists problems.
4. The process owner approves; generation continues as in UC-01 step 5.

### UC-03: Run an order from RFQ to final payment (procurement pilot)

**Actors:** Client, Inside Sales, Fulfilment, Finance, Logistics, agents. **Requirements:** FR-RUN, FR-CHN, FR-AGT, FR-API-03.

1. The client sends an RFQ by email or WhatsApp; the Intake Agent creates the order record and acknowledges it.
2. The Quotation Agent drafts a quote; Inside Sales reviews and sends it (approval needed above the value limit).
3. The client approves the quote in the portal and uploads the PO.
4. The PO Validation Agent compares the PO with the quote; a mismatch creates an exception case for Inside Sales.
5. Finance confirms payment; the order moves to Ready for Dispatch.
6. Logistics delivers and records proof of delivery; the client is notified.
7. The rules engine (not AI) sends instalment reminders on a fixed schedule; Finance records each payment; the order closes when fully paid.

### UC-04: Review performance and SOP vs reality

**Actor:** Manager or process owner. **Requirements:** FR-KPI, FR-MIN, FR-ANL.

1. The manager opens the process dashboard and filters by month.
2. The manager sees that quote time missed its target and opens the SOP vs reality view.
3. The system shows that quotes wait longest at the discount approval step.
4. The manager asks, “Which clients’ quotes waited longest last month?” and gets a list and chart.

### UC-05: Update a process

**Actor:** Process owner. **Requirements:** FR-BPE-07, FR-BPE-08, FR-GEN-09, FR-ANL-04.

1. The owner accepts a system suggestion or uploads a revised SOP.
2. The system shows the Blueprint differences.
3. The owner approves; the system publishes the new version and moves open records safely.

## 8. External interface requirements

Swift Lab exposes a web user interface and connects to email, WhatsApp, a payment provider, an AI model service and spreadsheets.

### 8.1 User interfaces

- **IF-UI-01:** All screens shall work on screens from 360 px wide (phones) to desktop.
- **IF-UI-02:** The main screens are: SOP upload, clarifying questions, Blueprint editor, test space, task inbox, record timeline, portal, dashboards, insights, admin settings.
- **IF-UI-03:** Staff shall complete a routine task (open, act, submit) in no more than 3 taps or clicks from the inbox.
- **IF-UI-04:** The interface language is English in the MVP; text shall be stored for later translation.
- **IF-UI-05:** The interface shall meet WCAG 2.1 AA for contrast, keyboard use and screen-reader labels.

### 8.2 Software interfaces

| Interface | Purpose | Direction |
| --- | --- | --- |
| Email (SMTP sending, inbound parsing) | Notifications; creating records from emails | Both |
| WhatsApp Business API (optional plugin, later) | Requests, status updates, simple approvals | Both |
| Payment providers (Paystack, OPay; more later) | Payment links and payment confirmation webhooks | Both |
| LLM providers (Claude, OpenAI, Gemini, Subquadratic) via internal model gateway | SOP extraction, questions, agents, plain-language answers | Outbound |
| Google Sheets, Excel, CSV | Importing and exporting records | Both |
| Identity providers (Google, Microsoft) | Sign-in | Inbound |
| Swift Lab REST API and webhooks | Customer and partner integrations | Both |

### 8.3 Communication interfaces

All traffic shall use HTTPS with TLS 1.2 or higher. Webhooks shall be signed so receivers can verify them.

## 9. Non-functional requirements

The MVP must be fast on modest phones and connections, secure by default, and trustworthy in how its AI acts. Targets are MVP targets, to be confirmed during the pilots.

| ID | Category | Requirement | Target |
| --- | --- | --- | --- |
| NFR-PER-01 | Performance | Common pages (inbox, record, dashboard) load quickly on a 3G-quality mobile connection | Under 3 s for 95% of loads |
| NFR-PER-02 | Performance | Workflow actions (submit, approve) complete quickly | Under 1 s server time for 95% of actions |
| NFR-PER-03 | Performance | Plain-language questions return an answer | Under 10 s for 90% of questions |
| NFR-SCL-01 | Scalability | The platform supports the pilot load and early growth without redesign | 50 tenants, 2,000 users, 1 million events a month |
| NFR-AVL-01 | Availability | The platform is available during business use | 99.5% monthly uptime for the cloud-hosted pilot and live service |
| NFR-REL-01 | Reliability | No acknowledged action or event is lost | Zero data loss on committed writes |
| NFR-REL-02 | Backup | Data is backed up and can be restored | Daily backups kept 30 days, with an encrypted copy in a second cloud region; restore tested monthly |
| NFR-SEC-01 | Security | Data is encrypted in transit and at rest | TLS 1.2+; AES-256 at rest |
| NFR-SEC-02 | Security | Access follows least privilege; admin accounts use two-factor sign-in | 100% of admin accounts with 2FA |
| NFR-SEC-03 | Security | Tenant isolation is enforced at the data layer, not only in the interface | Verified by automated tests every release |
| NFR-SEC-04 | Security | Secrets and API keys are stored in a secrets manager, never in code | Checked in code review |
| NFR-PRV-01 | Privacy | Personal data processing follows the NDPA: lawful basis, data subject rights, breach notice | Data export and deletion per person on request |
| NFR-PRV-02 | Privacy | Tenant data is not used to train shared models or templates without explicit consent | Consent recorded per tenant |
| NFR-AI-01 | AI quality | Draft Blueprints are accurate enough to review, not rewrite | At least 85% of elements accepted without changes |
| NFR-AI-02 | AI safety | Agents never exceed their permissions or autonomy level | Zero unauthorised actions in pilot audit |
| NFR-AI-03 | AI transparency | Every AI output shows its source or is marked as a suggestion | 100% of generated elements |
| NFR-USA-01 | Usability | A process owner without technical training can go from SOP to a published system | Within 1 working day of effort |
| NFR-USA-02 | Usability | New staff users complete their first task without training | 80% succeed unaided in pilot testing |
| NFR-MNT-01 | Maintainability | The AI model provider can be changed without changing generated systems | Provider swap behind one internal service |
| NFR-OBS-01 | Observability | Platform errors, latency and AI costs are monitored per tenant | Alerts on error spikes and cost limits |
| NFR-CST-01 | Cost | AI and hosting cost per tenant stays within the pricing model | AI and hosting cost at most 25% of plan revenue (section 13.3) |

## 10. Data requirements

Swift Lab stores three kinds of data per tenant: Blueprints (how work should run), Swift Graph records (the business data) and events (what actually happened).

### 10.1 Core entities

| Entity | Key fields | Notes |
| --- | --- | --- |
| Tenant | id, name, industry, country, plan, data region | Root of isolation |
| User | id, tenant, name, email, phone, roles, status | Staff and external parties |
| Department | id, tenant, name, owner | Holds processes |
| Process | id, department, name, current Blueprint version, status | One per workflow |
| Blueprint version | id, process, version number, content (JSON), source SOP files, approved by, approved at | Immutable once approved |
| SOP document | id, tenant, file, uploaded by, uploaded at, extracted text | Kept for source links |
| Record | id, tenant, process, record type, state, fields (JSON), owner, created at | Generic record for generated record types |
| Person, Organisation, Order, Case, Document | Standard Swift Graph fields | Linked to records |
| Agent | id, process, name, goal, tools, autonomy levels, status | Generated from Blueprint |
| Event | see 10.3 | Append-only |
| KPI | id, process, name, formula, target, source rule | Generated from Blueprint rules |

### 10.2 Blueprint schema (proposed)

A Blueprint is a directed graph: **nodes** are the things that happen, **transitions** connect them, and conditions on transitions create branches and loops. Parallel work uses a split node and a join node.

**Node types**

| Type | Meaning | Key properties |
| --- | --- | --- |
| start | Where a process begins | trigger (form, email, WhatsApp, API, schedule) |
| task | Work a person does | role, form fields, SLA |
| approval | A person approves or rejects | approver role, rule, SLA, delegate |
| agent\_task | Work an AI agent does | agent, autonomy level, fallback role |
| decision | Exclusive branch: exactly one outgoing path is taken | conditions on outgoing transitions, default path |
| parallel\_split | Starts several paths at once | list of branches |
| parallel\_join | Waits for parallel paths | mode: all, any, or a number |
| wait | Pauses for a time or an event | duration, date field, or event name |
| subprocess | Runs another Blueprint | Blueprint id, input and output mapping |
| end | Process finishes | final state, outcome |

**Transitions** have a source, target, optional condition and label. A transition back to an earlier node is a loop and must carry a `loop` limit, so a record cannot cycle forever.

**Validation rules:** exactly one start node; every node reachable from start; every path reaches an end; every task, approval and agent task has a role or agent; every decision has a default path; every parallel split has a matching join; every loop has a limit and an action when the limit is reached; no agent\_task may sit on a payment step (nodes marked “payment”: true).

**Example: order to cash (shortened)**

```json
{
  "schemaVersion": "1.0",
  "process": { "id": "order_to_cash", "name": "Order to cash", "department": "Sales", "version": 3 },
  "roles": [
    { "id": "client", "name": "Client", "external": true, "source": "SOP 1.2" },
    { "id": "inside_sales", "name": "Inside Sales", "source": "SOP 2.1" },
    { "id": "sales_manager", "name": "Sales Manager", "source": "SOP 2.3" },
    { "id": "fulfilment", "name": "Fulfilment", "source": "SOP 4.1" },
    { "id": "finance", "name": "Finance", "source": "SOP 5.1" },
    { "id": "logistics", "name": "Logistics", "source": "SOP 6.1" }
  ],
  "recordTypes": [
    { "id": "order", "graphEntity": "Order", "fields": [
      { "id": "client", "type": "ref:Organisation", "required": true },
      { "id": "items", "type": "list:line_item", "required": true },
      { "id": "quote_total", "type": "money:NGN" },
      { "id": "discount_pct", "type": "percent" },
      { "id": "po_file", "type": "file" },
      { "id": "payment_terms", "type": "enum", "options": ["full_upfront", "instalments"] }
    ] }
  ],
  "nodes": [
    { "id": "rfq_in", "type": "start", "trigger": ["portal_form", "email"], "state": "rfq_received" },
    { "id": "draft_quote", "type": "agent_task", "agent": "quotation", "autonomy": 1, "fallbackRole": "inside_sales", "sla": "PT24H", "source": "SOP 3.2" },
    { "id": "quote_check", "type": "decision" },
    { "id": "manager_approval", "type": "approval", "role": "sales_manager", "sla": "PT8H", "source": "SOP 3.4" },
    { "id": "client_review", "type": "task", "role": "client", "form": ["approve_quote", "po_file"], "state": "quoted", "sla": "P7D" },
    { "id": "validate_po", "type": "agent_task", "agent": "po_validation", "autonomy": 0, "fallbackRole": "fulfilment" },
    { "id": "po_ok", "type": "decision" },
    { "id": "prepare", "type": "parallel_split" },
    { "id": "confirm_payment", "type": "task", "role": "finance", "payment": true, "state": "payment_confirmed" },
    { "id": "check_stock", "type": "task", "role": "fulfilment" },
    { "id": "ready", "type": "parallel_join", "mode": "all", "state": "ready_for_dispatch" },
    { "id": "deliver", "type": "task", "role": "logistics", "form": ["proof_of_delivery"], "state": "delivered" },
    { "id": "instalments", "type": "subprocess", "blueprint": "instalment_collection" },
    { "id": "closed", "type": "end", "state": "closed" }
  ],
  "transitions": [
    { "from": "rfq_in", "to": "draft_quote" },
    { "from": "draft_quote", "to": "quote_check" },
    { "from": "quote_check", "to": "manager_approval", "when": "order.quote_total > 5000000 or order.discount_pct > 5" },
    { "from": "quote_check", "to": "client_review", "default": true },
    { "from": "manager_approval", "to": "client_review", "when": "approved" },
    { "from": "manager_approval", "to": "draft_quote", "when": "rejected", "loop": { "max": 3, "onExceed": "escalate:sales_manager" } },
    { "from": "client_review", "to": "validate_po" },
    { "from": "validate_po", "to": "po_ok" },
    { "from": "po_ok", "to": "prepare", "when": "po.matches_quote" },
    { "from": "po_ok", "to": "client_review", "default": true, "label": "PO mismatch", "loop": { "max": 2, "onExceed": "case:inside_sales" } },
    { "from": "prepare", "to": "confirm_payment" },
    { "from": "prepare", "to": "check_stock" },
    { "from": "confirm_payment", "to": "ready" },
    { "from": "check_stock", "to": "ready" },
    { "from": "ready", "to": "deliver" },
    { "from": "deliver", "to": "instalments", "when": "order.payment_terms == 'instalments'" },
    { "from": "deliver", "to": "closed", "default": true },
    { "from": "instalments", "to": "closed" }
  ],
  "rules": [
    { "id": "sod_quote", "type": "segregation", "text": "The quote author cannot approve the same quote" }
  ],
  "exceptions": [
    { "id": "payment_overdue", "at": "confirm_payment", "after": "P7D", "routeTo": "fulfilment" }
  ],
  "metrics": [
    { "id": "quote_time", "from": "rfq_in", "to": "client_review", "target": "PT24H", "source": "SOP 3.2" },
    { "id": "payment_to_release", "from": "confirm_payment", "to": "ready", "target": "PT48H" }
  ],
  "sources": [{ "file": "Sales_SOP_v2.pdf", "uploadedAt": "2027-01-10" }]
}
```

Times use ISO 8601 durations (PT24H = 24 hours, P7D = 7 days). Conditions use a small, safe expression language over record fields, never free code. The values in the example are illustrative; the procurement pilot’s real limits are proposed in section 13.1.

### 10.3 Event record

| Field | Type | Description |
| --- | --- | --- |
| event\_id | UUID | Unique id |
| tenant\_id | UUID | Owning tenant |
| process\_id, blueprint\_version | UUID, integer | Which process version the event belongs to |
| record\_id | UUID | The record acted on |
| step\_id | string | Blueprint step, if any |
| actor\_type, actor\_id | person or agent, UUID | Who acted |
| action | string | For example created, transitioned, approved, rejected, commented, messaged |
| from\_state, to\_state | string | For state changes |
| started\_at, ended\_at | timestamp (UTC) | Duration of the step |
| outcome | string | Result or decision |
| metadata | JSON | Extra details, such as the channel used |

### 10.4 Retention

Proposed policy, to confirm with a Nigerian lawyer before launch. The tenant is the data controller and decides how long its business records must be kept; Swift Lab processes data on its behalf.

| Data | Proposed retention | Basis |
| --- | --- | --- |
| Tenant records, events, files | Life of the subscription, then a 90-day grace period for export, then permanent deletion (backups purged within a further 30 days) | Contract with the tenant; NDPA principle of keeping data no longer than needed |
| Optional paid archive | Read-only archive for tenants that must keep records longer, for example 6 years for company and financial records or 3 years for employee records | Tenant’s own legal duties: CAMA 2020 sets a 6-year period for company records; the Labour Act sets 3 years for employee records |
| Swift Lab’s own billing and invoices | 6 years | Nigerian company and tax record-keeping practice |
| Platform security logs | 12 months | Security investigation needs |

## 11. Acceptance criteria for the MVP

The MVP is accepted when all three pilot processes run live from SOP-generated systems and meet the checks below.

- [ ] All Must requirements in sections 4 to 6 pass their test cases
- [ ] Three pilot processes (procurement and sales, HR onboarding, IT helpdesk or customer service) are each generated from a real SOP
- [ ] For each pilot, at least 85% of Blueprint elements are accepted by the process owner without changes
- [ ] For each pilot, the system is published within 7 calendar days of receiving the SOP
- [ ] Each pilot runs for at least 4 weeks with staff using it weekly
- [ ] The procurement pilot completes at least one order from RFQ to final payment inside Swift Lab
- [ ] Every action in the pilots appears in the event log, and KPI dashboards show correct values against a manual check
- [ ] A pilot audit finds zero agent actions outside their permissions or autonomy levels, and a security test confirms the AI service cannot reach payment services, credentials or payment details
- [ ] A security review finds no critical or high issues open, including a tenant-isolation test
- [ ] At least two pilot organisations state in writing that they would pay for Swift Lab

## 12. Decisions and open issues

Four of the ten design questions are decided; the other six have proposals that need confirmation with pilot partners or advisers.

| # | Question | Decision or status |
| --- | --- | --- |
| 1 | Payment providers | Paystack and OPay first, behind one provider interface; more added later (FR-API-03) |
| 2 | LLM providers and cost | Claude, OpenAI, Gemini and Subquadratic through one model gateway, switchable per task, with per-tenant token budgets and small models for routine work (section 5.3.1) |
| 3 | Hosting | Containers everywhere: development on the founder’s laptop; pilots and live service on Google Cloud, AWS or Oracle Cloud |
| 4 | WhatsApp | Deferred; built later as an optional channel plugin based on demand (FR-CHN-04) |
| 5 | Procurement approval rules | Proposed in 13.1; confirm with the pilot company |
| 6 | Pilot organisations | Proposed in 13.2; confirm participation and process owners |
| 7 | Blueprint schema | Proposed in 10.2; refine while building the engine |
| 8 | Pricing model | Proposed in 13.3; test in Phase 0 interviews |
| 9 | Data retention | Proposed in 10.4; confirm with a Nigerian lawyer |
| 10 | Team and timeline | Proposed in 13.4 |

**Still open**

1. Confirm API access, pricing and assigned tasks for the Subquadratic LLM.
2. Choose the cloud provider (Google Cloud, AWS or Oracle Cloud) and region, weighing cost, speed from Nigeria, managed database options and NDPA rules on data stored outside Nigeria.
3. Confirm OPay’s merchant API access and fees for the pilot.

## 13. Pilot proposals

These proposals give the pilots a concrete starting point; every value is a placeholder to confirm with the people involved.

### 13.1 Procurement pilot: value limits and approval rules

| Rule | Proposed setting | Agent autonomy |
| --- | --- | --- |
| Quote approval | Up to ₦5m: Inside Sales sends. ₦5m to ₦20m: Sales Manager approves. Above ₦20m: Managing Director approves | Quotation Agent drafts only (level 1) |
| Discount | Up to 5%: Inside Sales. 5% to 10%: Sales Manager. Above 10%: Managing Director | No agent may grant a discount |
| Minimum margin | Quotes below a set gross margin (for example 15%) need Sales Manager approval | Agent flags low margin |
| PO validation | Items, quantities, prices and terms must match the approved quote exactly; any mismatch creates an exception case | PO Validation Agent compares and flags (level 0) |
| Order release, full payment | Release only after Finance confirms payment in full | No AI. Payment provider confirmation matched by rule; a Finance person confirms |
| Order release, instalments | Release after the agreed down payment (for example 50%) and Finance Manager approval for clients with good payment history | No AI. Finance Manager decides |
| New clients | Full payment before release for the first order | Rule, no override by agents |
| Instalment reminders | 3 days before due; on the due date; 3 days overdue escalate to Fulfilment; 14 days overdue escalate to Sales Manager and Finance | No AI. Rules engine sends reminders and escalations on a fixed schedule |
| Segregation of duties | The quote author cannot approve the same quote; Sales cannot confirm payments | Enforced by the runtime (FR-RUN-03) |

### 13.2 Pilot organisations

| Pilot process | Suggested organisation | Suggested process owner | Why it fits |
| --- | --- | --- | --- |
| Procurement and sales | Pilot A (procurement and sales) | Head of Sales or Fulfilment Manager | Runs the RFQ-to-payment flow in section 7; direct access to the real team |
| Customer service and order tracking | Pilot B (customer service) | Operations or Customer Service Lead | Delivery tracking and “where is my order?” requests suit the CSM template |
| HR onboarding | Pilot C (HR onboarding) | Programme Coordinator | Onboarding volunteers and instructors is a clear, repeatable process with low risk |

Before a pilot starts, each organisation should approve it in writing, and Pilot A (procurement and sales) should confirm that using its processes and data in Swift Lab is allowed. A fallback for any pilot is a small company from your network with a written SOP.

### 13.3 Pricing model

A free entry point, then plans by number of departments, users and agent actions. Prices are starting hypotheses in naira, to test in Phase 0.

| Plan | Monthly price | Departments | Users | Agent actions a month | Includes |
| --- | --- | --- | --- | --- | --- |
| SOP Health Check | Free | 1 SOP | 1 | Blueprint draft only | Draft Blueprint and gap report; no live system |
| Starter | ₦25,000 | 1 | 10 | 500 | Generated system, portal, email, basic KPIs |
| Growth | ₦75,000 | 3 | 30 | 3,000 | Starter plus SOP vs reality, plain-language questions, payment integration |
| Business | ₦200,000 | Unlimited | 100 | 10,000 | Growth plus predictive agents, API, audit exports, priority support |
| Enterprise | Custom | Unlimited | Custom | Custom | Dedicated hosting, custom integrations, SLA |

**Add-ons:** extra users at ₦2,000 each a month; extra agent-action packs; WhatsApp plugin billed at message cost plus a margin; paid setup help for complex SOPs. Annual payment gets two months free.

**Cost rule:** AI and hosting cost per tenant should stay at or below 25% of its plan revenue. Token budgets per plan (FR-LLM-04) enforce this.

### 13.4 Team and timeline

**Suggested core team**

| Role | Responsibility | Commitment |
| --- | --- | --- |
| Founder and backend lead (you) | Product, architecture, backend, workflow engine, integrations | Part-time until your degree ends in August 2027, then full-time |
| Full-stack developer | Blueprint editor, portal, dashboards | Full-time or long-term contract |
| AI engineer | Model gateway, SOP extraction, agents, evaluation | Part-time or contract |
| UI/UX designer | Screens, usability testing with pilot users | Part-time |
| Advisers | A lawyer for NDPA and contracts; an ISO or operations consultant | As needed |

**Suggested timeline** (starting January 2027, about 10 months to a validated MVP):

1. **Discovery, January to mid-February 2027 (6 weeks).** Collect SOPs, confirm pilots, test pricing, finalise this SRS.
2. **Core engine, mid-February to June 2027 (about 18 weeks).** Tenant setup, SOP intake, clarifying questions, Blueprint editor, generator, runtime, model gateway, event log, email channel.
3. **Pilots, July to September 2027 (12 weeks).** Procurement first, then customer service and HR onboarding; Paystack and OPay integration; weekly fixes.
4. **Data layer and hardening, October to November 2027 (8 weeks).** KPIs, SOP vs reality, plain-language questions, security review, acceptance tests (section 11).

The timeline assumes the founder plus at least one full-time developer. Working alone, expect roughly twice as long, or a smaller first pilot.
