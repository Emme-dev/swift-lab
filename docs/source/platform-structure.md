# Swift Lab – Platform Structure v0.2

Dec 19, 2026 · @emmy

## Executive summary

Swift Lab turns a company’s standard operating procedures (SOPs) into a working, data-driven management platform. A business either uploads the SOP of a department or the whole company, or builds the process manually; both paths produce the same Process Blueprint, which Swift Lab compiles into a live system run by AI agents.

**Pitch:** Upload your SOP. Swift Lab builds your system, runs it with AI agents, and shows you exactly where your business is losing time and money.

The platform is general: any department with a repeatable process (procurement, sales, HR, finance, IT support, customer service, operations) can be built on it. Every action in the system is recorded as data, so each company sees how its processes really run against what its SOP says, and gets suggestions to improve both.

Swift Lab targets growing businesses, starting in Nigeria and Africa, that cannot afford enterprise platforms such as ServiceNow or long implementation projects. It does not aim for feature parity with ServiceNow; its advantage is speed of setup, AI agents in every plan, built-in process analytics, local fit and price.

**Changes from v0.1:** the product is reframed from a module suite that copies ServiceNow to an SOP-to-system builder; manual building and SOP upload share one Process Blueprint; a data-driven layer (event capture, automatic KPIs, SOP vs reality, predictive agents) is added; and the roadmap proves the engine on three different departments instead of building six modules.

## Problem statement

Growing organisations write SOPs but run their work on email, WhatsApp and spreadsheets, because turning a process into a working system is too slow, too expensive and too technical.

| # | Gap | What happens today |
| --- | --- | --- |
| 1 | SOP-to-execution gap | SOPs are written for audits, certification or onboarding, then sit in a drawer while staff work from memory. |
| 2 | Implementation cost | Enterprise platforms need months of assessment, configuration and partner fees that SMEs cannot afford. |
| 3 | No visibility | Managers cannot see where a request, order or case is without asking several people. |
| 4 | No measurement | Nobody knows how long each step takes, where work gets stuck or whether the SOP is followed. |
| 5 | Knowledge loss | Processes live in experienced employees’ heads and break when they leave. |
| 6 | Costly, late AI | On enterprise platforms, AI agents depend on extra licences and heavy data preparation. |
| 7 | Compliance burden | Proving that a process was followed for ISO, regulators, donors or large clients is manual work. |

**Problem statement.** Growing businesses need a fast, affordable way to turn how they say they work (their SOPs) into a governed system that runs the work, automates routine steps with AI, and measures what really happens. Existing tools either require expensive implementation or only generate simple apps without process, governance or analytics.

## Vision and design principles

**Vision.** Every business can turn the way it works into a living, measurable system in days, with AI agents doing the routine work and people making the decisions that matter.

1. **SOP in, system out.** An uploaded SOP is the fastest route to a working platform; no consultant or developer is required.
2. **Manual is always possible.** Anyone can build or adjust a process visually, with or without an SOP.
3. **One Blueprint, one truth.** Both build paths produce the same Process Blueprint; the system is always generated from it.
4. **Human review before go-live.** The AI drafts and asks questions; a person approves the Blueprint before anything runs.
5. **Traceable to the source.** Every generated step links back to the SOP sentence it came from.
6. **Data by default.** Every action is logged as an event, so measurement needs no extra work from staff.
7. **AI-native, governed autonomy.** Agents come with every plan, but every action is permissioned, logged and reversible, with human approval for risky steps and no AI access to payments at all.
8. **Built for local reality.** WhatsApp, mobile, low bandwidth, local payment providers and local pricing are first-class.
9. **Transparent, modular pricing.** Start with one department and add others without rework.

## How Swift Lab works: the Process Blueprint

The Process Blueprint is the core of Swift Lab: a structured model of how a department works. SOP upload and manual building are two ways to create it; the system is always generated from it.

*Diagram: Both build paths meet in one Process Blueprint (two build paths · one Process Blueprint · one generated system)*

Upload SOP · or interview mode\
AI drafts Blueprint · + clarifying questions\
Build manually · visual builder\
Blueprint editor · review, edit, approve\
Generated system · tables, forms, roles · workflows, rules, SLAs · portal and dashboards · lead agent + sub-agents

Whether a Blueprint comes from an SOP or from the visual builder, a person reviews and approves it in the same editor before the generator builds anything.

