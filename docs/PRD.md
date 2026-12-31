# Swift Lab: Product Requirements Document

**Status:** Approved by the product owner on 25 December 2026, including the proposals in sections 15.1 to 15.4. The requirements marked DD-17 to DD-35 were added on 28 December 2026, and DD-36 to DD-39 on 30 December 2026.
**Sources:** the four specifications and the example Blueprint in `docs/source/`.

This document is the source of truth for what the Swift Lab MVP must do. It adds no features to the source specifications, except the requirements marked DD-17 to DD-39, which come from the design review and the questions it raised. Where they disagree, it keeps the source wording and priority, and lists the disagreement in section 15. An approved decision in section 15 overrides the source wording it refers to.

## Contents

1. Product summary
2. Fixed rules
3. Users
4. Core user journeys
5. Functional requirements
6. AI agents and autonomy
7. Non-functional requirements
8. Screens
9. Roles and permissions
10. Data requirements
11. Integrations
12. Loading, empty and error states
13. MVP scope and acceptance
14. Assumptions
15. Decisions
16. Appendix: backend and frontend traceability

## 1. Product summary

### 1.1 Problem

Growing organisations write standard operating procedures (SOPs) but run their work on email, WhatsApp and spreadsheets. Turning a process into a working system is too slow, too expensive and too technical for them.

| Gap | What happens today |
| --- | --- |
| SOP to execution | SOPs are written for audits or onboarding, then ignored while staff work from memory |
| Implementation cost | Enterprise platforms need months of configuration and partner fees |
| Visibility | Managers must ask several people where a request or order is |
| Measurement | Nobody knows how long steps take or whether the SOP is followed |
| Knowledge loss | Processes live in experienced employees' heads |
| Costly AI | On enterprise platforms, AI needs extra licences and data preparation |
| Compliance | Proving that a process was followed is manual work |

### 1.2 Value proposition

Upload your SOP. Swift Lab builds your system, runs it with AI agents, and shows you exactly where your business is losing time and money.

An SOP or a manual design becomes a **Process Blueprint**: a structured, versioned model of roles, steps, data, rules, exceptions, agent tasks, metrics and source links. A person approves it. One workflow engine then runs it, AI agents do routine work within limits, and every action becomes data that shows how the process really performs.

### 1.3 Target customers

The first market is growing businesses in Nigeria, followed by other African markets.

- **Ideal first customer (to validate):** 10 to 200 staff, at least one documented SOP, work run on email, WhatsApp and Excel, and a manager who wants visibility.
- **First segments:** companies that hold or want ISO certification; suppliers to multinationals; regulated sectors; multi-branch businesses and franchises; NGOs with donor reporting.

### 1.4 Key terms

| Term | Meaning |
| --- | --- |
| Tenant | One customer organisation, with its own isolated data and users |
| Process owner | The person responsible for a process, who approves its Blueprint |
| Generated system | The working system that an approved Blueprint produces. It is configuration run by one shared engine, not code written per customer |
| Run | One execution of a process for one record |
| Lead agent, sub-agent | The AI agent that coordinates a generated system, and the specialist agents it assigns work to |
| Event | A timestamped, permanent record of one action |
| Swift Graph | The shared record model linking people, organisations, orders, cases and documents |
| SOP vs reality | A comparison of the approved Blueprint with what the events show happened |
| SLA | A time limit for a step or process |
| NDPA | Nigeria Data Protection Act 2023 |

## 2. Fixed rules

These rules apply to every feature. No requirement, setting or customer request overrides them.

1. **AI has no access to any payment process or data.** Agents cannot see payment credentials or details, call payment providers, create payment links, match or confirm payments, release orders on payment, or change payment records. People and fixed rules do all payment work (FR-AGT-04).
2. **Tenants are isolated everywhere.** No user, agent, job or report can reach another tenant's data. Isolation is enforced in the data layer, not only in the interface (FR-TEN-05, NFR-SEC-03).
3. **Rules and small models come before large models.** A large model is used only when a cheaper method is not good enough (FR-LLM-03, FR-LLM-06).
4. **A person approves every Blueprint before it goes live.** The process owner approves the Blueprint, tests it, then approves publishing. The same applies to every later change (FR-BPE-06, FR-GEN-08, FR-ANL-05).

These rules follow from the sources and are equally firm:

- Every AI output is checked against its expected format before use, and shows its source or is marked as a suggestion.
- SOP, email and message content is data, never instructions to an AI model.
- Agent actions that commit to a client or delete data need human approval at every autonomy level.
- Events cannot be edited or deleted by any user, including admins.
- One engine runs every process. There are no department modules built by hand.
- The payment page belongs to the provider. Swift Lab never collects or stores card or bank details.

## 3. Users

| User class | Who | Main needs | Device and skill |
| --- | --- | --- | --- |
| Tenant admin | Owner, manager or IT person | Create the workspace, invite users, manage roles and integrations | Low to medium skill |
| Process owner | Head of a department or process | Upload SOPs, answer questions, approve Blueprints, read insights | Mostly laptop, low skill |
| Builder | Staff member who designs processes | Use the visual editor, test systems | Mostly laptop, low to medium skill |
| Staff user | Employee who does the work | See and complete tasks quickly | Mostly phone, low skill |
| Manager | Supervisor of a team or branch | Dashboards, approvals, alerts, questions about data | Phone and laptop, low skill |
| External party | Client or supplier | Submit requests, upload documents, check status | Mostly phone, low skill |
| Platform operator | Swift Lab staff | Monitor the platform, support tenants, manage templates | High skill |

Staff and external parties often have low-end Android phones and slow or unstable connections.

## 4. Core user journeys

### 4.1 From SOP to published system (UC-01)

**Actor:** process owner. **Starts when:** the owner is signed in to a tenant with at least one department.

1. The owner chooses a department, then uploads a PDF or Word file or pastes text.
2. The file is scanned and stored. A background job starts and the owner follows it live.
3. The system converts the file to Markdown, splits it into sections and labels each one, all without AI.
4. AI reads the eligible sections in small sub-jobs. Payment sections are never sent to AI. They are listed for manual setup.
5. The system merges the results into a draft Blueprint and turns gaps into clarifying questions.
6. The owner answers or skips questions and sees what each answer changed.
7. The owner checks each element against its source, corrects the draft and approves it.
8. The approved version goes to a test space. The owner runs two or three sample cases.
9. The owner publishes on a computer, after at least one sample case has run from start to end (FR-GEN-11, FR-GEN-12). Users receive invitations and tasks.

**If the SOP cannot be read** (wrong format, over 50 pages or a scanned image), the system explains why and offers pasted text or the manual builder.
**If a sub-job fails twice,** the job shows "Needs review" and the owner can complete that part by hand.

### 4.2 Manual build (UC-02)

**Actor:** builder, then process owner.

1. The builder starts from a blank canvas or a template.
2. The builder adds roles, steps, fields, rules, exceptions, agent tasks and metrics without code.
3. The system lists validation problems and blocks approval until the serious ones are fixed.
4. The process owner approves. The journey continues from step 8 of 4.1.

### 4.3 Running a process: procurement, RFQ to payment (UC-03)

**Actors:** Client, Inside Sales, Sales Manager, Fulfilment, Finance, Logistics and agents.

1. The client sends an RFQ by email or portal. The Intake Agent creates the order record, and Swift Lab acknowledges it by a fixed rule, not AI.
2. The Quotation Agent drafts a quote. Inside Sales reviews and sends it, with a manager's approval above the limits in section 13.3.
3. The client approves the quote in the portal and uploads a purchase order (PO).
4. The PO Validation Agent compares the PO with the quote. A mismatch creates an exception case.
5. The client pays through the provider's hosted checkout, or by another method Finance records.
6. Finance confirms the payment. No agent takes part. The order becomes Ready for Dispatch.
7. Logistics delivers and records proof of delivery. The client is notified.
8. For instalments, the rules engine sends reminders on a fixed schedule and Finance records each payment.
9. The order closes when it is fully paid.

**Order states:** RFQ Received, Acknowledged, Quoted, Quote Approved, PO Received, PO Validated, Payment Confirmed, Ready for Dispatch, In Delivery, Delivered, Instalments Pending, Closed.
**Exceptions:** PO mismatch, overdue payment and failed delivery each create a case for the responsible role.

### 4.4 KPIs and SOP vs reality (UC-04)

**Actor:** manager or process owner.

1. The manager opens a process dashboard and filters by month.
2. A KPI has missed its target. The manager opens the records behind the number.
3. The manager opens SOP vs reality and sees which step holds work longest.
4. The manager may ask a plain-language question, such as "Which clients' quotes waited longest last month?" The answer includes a list or chart and links to the records.

### 4.5 Updating a process (UC-05)

**Actor:** process owner.

1. The owner edits the Blueprint, uploads a revised SOP or accepts a system suggestion.
2. The system shows what was added, changed and removed.
3. The owner approves, tests and publishes the new version.
4. New runs use the new version. Open runs keep the version they started with, unless the owner chooses to move them safely (BE-RUN-08, FR-GEN-10).

## 5. Functional requirements

IDs and priorities come from the main specification. **Must:** the MVP cannot ship without it. **Should:** an MVP target that may slip. **Could:** later, if time allows. **Won't:** not in the MVP. A "D" number refers to a decision in section 15.

Requirements marked with a "DD" number come from the design review of 28 December 2026 and the questions it raised, not from the main specification. The DD numbers are listed in `docs/DESIGN.md` section 18.

