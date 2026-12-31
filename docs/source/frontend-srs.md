# Swift Lab – Frontend SRS v0.1

Dec 23, 2026 · @emmy

## 1. Introduction

This document defines what the Swift Lab web frontend must do and how it must be built: a Next.js application, written in TypeScript with the Astryx design system, used by staff, process owners, clients and the Swift Lab operator.

### 1.1 Scope

The frontend covers every screen people use: sign-in, SOP upload and intake progress, the Blueprint editor, the task inbox and record pages, the external portal, dashboards and insights, and admin settings. It contains no business rules of its own; it displays data and sends actions to the Go core API, which enforces all rules, permissions and tenant isolation.

### 1.2 Technology

| Concern | Choice |
| --- | --- |
| Framework | Next.js (App Router), TypeScript |
| Design system | Astryx (Meta), with tenant theming |
| Blueprint editor canvas | React Flow (xyflow) |
| Server data and caching | TanStack Query, with an API client generated from the OpenAPI contract |
| Forms and validation | React Hook Form with Zod schemas generated from the contracts |
| Charts | A stable charting library until Astryx charts leave canary |
| Real-time updates | Server-sent events or WebSocket from the Bun real-time service |
| Testing | Vitest, Testing Library, Playwright, axe accessibility checks |
| Agent tooling | Claude Code with Astryx’s `CLAUDE.md` guide; unslop for polish; 21st MCP only for missing components |

### 1.3 Related documents

- Swift Lab – Software Requirements Specification v0.1 (product-level requirements; the FR and NFR IDs cited here come from it)
- Swift Lab – Backend SRS v0.1 (APIs, services and data this frontend uses)
- Swift Lab – Platform Structure v0.2

### 1.4 Conventions

Frontend requirements use the prefix **FE-** and a priority: Must, Should, Could or Won’t for the MVP. Requirements marked with a “DD” number were added after the design review of 28 December 2026. The DD numbers are listed in `docs/DESIGN.md` section 18.

## 2. Applications and users

One Next.js codebase serves four areas, each shown only to the roles allowed to use it.

| Area | Path | Users | Purpose |
| --- | --- | --- | --- |
| Workspace | `/app` | Staff users, managers | Task inbox, records, approvals, dashboards |
| Studio | `/studio` | Process owners, builders | SOP upload, intake progress, clarifying questions, Blueprint editor, test space, insights |
| Portal | `/portal` | Clients, suppliers (external parties) | Submit requests, upload documents, approve quotes, track status |
| Admin | `/admin` | Tenant admins | Users, roles, departments, integrations, token usage, audit log |
| Operator console | separate app, later | Swift Lab staff | Tenants, templates, model gateway settings, platform health |

**Device expectations**

- Staff and external parties: mostly phones, often on slow or unstable connections.
- Process owners and builders: mostly laptops; the Blueprint editor is desktop-first and read-only on phones. Testing, publishing and moving open records also need a computer, which means a screen of at least 1024 px (DD-18, DD-21).
- Managers: both; dashboards must work on phones.

## 3. Screens and navigation

The MVP has about 20 screens; each lists the main thing a user does there.

| Area | Screen | Main job |
| --- | --- | --- |
| All | Sign-in, two-factor, password reset | Get in securely |
| All | My account | Password, two-factor sign-in, recovery codes and signed-in devices |
| All | Notifications | Read notifications and set preferences |
| Workspace | Task inbox | See and act on assigned work, sorted by due time |
| Workspace | Record page | One record’s fields, timeline, documents, comments and next actions |
| Workspace | Record list | Search and filter records of a process |
| Workspace | Approvals | Approve or reject with a comment |
| Workspace | Dashboard | Process KPIs with filters |
| Studio | Processes | All processes by department, with status and version |
| Studio | SOP upload | Upload files or paste text for a department |
| Studio | Intake job | Live progress through the pipeline states, sub-job list, errors, cost |
| Studio | Clarifying questions | Answer or skip the questions; see what each answer changed |
| Studio | Blueprint editor | Visual canvas of roles, steps, branches, rules and agent tasks |
| Studio | Version compare | Differences between two Blueprint versions |
| Studio | Test space | Run sample cases before publishing. Phones show results only |
| Studio | Insights | SOP vs reality, bottlenecks, improvement suggestions |
| Portal | Portal home | Open requests and their status |
| Portal | New request | Submit a request with attachments |
| Portal | Request page | Status timeline, quote approval, document upload |
| Admin | Users and roles | Invite, assign roles, deactivate |
| Admin | Settings | Departments, working hours, agents, integrations, branding, notification defaults |
| Admin | Usage and audit | Token use, agent actions, audit log export |