**What a Blueprint contains**

| Element | What it describes | Example (procurement and sales) |
| --- | --- | --- |
| Roles | Who takes part and what they may do | Client, Inside Sales, Fulfilment, Finance, Logistics |
| Steps and states | What happens, in what order, with branches | RFQ received → quoted → PO validated → delivered |
| Data | Records, fields and documents each step needs | RFQ items, quote, PO, invoice, proof of delivery |
| Rules | Approvals, limits, SLAs, escalations | Quotes above a set value need manager approval |
| Exceptions | What happens when something goes wrong | PO does not match quote → case to Inside Sales |
| Agent tasks | Which steps AI suggests, prepares or does | Draft the quote; send payment reminders |
| Metrics | What to measure, taken from the rules | Time from RFQ to quote sent |
| Source links | The SOP sentence behind each element | SOP section 3.2, line 4 |

**What the generator builds from it:** database tables and the Swift Graph links, forms, status pipelines, role permissions, notifications, SLA timers, a portal, dashboards, and a lead agent with sub-agents for the tasks the Blueprint assigns.

**Changing a process:** users edit the Blueprint directly, or re-upload a revised SOP. Swift Lab shows the differences between the old and new Blueprint, and nothing changes until a person approves them. Every Blueprint is versioned.

## SOP intake and interview mode

SOP intake turns a document into a draft Blueprint in minutes, and interview mode serves companies that have no written SOP.

**SOP upload flow**

1. **Upload.** The user uploads one or more SOPs (PDF, Word, scanned pages, or pasted text) and names the department.
2. **Convert, split and extract.** A conversion engine (no AI) turns the SOP into Markdown, splits it into sections and plans one small sub-job per section. The Intake Agent then reads one section at a time and extracts roles, steps, decisions, documents, approvals, time limits and exceptions; payment sections are never sent to AI. The full pipeline is in SRS section 4.2.1.
3. **Match a template.** If the template library has a similar process (for example, “procurement and sales, SME”), Swift Lab uses it to fill gaps and suggest common steps.
4. **Ask clarifying questions.** The agent lists what the SOP leaves unclear and asks 5 to 10 targeted questions, for example: “What happens if the PO does not match the approved quote?” or “Who approves discounts above 10%?”
5. **Show the draft.** The Blueprint appears in the visual editor. Each element shows its source sentence and a confidence marker; items the AI added from a template are labelled as suggestions.
6. **Review and approve.** The process owner edits and approves. Nothing goes live before approval.
7. **Generate and test.** Swift Lab builds the system in a test space; the owner runs sample cases through it, then publishes.

**Interview mode (no SOP yet)**

The AI interviews the process owner by chat, voice note or WhatsApp: who is involved, what triggers the work, what each person does, what can go wrong. It then writes a draft SOP and a Blueprint together. The company gets a documented SOP as a second deliverable, which is often useful for ISO certification, audits and onboarding.

**Quality safeguards**

- Every generated element links to its SOP source or is marked as an AI suggestion.
- Conflicting statements in the SOP are flagged, not silently resolved.
- Steps where the AI’s confidence is low are highlighted for review.
- Accuracy is measured per Blueprint: the share of elements the owner accepted without changes.

## Data-driven layer

Swift Lab records every action as data, so each company sees how its processes really perform and how to improve them, without anyone filling in reports.

*Diagram: Every cycle of the loop makes the process better (the improvement loop · SOP to system to data to a better SOP)*

SOP Blueprint · how you work\
Live system · agents run it\
Event data · actions logged\
Insights · SOP vs reality\
Better SOP · AI suggests fixes\
owner approves the change; the system updates

The loop is the product’s full story: the SOP becomes a system, the system produces data, the data shows where the SOP fails, and the AI proposes a better SOP for the owner to approve.

**1. Automatic event capture.** Every step logs an event: who acted, when the step started and ended, what was decided and the outcome. Staff do the work; the data comes from it.

**2. KPIs generated from the SOP.** Rules in the Blueprint become live metrics. “Quotes must be sent within 24 hours” becomes a quote-time KPI with an alert; “leave approved within 2 days” becomes an approval-time KPI. Each department gets a default dashboard on day one.

**3. SOP vs reality (process mining).** Swift Lab compares the approved Blueprint with what actually happens and shows:

- steps that staff skip or do out of order
- bottlenecks, where work waits longest
- rework loops, such as rejected POs or returned requests
- differences between people, teams, branches and clients

**4. Predictive agents.** With history, agents warn and act early instead of only following rules. Examples: “This client usually takes 5 days to approve quotes; follow up early”; “Ticket volume rises every Monday; assign another person”; “This order is likely to miss its delivery date.”

**5. Questions in plain language.** Managers ask “Which client owes us the most?” or “Why were quotes slow last month?” and get an answer with a chart and the records behind it.

**6. SOP improvement suggestions.** When data shows a step that is always skipped, an approval that always passes, or a recurring delay, the AI proposes an SOP and Blueprint change with the evidence. The owner approves or rejects it.

**7. Historical import.** Customers can import past records from Excel or Google Sheets, so insights start on day one rather than after months of use.

**8. Benchmarks (later, opt-in).** With explicit consent, anonymised data from similar companies gives comparisons such as “your quote time vs similar procurement firms.” This is a candidate premium feature.

**Condition for success:** analytics are only as good as adoption. If staff drift back to email, the data has gaps. Daily use must be simple: mobile, WhatsApp, few clicks.

## Platform architecture

Swift Lab has seven layers; the Build layer is what sets it apart, because it turns SOPs and manual designs into running systems.

*Diagram: Seven layers, with the Build layer turning SOPs into systems (platform architecture · 7 layers)*

Experience · Web and mobile portal, WhatsApp and chat, admin console\
Build · SOP Intake Agent, interview mode, Blueprint editor, templates, generator\
Generated systems · Procurement, sales, HR, finance, IT support, customer service, others\
AI agents · Model gateway, lead agent, sub-agents, guardrails, audit trail\
Core services · Workflow engine, rules and SLA engine, forms, notifications, versioning\
Data and analytics · Swift Graph, event store, metrics layer, analytics engine, NL questions\
Integration, security · Isolated payment service, API gateway, connectors, identity, encryption

- **Experience:** one front door for staff, clients and suppliers, on web, mobile and WhatsApp.
- **Build:** creates and versions Process Blueprints, and generates systems from them.
- **Generated systems:** the department systems each customer builds; procurement and sales is the first reference template, not a fixed module.
- **AI agents:** run the routine work inside each generated system, under guardrails.
- **Core services:** the shared engines every generated system uses.
- **Data and analytics:** one record model plus the event log, metrics and analytics behind the data-driven layer.
- **Integration and security:** connections to email, WhatsApp, payment providers (Paystack and OPay first, through an isolated payment service that AI cannot reach), accounting software and spreadsheets, plus identity and protection.

**Cross-cutting requirements:** role-based access, tenant isolation, encryption at rest and in transit, compliance with the Nigeria Data Protection Act, data residency options, offline and low-bandwidth resilience, and monitoring of the platform itself.

**Suggested starting stack (to confirm):** PostgreSQL for records, Blueprints and events at the start; a columnar analytics store such as ClickHouse or DuckDB once volume grows; a workflow engine that executes compiled Blueprints; and a model gateway that switches automatically between Claude, OpenAI, Gemini and Subquadratic by task, health, cost and quality. All services run in containers: on a laptop during development, and on Google Cloud, AWS or Oracle Cloud for pilots and the live service.

## Data model

Swift Lab keeps three linked stores: the Blueprint store defines how work should run, the Swift Graph holds the business records, and the event store records what actually happened.

| Store | Holds | Used for |
| --- | --- | --- |
| Blueprint store | Versioned Process Blueprints, source links to SOP sentences, approval history | Generating systems, comparing SOP versions, SOP vs reality |
| Swift Graph | Business records and their links | Running the work; one view of a customer, order or case |
| Event store | Timestamped events: actor, record, step, action, outcome, duration | KPIs, dashboards, process mining, predictions |

**Swift Graph core entities:** Person (employee, client contact, supplier contact), Organisation (company, department, branch, supplier), Asset, Service, Product and Price List, Case (request, ticket, complaint), Order (RFQ, quote, PO, invoice, shipment, payment), Document, Risk and Control, Knowledge Article.

**Custom entities:** generated systems add their own record types (for example “Leave Request” or “Supplier Onboarding”) as extensions of the Graph, so they link to people, organisations and documents without integration work.