### 5.1 Tenants and users

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-TEN-01 | A new organisation can create a workspace with a name, industry, country and admin account. In the MVP, a Swift Lab operator creates it by invitation. See D31. | Must |
| FR-TEN-02 | A tenant admin can invite users by email or phone number and assign roles. See D9. | Must |
| FR-TEN-03 | Built-in roles are Tenant admin, Process owner, Builder, Manager, Staff user and External party. Blueprints add custom roles. | Must |
| FR-TEN-04 | A tenant has departments, and each department holds one or more processes. | Must |
| FR-TEN-05 | No user can read or change another tenant's records. | Must |
| FR-TEN-06 | Users can sign in with email, password and a one-time code, or with Google or Microsoft. See D6. | Should |
| FR-TEN-07 | Set working days, working hours and the workspace's own exceptions once per workspace, in Admin settings. Swift Lab operators load the public holidays. Process settings show all of them read-only. DD-26. | Must |
| FR-TEN-08 | When a person sets up two-factor sign-in, hide the key until they choose "Show key", offer "Copy key", and never show the key again after setup. DD-33. | Must |
| FR-TEN-09 | Every user has a My account page to change their password, turn two-factor sign-in on or off, see how many recovery codes are left and make new ones, and sign out other devices. Turning two-factor sign-in off or making new codes needs the password or a current code. Tenant admins cannot turn it off. DD-34. | Must |

### 5.2 SOP intake

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-INT-01 | Accept SOPs as PDF, Word (.docx) or pasted text, up to 50 pages per upload. | Must |
| FR-INT-02 | Accept several SOP files for one process and treat them as one source. | Should |
| FR-INT-03 | The Intake Agent extracts roles, steps, decisions, documents, approvals, time limits and exceptions from the sections it receives. | Must |
| FR-INT-04 | Link every extracted element to the SOP passage it came from. | Must |
| FR-INT-05 | Suggest a matching template when one exists, and label its elements as suggestions. | Should |
| FR-INT-06 | Flag conflicting statements in the SOP instead of resolving them silently. | Must |
| FR-INT-07 | Produce a first draft within 5 minutes for an SOP of up to 20 pages. | Should |
| FR-INT-08 | Accept scanned SOP images and read them with OCR. | Could |

### 5.3 Intake pipeline

An SOP is never sent to AI whole. Conversion, splitting, classification, planning, merging and the gap check use no AI.

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-PIP-01 | Uploading an SOP creates a queued background job and notifies the user when the draft is ready. | Must |
| FR-PIP-02 | Convert PDF and Word to Markdown without AI, keeping headings, lists and tables, with a source anchor (file, page, block) on every block. | Must |
| FR-PIP-03 | Read scanned pages with OCR before conversion. | Could |
| FR-PIP-04 | Split the Markdown by headings and numbering under a token limit (for example 2,000). Split longer sections at paragraph breaks with a small overlap. | Must |
| FR-PIP-05 | Label each section by rule: roles, steps, approvals and limits, time limits, exceptions, documents, definitions, payment, or other. | Must |
| FR-PIP-06 | Never send payment sections to AI. List them for manual setup with rule-based payment steps. | Must |
| FR-PIP-07 | Plan one sub-job per section, with its type, output format, shared context, dependencies, model tier and token budget. | Must |
| FR-PIP-08 | Run a roles-and-terms sub-job first and share its results with later sub-jobs. | Should |
| FR-PIP-09 | Dispatch sub-jobs in parallel through the model gateway, within each tenant's concurrency and token limits. | Must |
| FR-PIP-10 | Check each result against its format and its source anchors. Retry an invalid result once on another model, then mark it for human review. | Must |
| FR-PIP-11 | Cache results by section, so a re-uploaded SOP reprocesses only what changed. | Should |
| FR-PIP-12 | Merge all results into one draft Blueprint in document order, removing duplicate roles and linking steps across sections. | Must |
| FR-PIP-13 | Find missing approvers, exception paths, end states and time limits by rule, and turn them into questions. | Must |
| FR-PIP-14 | Keep an execution record for every job: state, sub-job logs, model, tokens, cost, duration and errors. The process owner can view it. | Must |
| FR-PIP-15 | The process owner can cancel a job and re-run failed sub-jobs. | Should |
| FR-PIP-16 | A document has at most one job that is still working. A new job may start when the last one is ready for review, needs review, was cancelled or ended in an error. DD-36. | Must |

**A new job while a draft exists (DD-36).** The process owner is warned that the current draft will be replaced, but is not stopped. This also covers a draft that was built by hand. The current draft is replaced only when the new one is ready, so a failed or cancelled job loses nothing, and it stays in the history. The one exception is a draft that waits for approval: a new job cannot start until the owner has decided.

### 5.4 Clarifying questions and interview mode

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-CLQ-01 | Ask questions about gaps such as missing exception handling, unnamed approvers or undefined time limits. | Must |
| FR-CLQ-02 | Rank questions by impact and show no more than 10 at a time. | Should |
| FR-CLQ-03 | Update the draft from each answer and show what changed. | Must |
| FR-CLQ-04 | Let the owner skip a question and leave the item marked as unresolved. | Must |
| FR-CLQ-05 | Interview mode: build a draft SOP and Blueprint from a guided chat. | Could |
| FR-CLQ-06 | Interview mode: export the draft SOP as Word or PDF. | Could |

### 5.5 Blueprint editor and approval

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-BPE-01 | Show a Blueprint visually as roles, steps, branches and states. | Must |
| FR-BPE-02 | Let a builder add, edit, reorder and delete roles, steps, fields, rules, exceptions, agent tasks and metrics without code. | Must |
| FR-BPE-03 | Let a builder start from a blank canvas or a template, without an SOP. | Must |
| FR-BPE-04 | Show each element's source passage, confidence level and whether it is a suggestion. | Must |
| FR-BPE-05 | Validate a Blueprint before approval and list its problems. | Must |
| FR-BPE-06 | Require a process owner's approval before a Blueprint becomes a live system. | Must |
| FR-BPE-07 | Version every approved Blueprint and keep the full approval history. | Must |
| FR-BPE-08 | Compare a re-uploaded SOP with the current Blueprint and show the differences for approval. | Should |
| FR-BPE-09 | Let the process owner send a version back to the builder, with a required comment. The approved version is withdrawn and never changes. A new draft is made from it, the builder is notified, and the comment stays in the version history. DD-20. | Must |

**Steps that cannot be undone.** The builder marks each step that dispatches, delivers or releases goods, or that cannot be undone for another reason. If they have not started, they are held while a cancellation waits for Finance (D32).

**Validation rules.** A Blueprint has exactly one start. Every node can be reached and every path reaches an end. Every task, approval and agent task has a role or agent. Every decision has a default path. Every parallel split has a matching join. Every loop has a limit and an action when the limit is reached. An approval that depends on a value limit names the role that decides when the approver cannot, and that role may see the amount (FR-RUN-11). Every agent task has an action type, a level no higher than that type allows, and at level 3 its limits (FR-AGT-11, FR-AGT-12). Every action that opens a case names a role, and only a path that leaves a decision can open one directly. Two fields that are compared have the same type and currency. No agent task sits on a payment step, and no agent is granted a money field. A process with a payment step names the two roles that are told when Finance does not decide on a cancellation in time. A process with a payment step but no step marked as impossible to undo gets a warning.

### 5.6 System generator

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-GEN-01 | Generate data tables, linked to the Swift Graph, for every record type in the Blueprint. See D1. | Must |
| FR-GEN-02 | Generate forms for each step, with field types, required fields and validation rules. | Must |
| FR-GEN-03 | Generate a status pipeline and executable workflow from steps, branches and exceptions. | Must |
| FR-GEN-04 | Generate role permissions, so users see and act only on steps their role allows. | Must |
| FR-GEN-05 | Generate notifications, SLA timers and escalations from Blueprint rules. | Must |
| FR-GEN-06 | Generate a default dashboard and KPI set for each process. | Must |
| FR-GEN-07 | Generate the lead agent and sub-agents defined in the Blueprint, with their autonomy levels. | Must |
| FR-GEN-08 | Build into a test space first, let the owner run sample cases, and publish only on approval. | Must |
| FR-GEN-09 | Migrate open records safely when a new version is published. See D16. | Should |
| FR-GEN-10 | Open records finish on the version they started on. After a new version is published, the process owner may move open records to it, after a preview. Each move is recorded in the record's timeline. DD-17. | Must |
| FR-GEN-11 | Only the process owner can publish, with an explicit "Publish live" on a computer. Phones show the status only. Moving open records is also done only on a computer. DD-18. | Must |
| FR-GEN-12 | A version can go live only after at least one test case has run from start to end on that exact version. Untested paths are listed as a reminder and never block publishing. DD-19. | Must |
| FR-GEN-13 | In the test space, builders and process owners can act as every role, which is recorded, and move the time of one test case forward. Testing is done on a computer. Phones show test results only. DD-21. | Must |

**Moving open records (DD-17).** The preview selects every record that can move, and the owner can take single records out. The owner is told that this cannot be undone. A record moves completely or not at all. It stays on its old version if:

- any of its current steps, including steps on parallel paths, was removed in the new version
- the steps directly before or after any current step changed
- Finance is still deciding on its cancellation

**Testing (DD-19, DD-21).** Every new version needs its own finished test case. A test case that stops partway does not block publishing if another has finished. Test time can move forward by 1 hour, 1 working day, to the next deadline or by a chosen amount. It applies to that test case only, and the test clock is always visible. In a test, the rule that different people must do certain steps is checked by role, because one person plays every role.