**Navigation rules**

- A left sidebar on desktop and a bottom bar on phones, showing only the areas the user’s roles allow.
- A global search box finds records, processes and people the user can see.
- Every page has a stable URL, so links can be shared in email or WhatsApp.

## 4. Functional requirements

Each area lists what the screens must do; the backend enforces every rule, so the frontend only hides what a user may not use.

### 4.1 Sign-in and session (FE-AUTH)

| ID | Requirement | Priority |
| --- | --- | --- |
| FE-AUTH-01 | The app shall provide sign-in with email and password, then a one-time code, and Google or Microsoft sign-in. | Must |
| FE-AUTH-02 | The app shall keep the session in secure, HTTP-only cookies and never store tokens in browser storage. | Must |
| FE-AUTH-03 | The app shall show only the areas, screens and actions the user’s roles allow, using the permissions returned by the API. | Must |
| FE-AUTH-04 | The app shall sign users out after a period of inactivity and warn them one minute before. | Should |
| FE-AUTH-05 | The two-factor setup screen shall hide the key by default, with “Show key” and “Copy key” buttons, and never show the key again after setup. DD-33. | Must |
| FE-AUTH-06 | Every user shall have a My account page, opened from the avatar menu, to change the password, turn two-factor sign-in on or off, see how many recovery codes are left and make new ones, and see signed-in devices, each with “Sign out”. Turning two-factor sign-in off or making new codes shall ask for the password or a current code. Tenant admins shall not be offered to turn it off. DD-34. | Must |

### 4.2 SOP intake screens (FE-INT)

| ID | Requirement | Priority |
| --- | --- | --- |
| FE-INT-01 | The upload screen shall accept PDF and Word files by drag and drop or file picker, and pasted text, showing size and type limits before upload. | Must |
| FE-INT-02 | Uploads shall resume or retry automatically after a dropped connection and show progress. | Must |
| FE-INT-03 | The intake job screen shall show the job state (Queued, Converting, Planning, Running, Waiting for answers, Ready for review, Needs review, Cancelled, Error) and update live. | Must |
| FE-INT-04 | The intake job screen shall list sub-jobs with their section, status, model used, tokens and cost, and let the owner re-run failed ones or cancel the job. | Should |
| FE-INT-05 | Sections classified as payment shall be shown with a clear “set up manually, no AI” label. | Must |
| FE-INT-06 | When a job for the document is already working, the app shall say “A job for this document is already running” and link to it. When the process has an open draft, the app shall warn “This will replace the current draft when the new one is ready” before it starts a job, without blocking. When that draft waits for approval, the app shall say so and link to it instead. DD-36. | Must |

### 4.3 Clarifying questions and Blueprint editor (FE-BPE)

| ID | Requirement | Priority |
| --- | --- | --- |
| FE-BPE-01 | The questions screen shall show up to 10 questions at a time, each with its source passage, and let the owner answer or skip. | Must |
| FE-BPE-02 | The editor shall show the Blueprint as a canvas of roles (swimlanes), steps, decisions, parallel splits and joins, waits and end states, using React Flow. | Must |
| FE-BPE-03 | Builders shall add, edit, connect, move and delete nodes and edit their properties (role, form fields, SLA, rules, agent task) in a side panel. | Must |
| FE-BPE-04 | Selecting any element shall show its SOP source passage, confidence level and whether it is an AI suggestion. | Must |
| FE-BPE-05 | Rule conditions shall be built with a visual condition builder (field, operator, value, AND or OR), not typed as code. | Should |
| FE-BPE-06 | The editor shall show validation problems from the API on the canvas and block approval until Must-fix problems are solved. | Must |
| FE-BPE-07 | The editor shall autosave drafts and support undo and redo. | Should |
| FE-BPE-08 | Payment steps shall be visibly locked against agent tasks, and the editor shall not offer an agent option on them. | Must |
| FE-BPE-09 | The version compare screen shall show added, changed and removed elements between two versions, side by side. | Must |
| FE-BPE-10 | After publishing, the process owner shall be able to preview and move open records, on a computer only. All movable records are selected by default, single records can be deselected, records that must stay show the reason, and the screen says “This can’t be undone”. DD-17. | Must |
| FE-BPE-11 | “Publish live” shall be shown to the process owner only, on a computer only. Phones shall show the status and “Publish from a computer”. DD-18. | Must |
| FE-BPE-12 | “Publish live” shall stay disabled, with the reason, until a test case has run from start to end on that exact version. Untested paths shall be listed as a reminder only. DD-19. | Must |
| FE-BPE-13 | The process owner shall be able to choose “Send back to builder” with a required comment, which stays visible in the version history. DD-20. | Must |
| FE-BPE-14 | The test space shall let builders and process owners act as any role (“Acting as Finance”), use “Advance time” (1 hour, 1 working day, until the next deadline, custom) with a visible test clock, and switch on a “Phone preview” at 360 px. Phones shall show test results only. DD-21. | Must |
| FE-BPE-15 | Agents in tests shall carry the plain label “Simulated agent”. The process owner shall be able to choose “Use real AI” after seeing the estimated cost. It shall be disabled with “This month’s AI budget is used up” when the budget is used, with a warning at 80%. DD-22. | Must |
| FE-BPE-16 | The editor shall ask for the action type of each agent step and offer only the autonomy levels that the type allows. DD-23. | Must |
| FE-BPE-17 | For an agent step at level 3, the editor shall require a maximum number of actions a day and the fields it may change, and offer the number of errors or rejections before it drops to level 1 and an optional record condition. DD-24. | Must |
| FE-BPE-18 | The settings of an approval step shall include “If the approver can’t decide this one, send to:” with a role. The default is the process owner. Where the approval depends on a value limit, a role must be chosen. Payment steps shall not show this setting. DD-30. | Must |