**Event record (minimum fields):** tenant, Blueprint version, step, record id, actor (person or agent), action, start time, end time, outcome, and the SOP rule it relates to. Linking every event to a Blueprint version is what makes SOP vs reality possible after a process changes.

## AI agent framework

Each generated system gets a lead agent that coordinates specialist sub-agents; what they may do is set in the Blueprint and limited by guardrails.

**Lead agent.** Receives work (a new RFQ, a leave request, a ticket), decides which sub-agents to involve, tracks progress against the Blueprint and reports to the process owner.

**Sub-agents.** Created from the Blueprint’s agent tasks. Each has a goal, tools (what it may read and write), a permission scope, a knowledge source (the SOP and the company’s records), an approval policy and a log.

**Platform agents** (shared across all systems): Intake Agent (reads SOPs and incoming messages), Blueprint Agent (drafts Blueprints and asks clarifying questions), Insight Agent (KPIs, SOP vs reality, improvement suggestions), and Data Agent (finds duplicates, stale and missing records).

**Model gateway.** Every agent calls AI through one gateway that switches automatically between Claude, OpenAI, Gemini and Subquadratic. It picks the cheapest model that meets the task’s quality bar, fails over when a provider errors or slows down, and moves to cheaper models as a tenant nears its token budget.

**Autonomy levels** (set per agent and per action)

| Level | Behaviour | Example |
| --- | --- | --- |
| 0 – Suggest | Recommends; a person acts | Draft a reply to a client |
| 1 – Act with approval | Prepares; a person approves | Send a quote above a set value |
| 2 – Act and notify | Acts, then informs the owner | Re-route a request to the right team |
| 3 – Fully autonomous | Acts within strict limits | Send a routine order status update |

**Guardrails:** least-privilege access; value and spending limits; no AI access to payments; mandatory approval for destructive or client-facing commitments; a full audit trail with the agent’s reasoning; undo where possible; a kill switch per agent; and simulation on past records before an agent is switched on.

**Payment and autonomy rule:** AI agents have no access to any payment process or flow. Payments run in a separate payment service that holds the provider keys and that the AI service cannot reach; payment details are removed from anything sent to an AI model; payment reminders come from fixed rules, not AI. Agents that make client commitments start at level 0 or 1, and their autonomy rises only when the data shows they are accurate.

## Templates and department coverage

Swift Lab has no fixed modules: any department with a repeatable process can be built, and every approved Blueprint can become a reusable template.

| Department | Example processes a customer can generate |
| --- | --- |
| Procurement and sales | RFQ to quote to PO to delivery to payment; supplier quote comparison; purchase requisitions |
| Finance | Invoicing, payment matching, expense claims, instalment collection |
| HR | Recruitment, onboarding, leave, offboarding, policy questions |
| IT support | Helpdesk tickets, access requests, asset tracking |
| Customer service | Complaints, order status questions, returns |
| Operations and logistics | Dispatch, delivery tracking, proof of delivery, maintenance requests |
| Compliance and quality | Audits, corrective actions, document control, incident reports |
| Any other | A custom process from an SOP, an interview, or the visual builder |

**The template library is a long-term advantage.** Each SOP processed (with the customer’s permission and with company data removed) improves the starting template for its industry and department. The tenth procurement company starts from a nearly complete Blueprint; competitors without that library start from a blank prompt.

## Proof case studies

Three different departments, built from SOPs by the same engine, are the evidence that Swift Lab is a general platform and not a single-purpose tool.

### Case 1: Procurement and sales (reference case)

**Stakeholders:** Client (raises the RFQ, approves the quote, sends the PO), Inside Sales (acknowledges and quotes), Fulfilment (validates the PO, releases the order, follows up instalments), Finance (records and tracks payments), Logistics (delivers).

**Generated workflow (order lifecycle):** RFQ Received → Acknowledged → Quoted → Quote Approved → PO Received → PO Validated → Payment Confirmed → Ready for Dispatch → In Delivery → Delivered → Instalments Pending → Closed. Exceptions (PO mismatch, overdue payment, failed delivery) create cases routed to the right team.