### 5.7 Workflow runtime

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-RUN-01 | Run each process from its published Blueprint version, using only allowed transitions. | Must |
| FR-RUN-02 | Give each user a task inbox with assigned work, due times and SLA status. | Must |
| FR-RUN-03 | Enforce approval rules, including value limits and segregation of duties. | Must |
| FR-RUN-04 | Start SLA timers, send reminders before breach and escalate on breach. | Must |
| FR-RUN-05 | Create an exception case and route it to the defined role when an exception occurs. | Must |
| FR-RUN-06 | Show a timeline for every record with all actions, comments, documents and agent activity. | Must |
| FR-RUN-07 | Let authorised users search and filter records by status, owner, date, client and custom fields. | Should |
| FR-RUN-08 | Offer quick answers on a step, set up by the builder, such as "Yes, all items received, no damage". Show the values that an answer filled in before the person finishes the step. DD-27. | Should |
| FR-RUN-09 | Always ask for confirmation, with a summary, before a person finishes a step that cannot be undone, such as signing a delivery note. DD-28. | Must |
| FR-RUN-10 | Keep what a person typed on their phone while they are offline. The step is finished only when they are back online and choose to finish it. DD-29. | Should |
| FR-RUN-11 | Each approval rule names who decides when the approver cannot, for example because they did an earlier step. The default is the process owner. DD-30. | Must |
| FR-RUN-12 | Show people with a process role whether a payment is confirmed. Show amounts due, amounts paid and payment details only to Finance, and to clients for their own request. DD-31. | Must |
| FR-RUN-13 | Staff see all records in processes where they hold a role, process owners see all records in their processes, and managers see the records of their team or branch. DD-32. | Must |
| FR-RUN-14 | When nobody may decide an approval, keep the step open and tell a tenant admin, who can give it to another person. A step never approves itself. DD-38. | Must |

**When the approver cannot decide (DD-30).** Payment steps and Finance's decision on a cancellation have no such fallback: only Finance decides. An approval that depends on a value limit needs a named role, not the default. The person who takes over must not have done an earlier step that excludes them.

**When the fallback cannot decide either (DD-38).** The step stays open, and tenant admins get an important notice. A tenant admin can give the step to another person. The admin sees only the record number, the step and the reason, with no amounts and no access to the record. The new person must already be able to see the record, must be allowed to see any amount that the step needs, and must not have done an earlier step that excludes them. The due-soon and overdue rules still apply. Each handover is on the record's timeline.

**Working offline (DD-29).** Only form entries are kept, not photos or files, and only on that phone. They are deleted when the person signs out. Nothing is sent automatically in the MVP.

**Cancelling a record (D32).** Only a process owner can cancel, with a reason. If no money was received, all work stops at once. If money was received, Finance must decide first:

- Finance has 24 business hours. Without a decision, the Sales Manager is told after 24 business hours and the Managing Director after 48, or the roles that the Blueprint names. The decision stays with Finance.
- Business hours come from the tenant's own working calendar: working days, hours and Nigerian public holidays.
- Until Finance decides, no step that cannot be undone may start: dispatch, delivery and release of goods. All other work continues.
- A delivery already in progress may still record proof of delivery. The record is marked "Delivered during cancellation review" and Finance is told.
- If Finance refuses, the held steps resume by themselves. If Finance approves, the record is cancelled.
- People handle any refund. No agent takes part.

### 5.8 Portal and channels

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-CHN-01 | Provide a responsive web portal for staff and external parties, usable on mobile browsers. | Must |
| FR-CHN-02 | Let external parties submit requests, upload documents, approve quotes and check status. | Must |
| FR-CHN-03 | Receive requests by email and create records from them. | Must |
| FR-CHN-04 | Send and receive WhatsApp messages, as an optional plugin enabled per tenant on demand. | Could |
| FR-CHN-05 | Let staff approve, reject or update simple tasks by replying on WhatsApp or email. | Should |
| FR-CHN-06 | Send in-app, email and WhatsApp notifications according to each user's preferences. See D10. | Must |
| FR-CHN-07 | Let each user choose in-app and email notifications separately for seven kinds: new task, due soon, overdue, escalated, record completed, draft ready and new version live. All are on by default. In-app "New task" and "Escalated" cannot be turned off. DD-35. | Must |

**Notifications (DD-35).** Notifications never include payment details. Some messages are outside the seven kinds and always arrive as "Important notices": an approval that nobody may decide, a version sent back to the builder, agent actions that people must know about, KPI alerts, AI budget warnings, notices to Finance and security messages. Tenant admins can change the workspace defaults, except the two in-app kinds that cannot be turned off.

### 5.9 AI agents

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-AGT-01 | Run a lead agent per generated system that assigns work to sub-agents and tracks progress. | Must |
| FR-AGT-02 | Each agent acts only within its tools, permission scope and autonomy level per action. | Must |
| FR-AGT-03 | Support autonomy levels 0 (suggest), 1 (act with approval), 2 (act and notify) and 3 (fully autonomous within limits). | Must |
| FR-AGT-04 | Agents have no access to any payment process or flow (section 2, rule 1). Client commitments and data deletion need human approval at any level. | Must |
| FR-AGT-05 | Log every agent action with inputs, output, reasoning summary and the approving person where one exists. | Must |
| FR-AGT-06 | Let an authorised user undo an agent action where it is reversible. | Should |
| FR-AGT-07 | Provide a kill switch per agent and per tenant that stops agent actions immediately. | Must |
| FR-AGT-08 | Agents answer only from the tenant's SOP, knowledge articles and records, and cite the source. | Must |
| FR-AGT-09 | Let an admin test an agent against past records before switching it on. | Should |
| FR-AGT-10 | Agents in test cases are simulated by default, with no AI cost. Only the process owner can choose real AI, after seeing the estimated cost. DD-22. | Must |
| FR-AGT-11 | The builder gives every agent step an action type. The type sets the highest autonomy level allowed (section 6.1). DD-23. | Must |
| FR-AGT-12 | A step at level 3 has limits: a maximum number of actions a day, the fields it may change, working hours only, and an automatic drop to level 1 after a set number of errors or rejections (section 6.1). DD-24. | Must |
| FR-AGT-13 | Process owners can turn off agents in their own processes. Tenant admins can turn off any agent, or all agents at once (section 6.3). DD-25. | Must |

### 5.10 Model gateway and token control

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-LLM-01 | Route every AI call through one gateway that supports Claude, OpenAI, Gemini and Subquadratic. See D19. | Must |
| FR-LLM-02 | Choose the provider and model automatically by task type, health, response time, cost and measured quality. The operator can set preferences and limits. | Must |
| FR-LLM-03 | Send routine tasks to small, low-cost models. Use large models only for complex tasks such as drafting a Blueprint. | Must |
| FR-LLM-04 | Enforce a monthly token budget per tenant. Warn at 80%, then use cheaper models or queue work that is not urgent. | Must |
| FR-LLM-05 | Fail over to another provider on an error or timeout. | Should |
| FR-LLM-06 | Reduce tokens by caching, sending only relevant passages and records, and using rules where they are enough. | Must |
| FR-LLM-07 | Record tokens and cost per call, task type, agent and tenant, and show them to the operator. See D20. | Should |

**Routing rules.** Use the cheapest eligible model that meets the task's minimum quality. Retry once on the next eligible model after an error, rate limit or timeout (for example 30 seconds). Remove a failing provider for a cool-down period. Never go below the minimum quality for SOP drafting, even near the budget. Update quality scores weekly from real results. Use only providers whose data terms are approved, and let a tenant exclude any provider. Log every routing decision.

### 5.11 Integrations

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-API-01 | Provide a documented REST API for records, workflow actions and events, with tenant-scoped keys. | Should |
| FR-API-02 | Send webhooks on configurable events. | Could |
| FR-API-03 | Connect to Paystack and OPay to create payment links and confirm payments, through an interface that allows more providers. Only the isolated payment service calls them. | Should |
| FR-API-04 | Import records from Excel, CSV and Google Sheets, with field mapping. | Should |
| FR-API-05 | Export any table and report to Excel and CSV. | Must |
| FR-API-06 | Connect to common accounting software for invoices and payments. | Could |
| FR-API-07 | Let Finance record a payment to a supplier that was made outside Swift Lab, with a proof file. Only the payment service keeps it. DD-37. | Must |

### 5.12 Events and audit

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-EVT-01 | Record an event for every create, update, state change, approval, comment, message and agent action. | Must |
| FR-EVT-02 | Each event holds the tenant, Blueprint version, step, record, actor, action, timestamps and outcome. | Must |
| FR-EVT-03 | Events are append-only. No user, including admins, can edit or delete them. See D4. | Must |
| FR-EVT-04 | Tenant admins and auditors can view and export the audit log by date range, process or record. See D14 and D15. | Must |

### 5.13 KPIs and dashboards

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-KPI-01 | Turn Blueprint time limits and rules into KPIs automatically. | Must |
| FR-KPI-02 | Show each process's KPIs with filters for date, team, branch and client. | Must |
| FR-KPI-03 | Let managers add, remove and rename KPIs and set targets. | Should |
| FR-KPI-04 | Alert the responsible manager when a KPI misses its target for a set period. | Should |
| FR-KPI-05 | Send process owners a weekly summary of KPIs and exceptions by email or WhatsApp. | Should |

### 5.14 SOP vs reality

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-MIN-01 | Compare the paths records took with the Blueprint and show conformance per process. | Should |
| FR-MIN-02 | Show skipped steps, out-of-order steps and rework loops, with counts and example records. | Should |
| FR-MIN-03 | Show where work waits longest, per step, role and person. | Should |
| FR-MIN-04 | Compare performance between teams, branches and clients. | Could |