### 4.4 Workspace (FE-WRK)

| ID | Requirement | Priority |
| --- | --- | --- |
| FE-WRK-01 | The task inbox shall list assigned tasks with due time, SLA status colour and process, sorted by urgency, and open a task in one tap. | Must |
| FE-WRK-02 | Staff shall complete a routine task (open, act, submit) in no more than 3 taps or clicks, not counting the confirmation of a step that can’t be undone (DD-28). | Should |
| FE-WRK-03 | The record page shall show fields, a timeline of all actions (people and agents, labelled), documents, comments and the allowed next actions. | Must |
| FE-WRK-04 | Agent drafts awaiting approval shall be shown clearly as drafts, with approve, edit and reject actions and the agent’s reasoning summary. | Must |
| FE-WRK-05 | Forms shall be rendered from the form definitions returned by the API, with field validation shown before submit. | Must |
| FE-WRK-06 | A step shall show the quick answers that the builder set up. Choosing one fills in the form, and the filled values shall be visible before “Finish step”. DD-27. | Should |
| FE-WRK-07 | A step that can’t be undone shall always ask for confirmation, with a summary and “This can’t be undone.” DD-28. | Must |
| FE-WRK-08 | While offline, form entries shall be kept on the phone and “Finish step” shall wait for a connection, with “Saved on this phone. Finish when you’re back online.” Nothing is sent automatically. Photos and files need a connection. Entries shall be deleted from the phone at sign-out. DD-29. | Should |
| FE-WRK-09 | People with a process role shall see only “Payment confirmed” or “Waiting for payment”. Amounts due, amounts paid and payment details shall be left out completely, with no placeholder. Finance shall see the full payment section. DD-31. | Must |
| FE-WRK-10 | Finance shall be able to record a payment to a supplier that was made outside Swift Lab, with method, reference, amount, date and a proof file. Other roles shall not see it. The app shall offer no way to pay a supplier. DD-37. | Must |

### 4.5 Portal (FE-POR)

| ID | Requirement | Priority |
| --- | --- | --- |
| FE-POR-01 | External parties shall submit requests, upload documents, approve quotes and see a status timeline for their own requests only. | Must |
| FE-POR-02 | Payment shall happen only by redirect to the provider’s hosted checkout (Paystack or OPay); the portal shall never collect card or bank details. | Must |
| FE-POR-03 | The portal shall use the tenant’s logo and company name. Colours are fixed by the Swift Lab theme. | Should |
| FE-POR-04 | External parties shall be able to open a request from a secure, expiring link sent by email. | Should |

### 4.6 Dashboards and insights (FE-DSH)

| ID | Requirement | Priority |
| --- | --- | --- |
| FE-DSH-01 | Dashboards shall show each process’s KPIs with filters for date, team, branch and client, and let users open the records behind a number. | Must |
| FE-DSH-02 | The insights screen shall show SOP vs reality: conformance, skipped steps, rework loops and bottlenecks drawn on the process map. | Must |
| FE-DSH-03 | Managers shall ask plain-language questions and get an answer with a chart and links to the records used. | Should |