| Step | Agent | What it does | Starting autonomy |
| --- | --- | --- | --- |
| RFQ intake | Intake Agent | Extracts items, quantities and dates from email, WhatsApp or attachments; sends acknowledgement | 2 |
| Quotation | Quotation Agent | Drafts the quote from price lists and checks margin rules | 1 |
| PO validation | PO Validation Agent | Compares the PO with the approved quote and flags mismatches | 0 |
| Payment | None (no AI) | Isolated payment service matches Paystack or OPay confirmations by rule; Finance confirms and Fulfilment is notified | No AI |
| Delivery | Logistics Agent | Schedules delivery, updates the client, records proof of delivery | 2 |
| Instalments | None (rules engine) | Sends reminders on a fixed schedule and escalates overdue amounts to people | No AI |
| Status questions | Customer Support Agent | Answers “where is my order?” from live records | 2 |

**KPIs generated:** time from RFQ to quote sent; quote-to-PO conversion; PO error rate; time from payment to order release; on-time delivery; days sales outstanding and overdue instalment rate; client questions answered without staff.

**SOP vs reality insights to look for:** quotes that wait for approval longest; POs often rejected for the same reason; clients who regularly pay late.

### Case 2: HR onboarding

**Flow:** offer accepted → documents collected → accounts and equipment requested → first-week plan assigned → probation review scheduled. One trigger fans out tasks to HR, IT, Finance and the line manager.

**Agents:** Onboarding Agent (creates the tasks and chases them), HR Assistant (answers policy questions from the SOP with sources).

**KPIs:** days from offer to fully set up; tasks late per department; new-hire questions answered without HR.

### Case 3: IT helpdesk or customer service

**Flow:** request received (portal, email or WhatsApp) → classified and prioritised → assigned → resolved → confirmed by the requester → closed, with SLA timers per priority.

**Agents:** Triage Agent (classifies, prioritises and routes), Resolution Agent (suggests known fixes), Knowledge Agent (turns resolved cases into articles).

**KPIs:** first response time; resolution time by priority; SLA breaches; repeat requests.

**Success test for all three:** at least 85% of Blueprint elements accepted by the process owner without changes, and the system live within 7 days of receiving the SOP (targets to validate in the pilot).

## Market positioning and competition

Swift Lab’s position is the full loop from SOP to running system to measured reality to improved SOP; most competitors cover only one part of it.

| Competitor type | Examples | What they do well | Where Swift Lab differs |
| --- | --- | --- | --- |
| Enterprise workflow platforms | ServiceNow | Deep, mature, strong ecosystem | Weeks not months to set up; affordable; built from the customer’s own SOP |
| No-code and low-code app builders | Microsoft Power Apps, Zoho Creator, Airtable | Flexible apps; some generate apps from a prompt | Generates a governed process (roles, approvals, SLAs, exceptions, agents), not only an app |
| Work management tools | monday.com, ClickUp, Notion | Easy task and project tracking | Process rules, audit trail and agents that do the work |
| ERP suites | Odoo, Zoho One | Broad business modules | Fits the company’s own process instead of forcing a standard one |
| Process-mining tools | Celonis and similar | Deep analysis of existing systems | Analytics built in from day one at SME price |
| Email, WhatsApp, Excel | — | Free and familiar | Visibility, measurement, automation, compliance evidence |

**Honest caveats.** ServiceNow and the large app builders are mature and well funded, and several already generate apps from text. Swift Lab should not claim feature parity. Its protection is speed of execution, SOP-specific depth, local fit (WhatsApp, local payments, low bandwidth, naira pricing) and the template library.

**Positioning line:** “Your SOP becomes your working system, and Swift Lab shows you how to make it better.”

## Target customers and go-to-market

The first customers should be organisations that already have written SOPs and feel the cost when they are not followed.

**First target segments (Nigeria first, then other African markets)**

- ISO-certified companies and companies preparing for certification
- Suppliers to multinationals, which must show documented processes to their clients
- Regulated sectors: pharmaceuticals, food, oil and gas services, financial services, healthcare
- Multi-branch businesses and franchises that need consistency across locations
- NGOs with donor reporting and compliance requirements

**Ideal first customer:** 10 to 200 staff, at least one documented SOP, work currently run on email, WhatsApp and Excel, and a manager who wants visibility (to validate in discovery).

**What we sell:** outcomes, with the SOP upload as the way to reach them, for example “orders never get lost,” “onboarding done in one day,” “every audit question answered from the system.”

**Channels**

1. Direct pilots through personal and professional networks.
2. Partnerships with ISO consultants and auditors, who already write SOPs for clients.
3. Free “SOP health check”: upload an SOP and get a draft Blueprint plus a list of gaps, which leads to a paid system.
4. Industry templates marketed to one sector at a time.