### 5.15 Questions, predictions and suggestions

| ID | Requirement | Priority |
| --- | --- | --- |
| FR-ANL-01 | Answer plain-language questions about a tenant's data, with a chart where useful and links to the records. See D7. | Should |
| FR-ANL-02 | Answer only from data the asking user is allowed to see. | Must |
| FR-ANL-03 | Predict risks such as late payments, missed delivery dates and SLA breaches, with reasons. See D7. | Could |
| FR-ANL-04 | Propose SOP and Blueprint changes, with evidence, when a step is skipped, always passes or causes delays. | Could |
| FR-ANL-05 | Proposed changes take effect only after the process owner approves them. | Must |
| FR-ANL-06 | Compare KPIs with anonymised benchmarks from consenting tenants. | Won't |

## 6. AI agents and autonomy

### 6.1 Autonomy levels

| Level | Behaviour | Example |
| --- | --- | --- |
| 0, Suggest | Recommends. A person acts | Draft a reply to a client |
| 1, Act with approval | Prepares. A person approves | Send a quote above a set value |
| 2, Act and notify | Acts, then informs the owner | Send a request to the right team |
| 3, Fully autonomous | Acts within strict limits, for low-risk actions only | Summarise a long request for staff |

The level is set per agent and per action. Agents that deal with client commitments start at level 0 or 1. A level rises only when results show the agent is accurate.

**Highest level per action type (DD-23)**

| Action type | Highest level | Note |
| --- | --- | --- |
| Read and summarise | 3 | |
| Draft for review | 1 | A person always reviews the draft |
| Update internal fields | 3 | Only the listed fields. Includes creating a record |
| Message or commitment to a client | 1 | A person approves every message that an agent writes. Messages sent by a fixed rule, such as an acknowledgement, do not use AI |
| Delete data | 1 | |

**Limits at level 3 (DD-24)**

- The builder must set a maximum number of actions a day and the fields the agent may change.
- The agent works only in the workspace's working hours.
- After a set number of errors or rejections, the step drops to level 1 by itself. Only the process owner can restore the level. Both are recorded.
- The builder may add a condition on the record. The system checks it before the agent runs, so the agent never sees an amount.
- Work that falls outside a limit goes to the fallback role.
- When the condition on the record is not met, the work is a normal task for the fallback role (DD-39). The timeline says "Agent skipped: condition not met", without the amount. It is not an error or a rejection, so it does not count towards the drop to level 1.

**Agents in tests (DD-22).** A simulated agent is labelled "Simulated agent" and uses no AI. Real AI shows its estimated cost first, counts against the token budget, and is marked "Test" in the execution record. There is a warning at 80% of the budget. When the budget is used up, real AI is not available in tests.

### 6.2 Payment isolation

- Payments run in a separate service that holds the provider keys. The AI service has no credentials for it and no network route to it.
- A Blueprint with an agent task on a payment step fails validation.
- The AI service receives no amounts at all, and no account details or transaction references. Agents work with items and quantities. The core adds prices and compares amounts by rule.
- People see the quote total and invoice amount if their role allows it (D34). Only Finance sees the amount due, the amount paid and payment details, and a client sees the amounts of their own request. Other people with a process role see only "Payment confirmed" or "Waiting for payment", with no sign that anything is hidden (DD-31).
- Agents see only an order's state name, such as "Payment confirmed". A tenant can hide even that.
- The rules engine sends payment reminders and escalations.
- Any attempt by the AI service to reach payment data is blocked, logged and reported to the operator.

### 6.3 When agents are off

A failed, slow or disabled agent hands its task to the fallback role in the Blueprint. People can always complete the process without agents.

**Kill switch (DD-25)**

- Turning off an agent stops it everywhere in that process: live work, tests and drafts. Waiting work goes to the step's fallback role, and a late result is not applied.
- The screen shows who switched it off and when.
- A process owner cannot turn on an agent that a tenant admin turned off.
- "Turn on all agents" turns on only the agents that "Turn off all agents" stopped. An agent that was turned off by itself stays off.

## 7. Non-functional requirements

Targets are for the MVP and are confirmed during the pilots. The specifications give these requirements no priority. This document treats them as required for acceptance, except NFR-PER-03, which depends on FR-ANL-01.

### 7.1 Product

| ID | Area | Requirement and target |
| --- | --- | --- |
| NFR-PER-01 | Performance | Inbox, record and dashboard pages load in under 3 s for 95% of loads on a 3G-quality connection |
| NFR-PER-02 | Performance | Submit and approve actions take under 1 s of server time for 95% of actions |
| NFR-PER-03 | Performance | Plain-language questions are answered in under 10 s for 90% of questions |
| NFR-SCL-01 | Scale | 50 tenants, 2,000 users and 1 million events a month without redesign |
| NFR-AVL-01 | Availability | 99.5% monthly uptime for the cloud pilot and live service |
| NFR-REL-01 | Reliability | No acknowledged action or event is lost |
| NFR-REL-02 | Backup | Daily backups kept 30 days, an encrypted copy in a second region, and a restore test every month |
| NFR-SEC-01 | Security | TLS 1.2 or higher in transit and AES-256 at rest |
| NFR-SEC-02 | Security | Least-privilege access, and two-factor sign-in for 100% of admin accounts |
| NFR-SEC-03 | Security | Tenant isolation enforced in the data layer and tested automatically every release |
| NFR-SEC-04 | Security | Secrets and API keys kept in a secrets manager, never in code |
| NFR-PRV-01 | Privacy | NDPA compliance, including data export and deletion per person on request |
| NFR-PRV-02 | Privacy | Tenant data is not used to train shared models or templates without recorded consent |
| NFR-AI-01 | AI quality | At least 85% of draft Blueprint elements accepted without changes |
| NFR-AI-02 | AI safety | No agent action outside its permissions or autonomy level in the pilot audit |
| NFR-AI-03 | AI transparency | 100% of generated elements show a source or are marked as suggestions |
| NFR-USA-01 | Usability | A process owner without technical training goes from SOP to published system within 1 working day of effort |
| NFR-USA-02 | Usability | 80% of new staff complete their first task unaided |
| NFR-MNT-01 | Maintainability | The AI provider can change without changing generated systems |
| NFR-OBS-01 | Observability | Errors, latency and AI cost monitored per tenant, with alerts |
| NFR-CST-01 | Cost | AI and hosting cost per tenant at most 25% of plan revenue |

### 7.2 Interface

| ID | Requirement |
| --- | --- |
| IF-UI-01 | All screens work from 360 px wide to desktop. Editing a Blueprint, testing, publishing and moving open records need a screen of at least 1024 px, and smaller screens show their status (DD-18, DD-21) |
| IF-UI-02 | The main screens are SOP upload, questions, editor, test space, inbox, record timeline, portal, dashboards, insights and admin settings |
| IF-UI-03 | Staff complete a routine task in no more than 3 taps or clicks from the inbox. The confirmation of a step that cannot be undone is not counted (DD-28) |
| IF-UI-04 | The MVP is in English, with text stored for later translation |
| IF-UI-05 | WCAG 2.1 AA for contrast, keyboard use and screen-reader labels |

Backend and frontend targets are in the appendix (section 16).

## 8. Screens

| Area | Screen | Main job |
| --- | --- | --- |
| All | Sign-in, two-factor, password reset | Get in securely |
| All | My account | Change password, manage two-factor sign-in and recovery codes, sign out devices |
| All | Notifications | Read notifications and set preferences |
| Workspace `/app` | Task inbox | See and act on assigned work, most urgent first |
| Workspace | Record page | See fields, timeline, documents, comments and next actions |
| Workspace | Record list | Search and filter records of a process |
| Workspace | Approvals | Approve or reject with a comment |
| Workspace | Dashboard | Read process KPIs with filters |
| Studio `/studio` | Processes | See all processes by department, with status and version |
| Studio | SOP upload | Upload files or paste text for a department |
| Studio | Intake job | Follow progress, sub-jobs, errors and cost |
| Studio | Clarifying questions | Answer or skip, and see what changed |
| Studio | Blueprint editor | Edit roles, steps, branches, rules and agent tasks. Read-only on phones |
| Studio | Version compare | See differences between two versions |
| Studio | Test space | Run sample cases before publishing. Phones show results only |
| Studio | Insights | See SOP vs reality and bottlenecks. Improvement suggestions come after the MVP |
| Portal `/portal` | Portal home | See open requests and their status |
| Portal | New request | Submit a request with attachments |
| Portal | Request page | Follow status, approve a quote, upload documents, go to hosted checkout |
| Admin `/admin` | Users and roles | Invite, assign roles, deactivate |
| Admin | Settings | Manage departments, the working calendar, integrations, branding and notification defaults |
| Admin | Usage and audit | See token use and agent actions, and export the audit log |

**Navigation.** A left sidebar on desktop and a bottom bar on phones show only the areas a user's roles allow. Global search finds the records, processes and people the user can see. Every page has a stable URL.

**AI labels.** AI content is always labelled, with its source and, where useful, its confidence. Agent actions show the agent's name and look different from people's actions.

## 9. Roles and permissions

The server checks every permission. The interface only hides what a user cannot use. The specifications name the roles but give no full permission table, so this one is an interpretation to approve (D17).