### 4.7 Admin and notifications (FE-ADM)

| ID | Requirement | Priority |
| --- | --- | --- |
| FE-ADM-01 | Tenant admins shall invite users, assign roles, manage departments and view the audit log with export. | Must |
| FE-ADM-02 | The app shall show in-app notifications live and let users set email and in-app preferences. | Must |
| FE-ADM-03 | Admins shall see token use against the plan budget and agent action counts. | Should |
| FE-ADM-04 | Process owners shall be able to turn off agents in their own processes, and tenant admins any agent, plus “Turn off all agents” and “Turn on all agents”. The screen shall show who switched an agent off and when. DD-25. | Must |
| FE-ADM-05 | Admin settings shall hold the working days, working hours and the workspace’s own exceptions, and show the public holidays. Process settings shall show all of them read-only. DD-26. | Must |
| FE-ADM-06 | Notification preferences shall open from a “Preferences” button on Notifications and from My account. They shall list seven kinds (new task, due soon, overdue, escalated, record completed, draft ready, new version live) with separate in-app and email choices, all on by default. In-app “New task” and “Escalated” can’t be turned off. DD-35. | Must |
| FE-ADM-07 | Tenant admins shall see the approvals that nobody may decide, with only the record number, step and reason, and be able to give each one to another person. DD-38. | Must |

## 5. Design system and UI rules

Astryx is the single source of design truth; anything from another source is restyled to match it.

**Components and theming**

- Use Astryx components first. Run `npx @astryxdesign/cli init` so Claude Code reads the Astryx guide.
- Components found through 21st MCP are allowed only to fill gaps, and must be rebuilt with Astryx tokens before merging.
- Each tenant can set a logo and a company name only. Colours come from the fixed Swift Lab palette, mapped onto Astryx theme variables. Light and dark mode are both required; the default follows the device, with a manual switch.
- Use one icon set across the app.

**Visual rules**

- Calm and business-like: no gradients, glows, emoji labels or decorative clutter. Run an unslop audit on each finished screen.
- Status colours mean the same thing everywhere: on track, at risk, breached, and neutral.
- Every list and dashboard has a useful empty state that explains what to do next (Hairline figures are optional here).
- Show loading with skeletons, not blank pages.

**Content rules**

- Plain English, short labels, sentence case.
- Dates in a single local format (for example 23 Dec 2026) with times in the user’s time zone.
- Money in naira with the ₦ symbol and thousands separators.
- All interface text is kept in message files, so other languages can be added later.

**AI transparency in the interface**

- Anything produced by AI is labelled as such, with its source link and, where useful, a confidence marker.
- Agent actions in timelines show the agent’s name and are visually different from people’s actions.

## 6. Data, API and real-time integration

The frontend talks only to the Go core API and the Bun real-time service, using clients generated from shared contracts.

**API access**

- A typed API client is generated from the OpenAPI contract in `contracts/` (openapi-typescript); no hand-written request types.
- Server data is loaded and cached with TanStack Query. Next.js server components may fetch read-only data; all writes go through the API.
- The browser never calls the intelligence (Python) service or the payment service directly.
- Every request carries the session cookie; the API decides the tenant and permissions. The frontend never sends a tenant ID it chose itself.

**Forms**

- Form fields, validation and options come from the generated record and form definitions, so a Blueprint change updates forms without frontend code changes.
- Validation runs in the browser for speed and again in the API, which is the authority.

**Real-time updates**

- The app subscribes to the Bun real-time service for task inbox changes, intake job progress, record timeline updates and notifications.
- Server-sent events are the default; WebSocket is used only where two-way messages are needed.
- If the connection drops, the app falls back to polling every 30 seconds and reconnects automatically.

**Poor connections**

- Failed writes show a clear retry option and never lose the user’s input; long forms and editor drafts autosave.
- Large lists load in pages, and images and charts load after the main content.

## 7. Non-functional requirements

The frontend must be fast on low-end phones and slow networks, accessible, and safe by default.