**Pricing (hypotheses to test):** a free SOP health check; a starter plan for one department; per-department or per-user pricing above that; agent actions included up to a limit, then usage-based; benchmarks and advanced analytics as premium features. AI and hosting costs must be modelled before prices are set.

## Delivery roadmap

The roadmap proves the SOP-to-system engine on three different departments before building for scale; each phase starts only when the gate before it is passed.

*Diagram: Prove the engine on three departments before scaling (delivery roadmap · 5 phases, 4 gates · not to scale)*

Phase 0 · Discovery · 10 SOPs collected · mock-ups, pricing\
Phase 1 · Core engine · Blueprint, intake · generator, events\
Phase 2 · Three pilots · procurement, HR, · helpdesk\
Phase 3 · Data layer · SOP vs reality · predictive agents\
Phase 4 · Launch, scale · template library · partners, regions\
5 owners would pay\
85% elements accepted\
used weekly by staff\
paying customers

1. **Discovery.** Collect about 10 real SOPs from different companies and departments; show each owner a mock-up of the system it would become; ask whether it matches how they work and what they would pay. Gate: at least 5 owners say they would pay.
2. **Core engine.** Blueprint model and editor, SOP Intake Agent with clarifying questions, generator (tables, forms, workflow, roles, notifications), event store, simple portal, audit log.
3. **Three pilots.** Procurement and sales, HR onboarding, and IT helpdesk or customer service, each with a real team; agents at levels 0 to 1 for money and clients. Gate: 85% of Blueprint elements accepted without changes and staff using the system weekly.
4. **Data layer.** Auto-generated KPIs and dashboards, SOP vs reality, plain-language questions, predictive agents, SOP improvement suggestions, Excel and Sheets import.
5. **Launch and scale.** Interview mode, template library by industry, ISO-consultant partnerships, connector marketplace, regional hosting, opt-in benchmarks.

Basic event capture is built in phase 1 even though analytics arrive in phase 4, so pilot data is available when the data layer is ready. Timings are not set yet; they depend on team size and funding.

## Risks and mitigations

The biggest risk is generation quality: if SOP-built systems need heavy correction, the main selling point fails.

| Risk | Mitigation |
| --- | --- |
| Generated Blueprints are inaccurate or invent steps | Source links on every element, clarifying questions, confidence markers, mandatory human approval, accuracy measured per Blueprint |
| SOPs are missing, outdated or differ from practice | Interview mode; SOP vs reality analysis after go-live; improvement suggestions |
| Staff do not adopt the system, leaving data gaps | WhatsApp and mobile first, few clicks, agents doing the data entry |
| AI errors on money or client commitments | No AI access to payments at all; autonomy levels 0 to 1 for client commitments, value limits, audit trail, undo, kill switch |
| Large competitors add SOP-to-app features | Move fast; build the template library; win on local fit, price and process depth |
| Scope too wide for a small team | Build the engine once; prove it on three departments; no hand-built modules |
| Data privacy and security expectations | Tenant isolation, encryption, role-based access, NDPA compliance, opt-in only for benchmarks |
| AI and hosting costs exceed prices | Model per-tenant costs early; usage limits; test pricing in the pilots |

## Open questions and next steps

**Open questions**

1. Which first customer segment and company size will the pilots target?
2. Pilots: proposed in the SRS (section 13.2); confirm each organisation, its process owner and its written SOP.
3. Pricing: proposed in the SRS (section 13.3); to test in Phase 0 interviews.
4. Integrations: email at launch, WhatsApp later as a plugin, Paystack and OPay for payments; accounting software still open.
5. Hosting: develop on a laptop with containers; run pilots and production on Google Cloud, AWS or Oracle Cloud; provider and region still to choose.
6. Team and timeline: proposed in the SRS (section 13.4).
7. How will customer SOPs be used to improve templates, and what consent is needed?

**Next steps**

- [ ] Collect 5 to 10 real SOPs from different departments and companies
- [ ] Turn one SOP by hand into a Blueprint to test the model’s fields
- [ ] Define the Blueprint schema and the event record format
- [ ] Mock up the SOP upload, clarifying-question and Blueprint editor screens
- [ ] Show the mock-ups to process owners and ask whether they would pay
- [ ] Build a thin prototype: one SOP in, one working workflow out