| Capability | Tenant admin | Process owner | Builder | Manager | Staff user | External party |
| --- | --- | --- | --- | --- | --- | --- |
| Manage users, roles, departments and settings | Yes | No | No | No | No | No |
| Upload an SOP and answer questions | No | Yes | No | No | No | No |
| Create and edit Blueprint drafts | No | Yes | Yes | No | No | No |
| Run test cases | No | Yes | Yes | No | No | No |
| Approve, send back and publish a Blueprint | No | Yes | No | No | No | No |
| Move open records to a new version (DD-17) | No | Own processes | No | No | No | No |
| Use real AI in a test (DD-22) | No | Own processes | No | No | No | No |
| Cancel a record (D32) | No | Own processes | No | No | No | No |
| Complete tasks for their process role | By process role | By process role | By process role | By process role | By process role | Own requests only |
| View dashboards | No | Own processes | No | Own team or branch | No | No |
| View SOP vs reality | No | Own processes | No | Own team or branch | No | No |
| View and export the audit log | Yes | No | No | No | No | No |
| Turn agents off and on (DD-25) | Any agent, or all | Own processes | No | No | No | No |
| Give a stuck approval to another person (DD-38) | Yes, without seeing the record | No | No | No | No | No |
| View token use and agent action counts | Yes | No | No | No | No | No |

- One person can hold several roles.
- **Process roles,** such as Inside Sales, Finance or Logistics, come from the Blueprint. They decide which steps and records a person can use.
- **Who sees which records (DD-32).** Staff see all records in processes where they hold a role, process owners all records in their processes, and managers the records of their team or branch.
- **Segregation of duties** applies on top of roles. In the procurement pilot, a quote's author cannot approve it and Sales cannot confirm payments.
- **External parties** use an account or an expiring signed link, and see only their own requests.
- **Platform operators** are Swift Lab staff, not a tenant role. Their access to tenant data is logged.

## 10. Data requirements

| Data | What it holds |
| --- | --- |
| Tenant | Name, industry, country, plan, data region |
| User | Tenant, name, email, phone, roles, status |
| Department and process | Department owner; process name, status and current version |
| SOP document | File, uploader, time, extracted text. Kept for source links |
| Blueprint version | Version number, content, source files, approver and approval time. Never changes once approved |
| Record | Process, type, state, fields, owner. One general model holds every generated record type |
| Swift Graph entities | Person, Organisation, Order, Case and Document, linked to records |
| Agent | Process, goal, tools, autonomy levels, status |
| Event | Tenant, process and version, record, step, actor, action, states, start and end times, outcome, metadata |
| KPI | Name, formula, target, source rule |
| Payment | Links, transactions, supplier payments, proof files and reconciliation. Held only by the payment service |

**Rules**

- All tenant data carries its tenant and is isolated.
- Money is stored exactly, in kobo with a currency code, and shown in naira with the ₦ symbol and thousands separators.
- Times are stored in UTC and shown in the user's time zone, for example 23 Dec 2026.
- Files are encrypted, kept separate per tenant and reached through short-lived links.
- The laptop holds only test or anonymised data and test keys.

**Proposed retention** (D5)

| Data | Period |
| --- | --- |
| Tenant records, events and files | Life of the subscription, then 90 days for export, then deletion. Backups are purged within a further 30 days |
| Optional paid archive | Read-only for as long as the tenant's legal duties require, for example 6 years for company records or 3 years for employee records |
| Swift Lab's own billing records | 6 years |
| Platform security logs | 12 months |

## 11. Integrations

| Integration | Purpose | MVP |
| --- | --- | --- |
| Email | Send notifications and create records from messages | Yes |
| Paystack and OPay | Hosted checkout links and payment confirmation, through the isolated payment service | Yes |
| Claude, OpenAI, Gemini and Subquadratic | AI work, only through the model gateway | Yes. See D19 |
| Google and Microsoft | Sign-in | Yes. See D6 |
| Excel and CSV export | Tables and reports | Yes |
| Excel, CSV and Google Sheets import | Past or bulk records | Should |
| Swift Lab REST API | Customer and partner integrations | Should |
| Outgoing webhooks | Signed event messages to customer systems | See D6 and FR-API-02 |
| WhatsApp Business | Requests, updates and simple approvals | Later, as an optional plugin. See D10 |
| Accounting software | Invoices and payments | Later |

Incoming payment webhooks are verified by signature. The payment is then confirmed with the provider before it counts, and the same transaction never counts twice.

## 12. Loading, empty and error states

### 12.1 General rules

| State | Behaviour |
| --- | --- |
| Loading | Skeletons, not blank pages. Images and charts load after the main content |
| Empty | Say what belongs here and what to do next |
| Success | Confirm what happened and show the new state |
| Validation error | Show the problem next to the field before submitting. The server checks again |
| Failed save | Offer a clear retry and never lose the user's input |
| Unexpected error | Friendly message with a reference code, reported to monitoring |
| No permission | Say that access is not allowed, without revealing whether the item exists |
| Lost live connection | Check for updates every 30 seconds and reconnect automatically |
| Offline during a task | Keep the entries on the phone and say so. The person finishes the step when back online (DD-29) |
| Session ending | Warn one minute before signing out for inactivity |

### 12.2 Intake job states

| State | Meaning | What the user can do |
| --- | --- | --- |
| Queued | Waiting to start | Wait or cancel |
| Converting | Producing Markdown | Wait or cancel |
| Planning | Splitting, labelling and planning | Wait or cancel |
| Running | AI sub-jobs in progress | Watch sub-jobs or cancel |
| Waiting for answers | Draft ready, questions open | Answer or skip |
| Ready for review | Draft is in the editor | Review and edit |
| Needs review | One or more sub-jobs failed after a retry | Re-run or complete by hand |
| Cancelled | Stopped by a user | Start again |
| Error | The job stopped | Read the reason, then retry or build manually |

### 12.3 Important specific states

| Situation | Behaviour |
| --- | --- |
| File is the wrong type, too large, too long, infected or scanned | Give the reason and, where useful, offer pasted text or the manual builder |
| Upload interrupted | Resume or retry automatically and show progress |
| Payment section in an SOP | Label it "Set up manually, no AI" |
| Blueprint has serious problems | Mark them on the canvas and block approval |
| Empty inbox | Say there is no work waiting |
| Agent draft waiting | Show it as a draft with approve, edit and reject, and the reasoning summary |
| Agent failed or switched off | Give the task to the fallback role and note it on the timeline |
| Agent skipped because the condition is not met | Give the fallback role a normal task, and note "Agent skipped: condition not met" on the timeline |
| Nobody may decide an approval | Keep the step open, and tell a tenant admin, who can give it to another person |
| A job for this document is already running | Say so, and link to that job |
| Token budget reached | Tell the admin. Use cheaper models or queue work that is not urgent. People can continue |
| Payment pending or failed | Show status only. Never show card or bank details |
| Signed link expired | Explain, and let the person request access again |

## 13. MVP scope and acceptance

### 13.1 In scope

The MVP takes an SOP from upload to a working, measured system for three pilot processes. It includes every Must requirement in section 5. Should requirements are MVP targets that may slip. The implementation plan proposes deferring some of them (D18).

### 13.2 Pilots

| Pilot | Flow | Suggested organisation |
| --- | --- | --- |
| Procurement and sales | RFQ, quote, PO, payment, delivery, instalments | Pilot A (procurement and sales) |
| HR onboarding | Offer accepted, documents, accounts and equipment, first-week plan, probation review. One trigger starts tasks for HR, IT, Finance and the line manager | Pilot C (HR onboarding) |
| IT helpdesk or customer service (D21) | Received, classified, assigned, resolved, confirmed by the requester, closed, with time limits by priority | Pilot B (customer service) |

Participation is not confirmed. Each organisation must agree in writing before its pilot starts, including permission to use its processes and data.

**Pilot agents**

| Pilot | Agent and starting level |
| --- | --- |
| Procurement | RFQ Intake (2), Quotation (1), PO Validation (0), Logistics (2 for internal updates, 1 for client messages, see D11), Customer Support (1). No agent for payment or instalments |
| HR onboarding | Onboarding Agent creates and chases tasks. HR Assistant answers policy questions with sources. Levels not specified |
| Helpdesk or customer service | Triage, Resolution and Knowledge agents. Levels not specified |

**Pilot KPIs**

| Pilot | KPIs |
| --- | --- |
| Procurement | RFQ to quote time; quote-to-PO conversion; PO error rate; payment to release time; on-time delivery; days sales outstanding; overdue instalment rate; time from a client's question to a reply being sent (D37) |
| HR onboarding | Days from offer to fully set up; late tasks per department; questions answered without HR |
| Helpdesk or customer service | First response time; resolution time by priority; SLA breaches; repeat requests |

### 13.3 Procurement rules to confirm

These are proposed values from the main specification. The pilot company must confirm them.

| Rule | Proposed setting |
| --- | --- |
| Quote approval | Up to ₦5m: Inside Sales sends. ₦5m to ₦20m: Sales Manager approves. Above ₦20m: Managing Director approves |
| Discount | Up to 5%: Inside Sales. 5% to 10%: Sales Manager. Above 10%: Managing Director. No agent can grant a discount |
| Minimum margin | Below a set margin (for example 15%), the Sales Manager approves. An agent may flag it |
| PO validation | Items, quantities, prices and terms match the approved quote exactly. Any mismatch creates a case |
| Release, full payment | Only after Finance confirms full payment |
| Release, instalments | After the agreed down payment (for example 50%) and Finance Manager approval, for clients with good payment history |
| New clients | Full payment before release on the first order |
| Instalment reminders | 3 days before and on the due date. At 3 days overdue, escalate to Fulfilment. At 14 days, escalate to the Sales Manager and Finance |
| Segregation of duties | A quote's author cannot approve it. Sales cannot confirm payments |