| ID | Category | Requirement | Target |
| --- | --- | --- | --- |
| FE-NFR-01 | Performance | Main pages (inbox, record, portal) load quickly on a mid-range Android phone over a slow 3G-quality connection | Largest content shown in under 3 s for 95% of loads |
| FE-NFR-02 | Performance | JavaScript sent for a first page view stays small | Under 200 KB compressed per route (Blueprint editor excluded) |
| FE-NFR-03 | Performance | Interactions respond quickly | Interaction to Next Paint under 200 ms |
| FE-NFR-04 | Quality | Each main page scores well in Lighthouse | 90 or more for performance, accessibility and best practices |
| FE-NFR-05 | Accessibility | Screens meet WCAG 2.1 AA: contrast, keyboard use, focus, screen-reader labels | Zero serious axe violations in CI |
| FE-NFR-06 | Responsive | Layouts work from phones to desktops | 360 px to 1920 px wide |
| FE-NFR-07 | Browsers | Current Chrome, Edge, Firefox, Safari, and Android Chrome from the last 2 years | All Must features work |
| FE-NFR-08 | Security | A strict Content Security Policy, no inline scripts, and protection against clickjacking | Headers verified in CI |
| FE-NFR-09 | Security | No secrets, API keys or provider keys in frontend code or environment variables exposed to the browser | Checked by a secrets scan in CI |
| FE-NFR-10 | Security | User-provided text and SOP content are always rendered as text, never as raw HTML | No `dangerouslySetInnerHTML` on user or AI content |
| FE-NFR-11 | Privacy | No third-party trackers in the app or portal; product analytics, if added, are self-hosted and anonymised | No third-party scripts |
| FE-NFR-12 | Payments | The frontend never displays or stores card or bank details; only payment status and the provider’s hosted checkout link | Verified in security review |
| FE-NFR-13 | Reliability | Errors show a friendly message with a reference code and are reported to monitoring | Every unhandled error reported |

## 8. Project structure, conventions and testing

The frontend lives in `apps/web` inside the Swift Lab monorepo and follows one folder pattern per feature.

```
apps/web/
  app/
    (auth)/          # sign-in, two-factor
    app/             # workspace: inbox, records, dashboards
    studio/          # intake, questions, Blueprint editor, insights
    portal/          # external parties
    admin/           # tenant admin
  features/
    intake/  blueprint-editor/  inbox/  records/  portal/  dashboards/  admin/
      components/  hooks/  api.ts  types.ts
  lib/
    api-client/      # generated from contracts/openapi
    realtime/        # SSE and WebSocket client
    theme/           # Astryx theme and tenant branding
  messages/          # interface text
  tests/e2e/         # Playwright
```

**Conventions**

- TypeScript in strict mode; ESLint and Prettier run on every commit.
- Features never import from another feature’s internals; shared code goes in `lib/`.
- Generated files (API client, schemas) are never edited by hand; they are regenerated from `contracts/`.
- `apps/web/CLAUDE.md` holds frontend rules for Claude Code: use Astryx, never call the payment or intelligence services, never render AI or user content as HTML, keep forms generated from definitions.

**Testing**

| Level | Tool | What it covers |
| --- | --- | --- |
| Unit | Vitest | Utilities, hooks, form logic |
| Component | Testing Library | Each feature’s components, including empty, loading and error states |
| End-to-end | Playwright | Sign-in, SOP upload to draft, editing and approving a Blueprint, completing a task, portal request |
| Accessibility | axe (in Playwright) | Every main page |
| Performance | Lighthouse CI | Main pages against the targets in section 7 |

Every pull request runs lint, type check, unit and component tests; end-to-end tests run before each deployment.

## 9. Acceptance criteria and open issues

The frontend MVP is accepted when the three pilot processes can be built and run end to end through the interface by non-technical users.

**Acceptance criteria**

- [ ] All Must requirements in section 4 pass their tests
- [ ] A process owner uploads an SOP, follows the intake job live, answers questions, edits and approves the Blueprint, and publishes it without help
- [ ] Staff complete routine tasks on a mid-range Android phone in 3 taps or fewer
- [ ] A client submits a request and approves a quote in the portal, and pays only through the provider’s hosted checkout
- [ ] Main pages meet the performance and accessibility targets in section 7
- [ ] Security review confirms no secrets, card or bank details, or raw HTML rendering of user or AI content in the frontend

**Open issues**

1. Which charting library to use until Astryx charts are stable?
2. Should the Blueprint editor be fully editable on tablets, or read-only like phones?
3. Should a separate Operator console be built now, or use admin tools in the backend until later?
4. Which languages after English (for example Yoruba, Hausa, Igbo, French) and when?
5. Is an offline mode for staff tasks needed in a later phase (for example in low-connectivity areas)? The MVP only keeps form entries on the phone (FE-WRK-08).