### 13.4 Out of scope

- **Later, if time allows (Could):** OCR for scanned SOPs, interview mode, the WhatsApp plugin, configurable webhooks, accounting software, comparisons between teams and branches, predictions, and improvement suggestions.
- **Not in the MVP (Won't):** cross-company benchmarks, native mobile apps, full offline mode, self-service workspace sign-up (D31), a template marketplace and third-party connectors.
- **Later:** a separate operator console (D20), and supplier payouts through Paystack or OPay (D38).
- **Not a goal:** matching ServiceNow feature for feature.

### 13.5 Success criteria

| Measure | Target |
| --- | --- |
| Blueprint elements accepted without changes | At least 85% per pilot |
| Time from receiving an SOP to a published system | Within 7 calendar days per pilot |
| Use | Weekly by staff, for at least 4 weeks per pilot |
| Willingness to pay | At least two pilot organisations say so in writing |

### 13.6 Acceptance criteria

**Product**

- [ ] All Must requirements pass their test cases.
- [ ] Three pilot processes are each generated from a real SOP and meet the success criteria in 13.5.
- [ ] At least one order goes from RFQ to final payment inside Swift Lab.
- [ ] Every pilot action appears in the event log, and KPIs match a manual check.
- [ ] The pilot audit finds no agent action outside its permissions or autonomy level.
- [ ] A security review finds no open critical or high issues and includes a tenant isolation test.
- [ ] A test confirms that the AI service cannot reach payment services, credentials or details.

**Backend**

- [ ] An SOP becomes a draft within the time target, with every element traceable to its source.
- [ ] Blueprints run correctly for every node type, and runs survive a restart of every service.
- [ ] No payment details appear in AI calls, queue messages or logs.
- [ ] While a cancellation waits for Finance, no dispatch, delivery or release of goods can start. A delivery finished in that time is marked and reported to Finance.
- [ ] Paystack and OPay test payments confirm correctly and never count twice.
- [ ] The gateway fails over automatically when a provider is switched off.
- [ ] Dashboards and alerts work for errors, queue backlog and AI cost.

**Frontend**

- [ ] A process owner uploads an SOP, follows the job, answers questions, edits, approves and publishes without help.
- [ ] Staff complete routine tasks on a mid-range Android phone in 3 taps or fewer.
- [ ] A client submits a request, approves a quote and pays only through hosted checkout.
- [ ] Main pages meet the performance and accessibility targets.
- [ ] The frontend exposes no secrets or card or bank details, and never renders user or AI content as raw HTML.

## 14. Assumptions

| # | Assumption | Source |
| --- | --- | --- |
| A1 | Pilot organisations will provide real SOPs and staff time | Main SRS |
| A2 | AI providers that can process these documents are affordable per tenant | Main SRS |
| A3 | Customers have at least basic internet access | Main SRS |
| A4 | WhatsApp Business access can be obtained when the plugin is built | Main SRS |
| A5 | Plan names, prices and limits are hypotheses. The MVP does not depend on them, apart from token budgets | Main SRS 13.3 |
| A6 | Payments made outside hosted checkout can be recorded and confirmed by Finance | Interpretation of UC-03 |
| A7 | An automatic acknowledgement that an RFQ was received is not a client commitment. A fixed rule sends it, not AI (DD-23) | Interpretation of FR-AGT-04 |

## 15. Decisions

The decisions in 15.1 to 15.4 are approved. D4 and D5 still need legal confirmation, D19 still depends on Subquadratic access, and the choices in 15.5 are still open unless a proposal is given. Items marked **new** are not in section 5 of `docs/PLAN.md`.

The design review decisions of 28 December 2026, DD-17 to DD-35, and the answers to the questions they raised, DD-36 to DD-39, are approved and listed in `docs/DESIGN.md` section 18.

### 15.1 Product rules

| # | Issue | Decision | Needed before |
| --- | --- | --- | --- |
| D1 | FR-GEN-01 and BE-BPS-06 speak of generating tables, but the Backend SRS forbids new database tables per customer | Generate record type definitions and store the data in one general records model | `DATABASE.md` |
| D2 | The example limit `5000000` means naira, but money is stored in kobo, where it would mean ₦50,000 | Give every money value in a Blueprint an explicit unit | Blueprint contract |
| D3 | Example conditions use wording that is not valid in the chosen rule language, and refer to undefined values | Store structured conditions built with the visual builder, and list the values they may use | Blueprint contract |
| D4 | Events can never be deleted, but people have a legal right to deletion | Keep personal data out of events and use pseudonymous actor IDs. Confirm with a lawyer | `DATABASE.md` |
| D5 | Retention periods and storing data outside Nigeria need legal confirmation | Use the periods in section 10 until a Nigerian lawyer confirms them | Real pilot data |
| D6 | The specifications give the same feature different priorities (section 15.2) | Use the stricter priority | `ARCHITECTURE.md` |
| D30 (**new**) | FE-POR-03 and section 5 of the Frontend SRS let tenants set colours | Use one fixed Swift Lab palette. Tenants set only their logo and company name | Portal |
| D31 (**new**) | FR-TEN-01 does not say who may create a workspace | In the MVP and pilots, only a Swift Lab operator creates one, by invitation, on a free Pilot plan with no billing. Self-service sign-up is a Won't for the MVP and comes later | Sign-in work |
| D32 (**new**) | No requirement says how to cancel a record, so a cancelled order would stay open | Process owners can cancel with a reason. The run, tasks and timers stop. If money was received, Finance must approve within 24 business hours. The Sales Manager is told when that time passes, and the Managing Director after 48. Meanwhile only dispatch, delivery and release of goods that have not started are held. A refusal resumes them. People handle any refund, never an agent (section 5.7) | Runtime |
| D33 (**new**) | Journey 4.3 lets Finance record a payment made another way, without saying what is needed | Finance records a bank transfer or cash with method, reference, amount, date and a proof file. The payment service keeps the details, and the audit log records the action | Payment service |
| D34 (**new**) | The payment isolation rule could be read as hiding amounts from staff and clients | Business amounts are core data, shown to roles allowed to see them and to clients for their own request. Provider references, account details, keys and webhook data stay in the payment service. AI receives no amounts at all (section 6.2). Changed on 28 December 2026 with DD-31: only Finance, and the client for their own request, see the amount due and the amount paid | Procurement pilot |
| D35 (**new**) | A Blueprint could not compare two fields or open a case directly, and no source said when a record's state changes | Conditions can compare two fields, with amounts in kobo. A decision path or a late step can open a case for a named role. A record's state changes when its step starts, so the states in the source example of `docs/source/swift-lab-srs.md` section 10.2 are moved in the contract sample | Blueprint contract |
| D36 (**new**) | FE-NFR-02 allows 200 KB of JavaScript per route, which a page built with Astryx cannot meet | The first view stays under 300 KB of compressed JavaScript for sign-in, invitation and portal pages, and under 350 KB for the other areas. Approved on 27 December 2026 | Web app |
| D37 (**new**) | The procurement KPI "client questions answered without staff" cannot be met, because a person approves every message to a client | Measure the time from a client's question to a reply being sent. Agent drafts are the way to make it shorter. This replaces the KPI in `docs/source/platform-structure.md`. Decided on 29 December 2026 | KPIs |
| D38 (**new**) | A design example paid a supplier through Paystack, which no requirement asks for | Payouts are not in the MVP. Finance pays suppliers outside Swift Lab and records the payment with a proof file, in the payment service. Payouts through Paystack or OPay come later. Decided on 29 December 2026 | Payment service |

### 15.2 Priority differences behind D6

Rows marked **new** are not named in `docs/PLAN.md` section 5, item 6.

| Feature | Main SRS | Backend or Frontend SRS |
| --- | --- | --- |
| Google and Microsoft sign-in | FR-TEN-06 Should | BE-TEN-02 and FE-AUTH-01 Must |
| Section cache | FR-PIP-11 Should | BE-INT-07 Must |
| SLA timers | FR-RUN-04 Must | BE-RUN-05 Should |
| Token budgets | FR-LLM-04 Must | BE-LLM-03 Should |
| Email notifications | FR-CHN-06 Must | BE-EVT-03 Should (this also covers signed webhooks, where FR-API-02 is Could) |
| SOP vs reality | FR-MIN-01 to FR-MIN-03 Should | FE-DSH-02 Must, BE-ANL-03 Should |
| Version compare | FR-BPE-08 Should | FE-BPE-09 Must, BE-BPS-04 Should |
| KPI calculation (**new**) | FR-KPI-01 Must | BE-ANL-03 Should |
| Paystack and OPay (**new**) | FR-API-03 Should | BE-PAY-01 Must |
| Provider failover (**new**) | FR-LLM-05 Should | BE-LLM-02 Must |
| Roles and terms first (**new**) | FR-PIP-08 Should | BE-INT-04 Must |
| Up to 10 questions at a time (**new**) | FR-CLQ-02 Should | FE-BPE-01 Must |
| External access to own requests (**new**) | FR-CHN-02 Must | BE-TEN-05 Should |
| Cited answers from company knowledge (**new**) | FR-AGT-08 Must | BE-ANL-02 Should |
| Sub-job details on screen (**new**) | FR-PIP-14 Must | FE-INT-04 Should |
| Small models first (**new**) | FR-LLM-03 Must | BE-ANL-05 Should |

For webhooks, the decision is to keep them out of the MVP, because no pilot needs them.

### 15.3 AI, payments and channels

| # | Issue | Decision | Needed before |
| --- | --- | --- | --- |
| D7 (**new**) | The Platform Structure lets managers ask AI "Which client owes us the most?", and FR-ANL-03 predicts late payments. AI may not see payment data | Answer debt questions with rule-based reports. Leave payment data out of AI answers and predictions | FR-ANL-01 work |
| D8 | AI may not see payment amounts, but the Quotation Agent works with prices | Agents get items and quantities, never prices or totals. The core adds prices and totals by rule. Changed on 26 December 2026 with D34 | Model gateway |
| D9 (**new**) | FR-TEN-02 (Must) invites users by phone number, but the MVP has no SMS or WhatsApp channel | Invite by email in the MVP. Add phone invitations when a channel exists | Sign-in work |
| D10 (**new**) | WhatsApp is Must in the scope table and part of FR-CHN-06 and UC-03, but Could in FR-CHN-04 and deferred in section 12 of the main SRS | Build it later as a plugin. FR-CHN-06 is met by in-app and email notifications | Notifications |
| D11 (**new**) | The Logistics Agent schedules deliveries at level 2, but client commitments need approval at any level | A person approves any delivery date promised to a client. Changed on 28 December 2026 with DD-23: a person also approves every other message that an agent writes to a client | Agent tasks |
| D12 (**new**) | The Platform Structure gives "send payment reminders" as an example agent task | FR-AGT-04 applies: the rules engine sends them | Agent tasks |

### 15.4 Pilots, access and scope

| # | Issue | Decision | Needed before |
| --- | --- | --- | --- |
| D13 (**partly new**) | The example Blueprint differs from the pilot rules. It lacks the Managing Director, some form fields and the instalment process. It escalates overdue payment after 7 days, not 3. It uses Fulfilment as the fallback for PO validation, while UC-03 sends a mismatch to Inside Sales | Keep the example as a format test and write a separate pilot Blueprint from section 13.3. Send mismatches to Inside Sales. Fulfilment takes over only when the agent fails | Procurement pilot |
| D14 (**new**) | The pricing table lists audit exports only in the Business plan, but FR-EVT-04 is Must for every tenant | Include audit export in every plan | Audit export |
| D15 (**new**) | FR-EVT-04 mentions auditors, but there is no Auditor role | Tenant admins use the audit log in the MVP. Add a read-only role if a pilot needs one | Audit export |
| D16 (**new**) | UC-05 moves open records to a new version, but BE-RUN-08 keeps them on their original version | Keep the original version by default and offer migration as a choice | Test space |
| D17 (**new**) | The specifications give no full permission table | Approve or correct the table in section 9 | `API.md` |
| D18 | `docs/PLAN.md` section 4 defers some Should requirements until after the MVP, including FR-ANL-01, FR-API-01 and FR-API-04 | Approve that list, and bring an item forward only if a pilot needs it | `ARCHITECTURE.md` |
| D19 | FR-LLM-01 (Must) includes Subquadratic, but access, price and tasks are not confirmed | Build the gateway without it and add it when confirmed. Approve a scope change if it never is | Hardening |
| D20 | FR-LLM-07 needs an operator dashboard, but the operator console is deferred | Use the monitoring tools until a console is built | Hardening |
| D21 | The third pilot is IT helpdesk or customer service | Choose customer service and order tracking | Third pilot |
| D22 (**new**) | "Billing" is listed as a tenant admin need, but no requirement covers it | Leave billing out of the MVP. The operator sets each tenant's plan | `API.md` |

### 15.5 Business and later choices

| # | Decision | Needed before |
| --- | --- | --- |
| D23 | Confirm the pilot organisations, process owners and the values in section 13.3 | Procurement pilot |
| D24 | Confirm OPay merchant access and fees | OPay work |
| D25 | Choose the cloud provider and region | Staging |
| D26 | Choose the email provider | Notifications |
| D27 | Decide whether the Blueprint editor can be used on tablets. Proposal: read-only until a pilot needs more | Blueprint editor |
| D28 | Choose languages after English, and whether staff need offline work later | After the MVP |
| D29 | Decide how customer SOPs may improve templates and what consent is needed. Until then, no customer SOP is used this way | After the MVP |

Technical choices such as the message queue, authentication approach, HTTP library and charting library belong in `ARCHITECTURE.md`.

## 16. Appendix: backend and frontend traceability

These requirements say how the backend and frontend deliver the features above. The full wording is in `docs/source/`.

### 16.1 Backend requirements

| ID | Summary | Priority | Supports |
| --- | --- | --- | --- |
| BE-TEN-01 | Create tenants with admin, industry, country, plan and data region | Must | FR-TEN-01 |
| BE-TEN-02 | Password with one-time code, and Google or Microsoft sign-in | Must | FR-TEN-06 |
| BE-TEN-03 | Short-lived sessions that can be revoked | Must | FR-TEN-06 |
| BE-TEN-04 | Permission check on every endpoint; allowed actions returned | Must | FR-TEN-03, FR-GEN-04 |
| BE-TEN-05 | External parties reach only their own requests, by account or signed link | Should | FR-CHN-02 |
| BE-BPS-01 | Store Blueprints validated against the shared schema | Must | FR-BPE-02 |
| BE-BPS-02 | Run structural validation and return problems by element | Must | FR-BPE-05 |
| BE-BPS-03 | Approved versions never change; edits create a draft | Must | FR-BPE-07 |
| BE-BPS-04 | Return the differences between two versions | Should | FR-BPE-08 |
| BE-BPS-05 | Compile a published version into an execution plan | Must | FR-GEN-03 |
| BE-BPS-06 | Create the record and form definitions without affecting other processes (D1) | Must | FR-GEN-01, FR-GEN-02 |
| BE-RUN-01 | Start runs from records, forms, email, API or schedule | Must | FR-RUN-01 |
| BE-RUN-02 | Allow only defined transitions | Must | FR-RUN-01 |
| BE-RUN-03 | Create tasks and approvals, with delegation and reassignment | Must | FR-RUN-02, FR-RUN-03 |
| BE-RUN-04 | Support decisions, parallel paths, waits, sub-processes and limited loops | Must | FR-GEN-03 |
| BE-RUN-05 | Store SLA timers; send reminders and escalate | Should | FR-RUN-04 |
| BE-RUN-06 | Resume waiting runs after a restart | Must | NFR-REL-01 |
| BE-RUN-07 | Keep a run record with state, step, duration and log | Must | FR-RUN-06 |
| BE-RUN-08 | Keep open runs on their version, with optional migration | Must | FR-GEN-09 |
| BE-RUN-09 | Run a defined fallback when a step fails | Must | FR-RUN-05 |
| BE-RUN-10 | Stop a run from starting itself again | Should | FR-RUN-01 |
| BE-EVT-01 | Write each event together with its change | Must | FR-EVT-01, FR-EVT-03 |
| BE-EVT-02 | Publish events at least once; handle duplicates safely | Must | FR-EVT-01 |
| BE-EVT-03 | Send email and signed webhooks, with retries | Should | FR-CHN-06, FR-API-02 |
| BE-INT-01 | Process queued jobs and update their state at each stage | Must | FR-PIP-01 |
| BE-INT-02 | Convert PDF and Word with anchors and no AI | Must | FR-PIP-02 |
| BE-INT-03 | Split and label sections; keep payment sections from AI | Must | FR-PIP-04, FR-PIP-05, FR-PIP-06 |
| BE-INT-04 | Plan and dispatch sub-jobs within tenant limits | Must | FR-PIP-07, FR-PIP-08, FR-PIP-09 |
| BE-INT-05 | Validate results, retry once, then mark for review | Must | FR-PIP-10 |
| BE-INT-06 | Build the draft and questions and send them to the core | Must | FR-PIP-12, FR-PIP-13 |
| BE-INT-07 | Cache results by section | Must | FR-PIP-11 |
| BE-LLM-01 | One gateway for every AI call | Must | FR-LLM-01 |
| BE-LLM-02 | Automatic routing and failover | Must | FR-LLM-02, FR-LLM-05 |
| BE-LLM-03 | Token budgets and call records | Should | FR-LLM-04, FR-LLM-07 |
| BE-LLM-04 | Remove payment and sensitive data before every call | Must | FR-AGT-04 |
| BE-LLM-05 | Treat content as data and check outputs | Must | FR-PIP-10, FR-AGT-02 |
| BE-ANL-01 | Agents return drafts or proposals; the core decides | Must | FR-AGT-02, FR-AGT-03 |
| BE-ANL-02 | Knowledge search limited by tenant and permission | Should | FR-AGT-08, FR-ANL-02 |
| BE-ANL-03 | Calculate KPIs and SOP vs reality from events | Should | FR-KPI-01, FR-MIN-01 |
| BE-ANL-04 | Predictions from small models, with reasons | Could | FR-ANL-03 |
| BE-ANL-05 | Rules and small models first | Should | FR-LLM-03 |
| BE-PAY-01 | Paystack and OPay behind one interface | Must | FR-API-03 |
| BE-PAY-02 | Internal endpoints for the core only | Must | FR-AGT-04 |
| BE-PAY-03 | Verify webhooks and confirm with the provider | Must | FR-API-03 |
| BE-PAY-04 | Never count a transaction twice | Must | FR-API-03 |
| BE-PAY-05 | Separate keys and data; no card or bank details | Must | FR-AGT-04 |
| BE-PAY-06 | Daily reconciliation, with mismatches reported to Finance | Should | FR-API-03 |
| BE-PAY-07 | Publish payment status only | Must | FR-AGT-04 |
| BE-RT-01 | Authenticated live connections to the browser | Must | FR-PIP-01, FR-RUN-02 |
| BE-RT-02 | Deliver updates only to permitted users | Must | FR-TEN-05 |
| BE-RT-03 | Hold no business data; replay missed updates briefly | Should | FR-RUN-02 |

### 16.2 Backend security and quality requirements

| ID | Summary |
| --- | --- |
| BE-SEC-01 | Row-level tenant isolation, with cross-tenant tests on every build |
| BE-SEC-02 | Strong password hashing, two-factor for admins, lockout and session revocation |
| BE-SEC-03 | Permission checks on endpoints and queue consumers; AI data filtered by the user's permissions |
| BE-SEC-04 | Payment isolation by service, keys, data and network |
| BE-SEC-05 | Prompt-injection defences and human approval for risky actions |
| BE-SEC-06 | File type and size limits, virus scan and sandboxed parsing |
| BE-SEC-07 | Safe rule language; no code runs from a Blueprint |
| BE-SEC-08 | Secrets kept outside Git, separate test and live keys, and secret scanning |
| BE-SEC-09 | TLS 1.2 or higher everywhere, and encryption at rest |
| BE-SEC-10 | Rate limits, token budgets and alerts on unusual use |
| BE-SEC-11 | Signed webhooks in both directions, with replay protection |
| BE-SEC-12 | Append-only audit of sign-ins, permissions, approvals, agents and operator access |
| BE-SEC-13 | Pinned dependencies and vulnerability scans |
| BE-SEC-14 | NDPA export and deletion, breach plan, and no use of tenant data without consent |
| BE-NFR-01 | 95% of API reads under 300 ms of server time |
| BE-NFR-02 | 95% of workflow actions under 1 s, including the event |
| BE-NFR-03 | Draft Blueprint for a 20-page SOP within 5 minutes |
| BE-NFR-04 | 95% of live updates reach the browser in under 2 s |
| BE-NFR-05 | Pilot load without redesign; services scale by adding containers |
| BE-NFR-06 | 99.5% monthly uptime of the core API |
| BE-NFR-07 | No committed write, event or timer lost on restart |
| BE-NFR-08 | Restore within 4 hours, losing at most 24 hours of data |
| BE-NFR-09 | Every request traceable across all services |
| BE-NFR-10 | Alerts within 5 minutes of a breach |
| BE-NFR-11 | AI and hosting cost at most 25% of plan revenue |
| BE-NFR-12 | A new AI or payment provider needs only a new adapter |
| BE-NFR-13 | At least 80% test coverage of domain and runtime logic |

### 16.3 Frontend requirements

| ID | Summary | Priority | Supports |
| --- | --- | --- | --- |
| FE-AUTH-01 | Sign-in with password and code, Google or Microsoft | Must | FR-TEN-06 |
| FE-AUTH-02 | Secure cookies; no tokens in browser storage | Must | FR-TEN-06 |
| FE-AUTH-03 | Show only what the user's roles allow | Must | FR-GEN-04 |
| FE-AUTH-04 | Sign out after inactivity, with a warning | Should | FR-TEN-06 |
| FE-AUTH-05 | Two-factor key hidden by default, with "Show key" and "Copy key" | Must | FR-TEN-08 |
| FE-AUTH-06 | My account page for every user | Must | FR-TEN-09 |
| FE-INT-01 | Upload by drag and drop, picker or pasted text, with limits shown | Must | FR-INT-01 |
| FE-INT-02 | Resume or retry uploads and show progress | Must | FR-INT-01 |
| FE-INT-03 | Show the job state live | Must | FR-PIP-01, FR-PIP-14 |
| FE-INT-04 | List sub-jobs with cost; re-run or cancel | Should | FR-PIP-14, FR-PIP-15 |
| FE-INT-05 | Label payment sections "set up manually, no AI" | Must | FR-PIP-06 |
| FE-INT-06 | Say that a job is already running, and warn before a draft is replaced | Must | FR-PIP-16 |
| FE-BPE-01 | Up to 10 questions with source passages; answer or skip | Must | FR-CLQ-01, FR-CLQ-02, FR-CLQ-04 |
| FE-BPE-02 | Canvas with role lanes and all step types | Must | FR-BPE-01 |
| FE-BPE-03 | Edit nodes, with properties in a side panel | Must | FR-BPE-02 |
| FE-BPE-04 | Show source, confidence and suggestion status | Must | FR-BPE-04 |
| FE-BPE-05 | Visual condition builder | Should | FR-BPE-02 |
| FE-BPE-06 | Show problems on the canvas and block approval | Must | FR-BPE-05 |
| FE-BPE-07 | Autosave, undo and redo | Should | FR-BPE-02 |
| FE-BPE-08 | Lock payment steps against agent tasks | Must | FR-AGT-04 |
| FE-BPE-09 | Compare two versions side by side | Must | FR-BPE-08 |
| FE-BPE-10 | Preview and move open records | Must | FR-GEN-10 |
| FE-BPE-11 | "Publish live" on a computer only; status on phones | Must | FR-GEN-11 |
| FE-BPE-12 | Publishing disabled until a test case has finished; untested paths listed | Must | FR-GEN-12 |
| FE-BPE-13 | Send back to the builder with a comment | Must | FR-BPE-09 |
| FE-BPE-14 | Test space with roles, test clock and phone preview | Must | FR-GEN-13 |
| FE-BPE-15 | Simulated agents, or real AI with its estimated cost | Must | FR-AGT-10 |
| FE-BPE-16 | Choose an action type; offer only the levels it allows | Must | FR-AGT-11 |
| FE-BPE-17 | Set the limits of a level 3 step | Must | FR-AGT-12 |
| FE-BPE-18 | Choose who decides when the approver cannot | Must | FR-RUN-11 |
| FE-WRK-01 | Inbox sorted by urgency; open a task in one tap | Must | FR-RUN-02 |
| FE-WRK-02 | Routine task in 3 taps or fewer | Should | IF-UI-03 |
| FE-WRK-03 | Record page with timeline, documents, comments and next actions | Must | FR-RUN-06 |
| FE-WRK-04 | Agent drafts with approve, edit, reject and reasoning | Must | FR-AGT-03, FR-AGT-05 |
| FE-WRK-05 | Forms built from definitions, validated before submit | Must | FR-GEN-02 |
| FE-WRK-06 | Quick answers, with the filled values shown | Should | FR-RUN-08 |
| FE-WRK-07 | Confirm a step that cannot be undone | Must | FR-RUN-09 |
| FE-WRK-08 | Keep entries on the phone while offline | Should | FR-RUN-10 |
| FE-WRK-09 | Payment status for staff; full payment section for Finance only | Must | FR-RUN-12 |
| FE-WRK-10 | Record a payment to a supplier, for Finance only | Must | FR-API-07 |
| FE-POR-01 | Requests, documents, quote approval and status for own requests | Must | FR-CHN-02 |
| FE-POR-02 | Payment only by redirect to hosted checkout | Must | FR-API-03 |
| FE-POR-03 | Tenant logo and company name. Colours are fixed (D30) | Should | FR-CHN-01 |
| FE-POR-04 | Open a request from an expiring email link | Should | FR-CHN-02 |
| FE-DSH-01 | KPIs with filters and the records behind each number | Must | FR-KPI-02 |
| FE-DSH-02 | SOP vs reality drawn on the process map | Must | FR-MIN-01, FR-MIN-02, FR-MIN-03 |
| FE-DSH-03 | Plain-language questions with chart and links | Should | FR-ANL-01 |
| FE-ADM-01 | Users, roles, departments and audit export | Must | FR-TEN-02, FR-EVT-04 |
| FE-ADM-02 | Live in-app notifications and preferences | Must | FR-CHN-06 |
| FE-ADM-03 | Token use against budget, and agent action counts | Should | FR-LLM-04, FR-LLM-07 |
| FE-ADM-04 | Turn off one agent or all agents | Must | FR-AGT-13 |
| FE-ADM-05 | Working hours in Admin settings; read-only in process settings | Must | FR-TEN-07 |
| FE-ADM-06 | Notification preferences for seven kinds | Must | FR-CHN-07 |
| FE-ADM-07 | List approvals that nobody may decide, and give them to another person | Must | FR-RUN-14 |

### 16.4 Frontend quality requirements

| ID | Summary |
| --- | --- |
| FE-NFR-01 | Main content in under 3 s for 95% of loads on a mid-range phone and slow connection |
| FE-NFR-02 | Under 300 KB of compressed JavaScript for sign-in, invitation and portal pages, and under 350 KB for the other areas, except the Blueprint editor (D36) |
| FE-NFR-03 | Interactions respond in under 200 ms |
| FE-NFR-04 | Lighthouse score of 90 or more on main pages |
| FE-NFR-05 | WCAG 2.1 AA, with no serious automated accessibility violations |
| FE-NFR-06 | Layouts from 360 px to 1920 px |
| FE-NFR-07 | Current Chrome, Edge, Firefox and Safari, and Android Chrome from the last 2 years |
| FE-NFR-08 | Strict content security policy and clickjacking protection |
| FE-NFR-09 | No secrets exposed to the browser |
| FE-NFR-10 | User, SOP and AI content rendered only as text |
| FE-NFR-11 | No third-party trackers |
| FE-NFR-12 | Payment status and checkout link only; no card or bank details |
| FE-NFR-13 | Friendly errors with a reference code, all reported to monitoring |
