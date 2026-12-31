# Swift Lab: API

**Status:** Approved by the product owner on 25 December 2026, with the changes to API-2, API-3 and API-7 in section 26. API-10, API-11 and the business hours in API-7 were added on 26 December 2026. API-14 to API-26 were added on 27 December 2026. API-27 to API-38 were added on 28 December 2026, API-39 to API-41 on 29 December 2026, and API-42 to API-46 on 30 December 2026.
**Date:** 25 December 2026

This document defines how the browser talks to Swift Lab, how the services talk to each other, and how payment and email providers reach us. Reasons and architecture are in `ARCHITECTURE.md`. Tables are in `DATABASE.md`. The files in `contracts/` are the exact definition, and this document explains them.

## Contents

1. Overview
2. Rules for every public endpoint
3. Who may call what
4. Sign-in and sessions
5. Tenant, users and settings
6. Files
7. Processes and SOP intake
8. Blueprints, versions and test space
9. Records and search
10. Tasks, approvals and cases
11. Agents
12. Notifications and live updates
13. Dashboards and insights
14. Audit, usage and privacy
15. Portal
16. Internal payment API
17. Incoming webhooks
18. Outgoing webhooks
19. Queue messages
20. Rate limits
21. Timeouts, retries and failures
22. Data privacy rules
23. Environment variables
24. Contract files
25. Not in the MVP
26. Approved decisions

## 1. Overview

| Interface | Address | Called by | Protected by |
| --- | --- | --- | --- |
| Public API | `/api/v1` on the core | Web app, portal | Session cookie or signed link |
| Live updates | `/live` on real-time | Browser | 60-second cookie from the core |
| Email webhooks | `/api/v1/webhooks/email` on the core | Email provider | Provider signature |
| Payment webhooks | `/webhooks/{provider}` on the separate payments entrance | Paystack, OPay | Provider signature |
| Internal payment API | `/internal/v1` on payments, private network only | Core | Service token |
| Queue | NATS subjects | Services | One account per service |

**Phases.** Every endpoint table has a "Phase" column with the phase in `PLAN.md` that builds the endpoint. An endpoint is not built, and has no placeholder, before its phase.

Every service also answers `GET /healthz` (running) and `GET /readyz` (able to work). They return no details and are not reachable from the internet. They exist now.

## 2. Rules for every public endpoint

### 2.1 Format

- JSON in UTF-8. Requests with a body need `Content-Type: application/json`. The only exception is the logo upload.
- **Names:** paths use `kebab-case` and plural nouns, JSON fields use `camelCase`, and fixed values use `snake_case`, the same values as in `DATABASE.md`.
- IDs are UUIDs. Times are UTC, such as `2026-12-25T10:15:00Z`. Dates are `2026-12-25`. Durations are ISO 8601, such as `PT24H`.
- Money is always `{ "amountKobo": 25000000, "currency": "NGN" }`, where the amount is a whole number. This shape is called `Money` below. In the shapes, `?` marks a value that can be missing.
- Unknown fields in a request are refused. New optional fields may appear in responses, so clients ignore fields they do not know.
- A single item is returned directly. Lists are returned as in section 2.4.
- A value that does not exist is left out of a response. `null` is not used, except in a `PATCH`, where it clears an optional field.
- `PATCH` changes only the fields that are sent. `PUT` replaces the whole item.

### 2.2 Status codes

| Code | Used for |
| --- | --- |
| 200, 201, 202, 204 | Done, created, accepted for later, done with nothing to return |
| 400 | The request cannot be read, or a required header is missing |
| 401 | Not signed in, or the session has ended |
| 403 | Not allowed, when the caller may know that the item exists |
| 404 | Not found, or not visible to this caller. The two are never told apart |
| 409 | Changed by someone else, already done, or not possible in the current state |
| 413, 415 | File too large, or type not accepted |
| 422 | Readable, but a field or file breaks a rule |
| 429 | Too many requests. `Retry-After` says when to try again |
| 500 | Unexpected error. The request ID is the reference code |
| 503 | A part we need is down. The message says whether the work was saved |

### 2.3 Errors

Every error has the same shape:

```json
{
  "code": "validation_failed",
  "message": "Check the highlighted fields.",
  "details": [
    { "field": "fields.discountPct", "code": "too_high", "message": "Enter 100 or less." }
  ],
  "requestId": "0f8b1c1e-6f0e-4b0e-9d55-2f6f0c0d9a11"
}
```

- `code` never changes its meaning. `message` is plain English and safe to show.
- `intakeJob` appears only with `intake_job_active`: `{ "id": "...", "state": "running" }`. The web app links to that job.
- `details` is empty when there is nothing to list. Errors never contain SQL, stack traces, provider replies or other people's data.

| Code | Status | Meaning |
| --- | --- | --- |
| `bad_request` | 400 | The request cannot be read, or did not come from our own pages |
| `validation_failed` | 422 | One or more fields are wrong |
| `not_signed_in`, `session_expired` | 401 | Go to sign-in and keep unsaved input |
| `sign_in_failed` | 401 | Something entered at sign-in is wrong, or the account is locked. Never says which |
| `account_locked` | 429 | Too many wrong passwords or codes. Only at the code step, after the password was accepted. `Retry-After` gives the seconds left |
| `link_not_valid` | 422 | A reset link has expired or was used |
| `not_allowed` | 403 | The role does not allow it |
| `segregation_of_duties` | 403 | This person did an earlier step that excludes them |
| `two_factor_required` | 403 | A tenant admin has not set up two-factor sign-in |
| `not_found` | 404 | Not found or not visible |
| `stale_version` | 409 | Someone else saved first. `details` gives the current revision |
| `already_done` | 409 | The task or decision is complete |
| `finance_approval_required` | 409 | The record cannot be cancelled again while Finance decides |
| `step_held` | 409 | This step cannot be undone and was not started, so it waits until Finance decides on the cancellation |
| `invalid_state` | 409 | Not possible now, such as publishing an untested version |
| `ai_budget_used` | 409 | The AI budget for this month is used up, so a test cannot use real AI |
| `already_exists` | 409 | Another item has this email address or name |
| `draft_exists` | 409 | The process already has an open draft. For a new intake job, only a draft that waits for approval counts |
| `intake_job_active` | 409 | The document already has a job that is working. `intakeJob` gives its ID and state |
| `request_in_progress` | 409 | The first request with this idempotency key is still running |
| `idempotency_key_reused` | 422 | The same key was sent with a different request |
| `file_type_not_allowed`, `file_infected`, `file_changed` | 422 | The file failed a check |
| `file_too_large` | 413 | Over the limit |
| `export_too_large` | 422 | Over 50,000 rows. Narrow the filters |
| `rate_limited` | 429 | Wait, then retry |
| `payments_unavailable` | 503 | Payment is not available now. Other work continues |
| `dependency_unavailable` | 503 | Another part is down |
| `internal_error` | 500 | Unexpected |

### 2.4 Lists: pages, filters and sorting

`GET /tasks?status=open&limit=25&cursor=...` returns:

```json
{ "items": [], "nextCursor": "b3BhcXVl" }
```

- `limit` is 25 by default and 100 at most. `nextCursor` is missing on the last page.
- A cursor is a value to pass back unchanged. It works only with the same filters and sorting. A wrong one returns 400.
- There is no total count, because counting is slow on large tables.
- Filters are named query parameters, and repeating one means "any of". Ranges use `From` (included) and `To` (not included), such as `createdFrom`.
- Custom record fields use `field.<key>`, such as `field.payment_terms=instalments`. Only fields that the record type marks as filterable are accepted.
- `sort` takes one listed value. A leading `-` reverses it. Unknown filters and sorts return 400 and are never ignored.

### 2.5 Idempotency-Key

A phone on a poor connection may send the same request twice. The key makes that safe.

1. The web app sends `Idempotency-Key: <new UUID>` with every `POST`, `PUT`, `PATCH` and `DELETE`, and reuses it only when repeating that same request.
2. The core stores the key with the caller, a keyed hash of the method, path and body, and the result, for 24 hours. The hash needs a key because a request can hold a password.
3. A repeat gets the first result, with the header `Idempotency-Replayed: true`.
4. While the first request is running, a repeat gets 409. The same key with a different request gets 422. If the first request was cut off, its key can be used again after one minute.
5. Results with status 500 or above, 401 and 429 are not stored, so the request can be tried again.

The key is **required** where the tables below show **K**. Elsewhere it is optional. Sign-in endpoints ignore it, because their tokens work once.

**Two exceptions.** Replies that contain a payment amount, checkout address or signed file link are never stored. The core stores only the ID and builds the reply again. Amounts are then checked against the caller's rights again, and links are never returned after they expire. Asking for upload links is safe to repeat, so it ignores the key.

### 2.6 Headers

| Header | Direction | Use |
| --- | --- | --- |
| `X-Request-Id` | Response | The reference code, also inside every error |
| `X-Correlation-Id` | Between services | Follows one action through every service. The core creates it and ignores one sent by a browser |
| `RateLimit-Limit`, `RateLimit-Remaining`, `RateLimit-Reset` | Response | The limit closest to being reached |
| `Retry-After` | Response, 429 and 503 | Seconds to wait |

- API replies carry `Cache-Control: no-store`.
- Every change checks that `Origin` is our own address. This, and same-site cookies, stop request forgery.
- The API sends no headers that let other websites call it.

## 3. Who may call what

The server decides on every request. The "Who" column uses these names, taken from PRD section 9:

| Name | Meaning |
| --- | --- |
| Public | No sign-in. Strict rate limits |
| Signed in | Any active staff user |
| Admin | Tenant admin with two-factor sign-in |
| Owner | Process owner, for a process they own |
| Builder | Builder in the tenant |
| Manager | Manager, only for their team or branch |
| Role | Holds the process role that the step or record needs |
| Payment role | Holds the process role of a payment step in that process, such as Finance |
| Client | External party with an account or signed link, for their own requests only |

- External accounts and signed links can use only section 4, section 15 and, for accounts, the notification endpoints. Every other endpoint returns 404 to them.
- One person can hold several roles. Segregation of duties applies on top.
- The tenant always comes from the session or link. No endpoint accepts a tenant ID.

**Who sees a record (API-1).** The PRD does not say this in one place, so the rule is written here:

| Person | Sees |
| --- | --- |
| Holder of a process role | Records of processes where they hold a role. A Blueprint can hide single fields from a role |
| Process owner | All records of their processes |
| Manager | Records of their team or branch |
| Tenant admin | No records, unless they also hold one of the roles above. They see the audit log, and the record number, step and reason of an approval that nobody may decide (API-45) |
| Client | Their own requests, with client-safe states, shared comments and shared files only |

**Who sees a process (API-23).** Someone who may not see a process gets 404.

| Person | Sees |
| --- | --- |
| Tenant admin, builder | All processes |
| Process owner | Their own processes |
| Manager | Processes of the departments that limit the role, or all if none does |
| Staff | None, until phase 12 adds process roles |

**Who sees business amounts (API-10, API-30).** Business amounts are in `amounts` on records, tasks and portal requests.

- The quote total and invoice amount are shown to process roles marked `canSeeAmounts` in the Blueprint, to the payment role, and to a client for their own request.
- The amount due, amount paid, due date and detailed `paymentStatus` are shown only to the payment role, and to a client for their own request.
- Everyone with a process role in the process gets `paymentState`, which is `waiting` or `confirmed`. The screen says "Waiting for payment" or "Payment confirmed".
- Being an owner, manager or tenant admin is not enough. The person also needs one of those roles.
- What a person may not see is left out of the reply, without a sign that it exists. This includes record fields with an `amountKind`. This also applies to lists, exports, search, the timeline and task facts.

**Allowed actions.** Records, tasks, drafts, versions and similar items include `allowedActions`, such as `["complete", "delegate"]`. The web app uses it only to show or hide buttons. The server checks again when the action arrives.

## 4. Sign-in and sessions

Requirements: FR-TEN-01, FR-TEN-06, BE-TEN-01 to BE-TEN-03, BE-SEC-02, FE-AUTH-01, FE-AUTH-02, FE-AUTH-04.

### 4.1 Cookies

| Cookie | Holds | Lasts | Sent to |
| --- | --- | --- | --- |
| `__Host-sl_access` | Random access token | 10 minutes | Whole site |
| `__Secure-sl_refresh` | Refresh token | 60 minutes idle, 12 hours in total | `/api/v1/auth` |
| `__Secure-sl_challenge` | Password accepted, next step still needed | 5 minutes | `/api/v1/auth` |
| `__Secure-sl_provider` | Sign-in that continues at Google or Microsoft | 10 minutes | `/api/v1/auth` |
| `__Secure-sl_live` | Signed real-time token | 60 seconds | `/live` |
| `__Host-sl_link` | Signed-link secret | Until the link expires | Whole site |

All are HTTP-only, secure and limited to this site. The access, refresh and challenge tokens are the tenant ID and 32 random bytes. The core stores only their hashes and checks them in the database on every request (API-20). No token is ever returned in a response body.

### 4.2 Endpoints

| Endpoint | Phase | Purpose | Who | Request | Response |
| --- | --- | --- | --- | --- | --- |
| `GET /auth/workspaces/{address}` | 3 | Show the company name, before sign-in | Public | none | `companyName` |
| `POST /auth/sign-in` | 3 | Check workspace, email and password | Public | `workspace`, `email`, `password` | `SignInResult` |
| `POST /auth/two-factor` | 3 | Send the one-time code | Challenge | `code` | `SignInResult` |
| `POST /auth/two-factor/recovery` | 3 | Use a recovery code instead | Challenge | `recoveryCode` | `SignInResult` |
| `POST /auth/two-factor/setup` | 3 | Start two-factor set-up | Challenge or signed in | none | `secret`, `otpauthUri`. Shown once |
| `POST /auth/two-factor/confirm` | 3 | Finish set-up with a first code | Challenge or signed in | `code` | `TwoFactorConfirmed`. Shown once |
| `GET /auth/providers` | 3 | See which other ways to sign in are switched on | Public | none | `providers`: `google`, `microsoft` or none |
| `POST /auth/{provider}/start` | 3 | Get the address at Google or Microsoft to continue at | Public | `workspace` or `invitation`, `returnPath?` | `location` |
| `GET /auth/{provider}/callback` | 3 | Return from Google or Microsoft | Public | Set by the provider | Redirect to our own page |
| `POST /auth/refresh` | 3 | Renew the session | Refresh cookie | none | `Session` |
| `GET /auth/session` | 3 | Current user, roles, tenant and time left | Signed in, Client | none | `Session` |
| `POST /auth/sign-out` | 3 | End this session or all of them | Signed in, Client | `everywhere` | 204 |
| `POST /auth/password-reset` | 3 | Ask for a reset email | Public | `workspace`, `email` | 202, always the same |
| `POST /auth/password-reset/confirm` | 3 | Set a new password. Ends all sessions | Public | `token`, `newPassword` | 204 |
| `GET /auth/invitations/{token}` | 3 | Show who invited the person | Public | none | `companyName`, `email` |
| `POST /auth/invitations/{token}/accept` | 3 | Accept, with a password. Google or Microsoft users start at `/auth/{provider}/start` instead | Public | `name`, `password` | `SignInResult` |

```ts
SignInResult = {
  status: "signed_in" | "two_factor_required" | "two_factor_setup_required"
}
TwoFactorConfirmed = { status: "signed_in", recoveryCodes }   // ten codes
Session = {
  user: { id, name, email, kind, timeZone },
  tenant: { id, name, logoUrl? },
  roles: [{ role, departmentId?, branchId? }],
  areas: ["workspace" | "studio" | "portal" | "admin"],
  idleExpiresAt, expiresAt
}
```

- **Workspace first.** The sign-in page asks for the workspace address first and remembers it in the browser. It then shows the company name, so people see that they are in the right place. Anyone who knows or guesses an address can therefore learn which company uses it (API-27). An unknown and a suspended workspace both give 404. Every account is then looked up inside that workspace only (API-19).
- **Same answer for everyone.** Sign-in and password reset never reveal whether an email exists. An unknown workspace, an unknown email, a wrong password and a locked account give the same message and take similar time. The work of a password reset starts after the answer.
- **Lockout.** Ten wrong passwords or codes lock the account for 15 minutes. Both count together, and only a complete sign-in or a password reset starts the count again. The user is told by email. The password step never says that an account is locked. The code step does, with `account_locked` and the time left, because the password was already accepted there (API-28).
- **Codes.** A one-time code works once. Set-up shows ten recovery codes, once. Each works one time, and only a hash is stored.
- **New workspaces.** There is no endpoint for this in the MVP (API-2). A Swift Lab operator runs a recorded command with the company name, workspace address, industry, country, data region, monthly token budget, and the admin's name and email. The command accepts only operator IDs from a configured list, and every event it causes holds that ID (API-16). It creates the workspace on the free `pilot` plan and sends the first admin an invitation. The admin accepts it like any other invitation and must set up two-factor sign-in. An invitation that is not accepted expires after 7 days, and the operator can send it again.
- **Links in email.** An invitation lasts 7 days and a password reset 1 hour. Each works once, and a new one ends the earlier ones. Only a hash is stored. An invitation opens `/invitation#<token>` in the web app: browsers never send the part after `#`, so the token stays out of server logs (API-17).
- **Several tabs.** Using an old refresh token ends the session, so the web app lets only one tab refresh at a time.
- **Idle time.** `GET /auth/session` and automatic checks do not count as activity. Otherwise an open tab would never sign out.
- **Return paths.** `returnPath` must be a path on our own site. Anything else is ignored.
- **Google and Microsoft.** Each is off until its keys are set. `GET /auth/providers` tells the sign-in page which buttons to show.
  - **Linking.** A Google or Microsoft account is linked only when the person opens their own invitation and continues with it (API-25). Any account can be used, because the invitation proves who the person is. The core asks only for the account's ID and never uses its email address, which its owner could change.
  - **Signing in.** The workspace address comes first here too. An account that is not linked in that workspace gets the same answer as an unknown workspace. Lockout, deactivation and two-factor sign-in apply as with a password.
  - **Checks.** Each sign-in has its own random state, nonce and code verifier, kept in a cookie and used once. The invitation travels in the body and the cookie, never in a web address.
  - **Problems.** After the return, the browser always lands on one of our own pages: the `returnPath`, `/sign-in?next=<status>` when a code is needed, or `/sign-in?problem=<code>&reference=<request ID>`. A problem with an invitation goes to `/invitation` instead.
  - **Password.** Someone without a password can set one with a password reset.
- **Lost phone.** A person uses a recovery code. Without one, a tenant admin resets a colleague's two-factor sign-in, but never their own. If no other admin with two-factor sign-in is left, a Swift Lab operator resets it with a recorded command, after checking identity (API-21). A reset removes the recovery codes and ends every session. Every reset and every used recovery code is an event.

## 5. Tenant, users and settings

Requirements: FR-TEN-02 to FR-TEN-04, BE-TEN-04, FE-AUTH-03, FE-ADM-01, FE-POR-03.

| Endpoint | Phase | Purpose | Who | Request | Response |
| --- | --- | --- | --- | --- | --- |
| `PATCH /me` | 3 | Change own name or time zone | Signed in, Client | `name?`, `timeZone?` | `Session` |
| `POST /me/password` | 3 | Change own password. Ends other sessions | Signed in, Client | `currentPassword`, `newPassword` | 204 |
| `POST /me/two-factor/disable` | Not planned yet | Turn off own two-factor sign-in. Refused for tenant admins | Signed in, Client | `password` or `code` | 204 |
| `GET /me/recovery-codes` | Not planned yet | See how many codes are left | Signed in, Client | none | `remaining` |
| `POST /me/recovery-codes` | Not planned yet | Make ten new codes. The old ones stop working | Signed in, Client | `password` or `code` | `recoveryCodes`. Shown once |
| `GET /me/sessions` | Not planned yet | List own signed-in devices | Signed in, Client | none | List of `{ id, device, lastSeenAt, isCurrent }` |
| `POST /me/sessions/{sessionId}/sign-out` | Not planned yet | Sign out one device | Signed in, Client | none | 204 |
| `GET /users` | 3 | List and search users | Admin | Filters `q`, `status`, `role`, `departmentId` | List of `User` |
| `POST /users` **K** | 3 | Invite by email | Admin | `email`, `name`, `kind`, `roles[]`, `departmentId?`, `branchId?`, `organisationId?` | 201 `User` |
| `GET /users/{userId}` | 3 | One user with roles | Admin | none | `User` |
| `PATCH /users/{userId}` | 3 | Change name, department or branch | Admin | Those fields | `User` |
| `PUT /users/{userId}/roles` | 3 | Replace built-in roles | Admin | `roles[]` | `User` |
| `POST /users/{userId}/invitation` | 3 | Send the invitation again | Admin | none | 202 |
| `POST /users/{userId}/deactivate` | 3 | Block sign-in and end sessions at once | Admin | none | `User` |
| `POST /users/{userId}/reactivate` | 3 | Allow sign-in again | Admin | none | `User` |
| `POST /users/{userId}/two-factor-reset` | 3 | Remove a lost device and end sessions | Admin | none | 204 |
| `GET /departments` | 3 | List departments | Signed in | none | List of `Department` |
| `POST /departments` **K** | 3 | Add | Admin | `name`, `ownerUserId?` | 201 `Department` |
| `PATCH /departments/{departmentId}` | 3 | Change | Admin | Same fields | `Department` |
| `GET /branches` | 13 | List branches | Signed in | none | List of `Branch` |
| `POST /branches` **K** | 13 | Add | Admin | `name` | 201 `Branch` |
| `PATCH /branches/{branchId}` | 13 | Rename | Admin | `name` | `Branch` |
| `GET /settings` | 7 | Read tenant settings | Admin | none | `Settings` |
| `PATCH /settings` | 7 | Change settings | Admin | `name`, `timeZone`, `defaultNotifications`, `excludedAiProviders` | `Settings` |
| `GET /settings/working-calendar` | 20 | Read working days, hours and holidays | Admin, Owner, Builder | none | `WorkingCalendar` |
| `PUT /settings/working-calendar` | 20 | Replace working days, hours and exceptions | Admin | `workingDays`, `exceptions` | `WorkingCalendar` |
| `PUT /settings/logo` | 25 | Upload the logo | Admin | PNG file, 1 MB at most | `logoUrl` |
| `GET /settings/logo` | 25 | Read the logo | Signed in, Client | none | PNG file |
| `GET /settings/payment-providers` | 22 | See which providers can be used | Admin | none | `[{ provider, isEnabled, isReady }]` |
| `PUT /settings/payment-providers/{provider}` | 22 | Switch a provider on or off | Admin | `isEnabled` | Same item |

```ts
User = { id, name, email, kind, status, roles: [{ role, departmentId?, branchId? }],
         departmentId?, branchId?, organisationId?, twoFactorEnabled, lastSeenAt?, allowedActions }
Department = { id, name, ownerUserId? }
Branch = { id, name }
Settings = { name, slug, industry, country, timeZone, plan, dataRegion,
             defaultNotifications: [{ kind, inApp, email }],
             excludedAiProviders, monthlyTokenBudget, agentsDisabled }
WorkingCalendar = { timeZone, workingDays: [{ weekday, startsAt, endsAt }],
                    publicHolidays: [{ date, name }], exceptions: [{ date, name, isWorkingDay }] }
```

- The operator sets `plan` and `monthlyTokenBudget`. The API only shows them.
- **Workspace address.** `slug` has lowercase letters, digits and single hyphens between them, and 3 to 40 characters. `admin`, `api`, `app`, `www`, `support`, `status` and `docs` are reserved (API-14). It is set when the operator creates the workspace, and the API only shows it.
- The last active tenant admin cannot be deactivated or lose the role (409).
- **My account (API-36).** A person turns on two-factor sign-in with the two set-up endpoints in section 4.2. Turning it off, or making new recovery codes, needs the password or a current code. Wrong ones count towards the lockout. Tenant admins cannot turn it off (403). Both are events, and the person is told by email. `device` is a short name made from the browser's own description.
- **For now, only staff can be invited.** A request with `kind: external` or an `organisationId` is refused with 422 until phase 25, and one with a `branchId` until phase 13.
- Only the manager role can be limited to a department. A person can have no role at all.
- The invitation email is sent after the person is saved. If it fails, an admin sends it again.
- Someone who was deactivated before accepting returns to `invited` when reactivated, and needs a new invitation.
- `allowedActions` of a `User`: `update`, `change_roles`, `resend_invitation`, `deactivate`, `reactivate`, `reset_two_factor`.
- **Working calendar.** It is set once per workspace. Process owners and builders can only read it. A new workspace starts with Monday to Friday, 09:00 to 17:00, in the tenant's time zone. `publicHolidays` is read only: Swift Lab operators load the Nigerian public holidays each year and add days that the government announces later. With `exceptions` a tenant closes on another day, or works on a public holiday.
- Business hours count only time inside working hours. With an 8-hour day, 24 business hours are 3 working days. A change to the calendar moves deadlines that are still open.
- Provider keys never pass through this API. `isReady` says only whether a key is set.

## 6. Files

Requirements: FR-INT-01, FE-INT-01, FE-INT-02, BE-SEC-06.

SOPs and attachments use the same four steps. The file goes straight from the browser to storage, so a dropped connection loses only one part.

| Step | What happens |
| --- | --- |
| 1. Create | The browser sends the name, type, size and SHA-256 hash. The core checks the limits and creates the row |
| 2. Get links | The core returns one signed link per 5 MB part, valid for 15 minutes, and says which parts have already arrived. Calling it again resumes an interrupted upload |
| 3. Send parts | The browser sends each missing part to storage |
| 4. Complete | The core joins the parts, checks the real type, size and hash, then scans the file. The reply says whether it is clean |

| Endpoint | Phase | Purpose | Who | Request | Response |
| --- | --- | --- | --- | --- | --- |
| `POST /sop-documents` **K** | 4 | Start an SOP upload, or send pasted text | Owner | `processId`, `name`, and either `contentType`, `sizeBytes`, `sha256` or `text` | 201 `SopDocument` |
| `POST /sop-documents/{documentId}/upload-links` | 4 | Get links for missing parts | Owner | none | `UploadLinks` |
| `POST /sop-documents/{documentId}/complete` | 4 | Check and scan | Owner | none | `SopDocument` |
| `GET /sop-documents/{documentId}/download` | 6 | Open the original | Owner, Builder | none | `url`, `expiresAt` |
| `POST /attachments` **K** | 13 | Start an attachment upload | Role, Client | `name`, `contentType`, `sizeBytes`, `sha256`, `recordId?`, `visibility` | 201 `Attachment` |
| `POST /attachments/{attachmentId}/upload-links` | 13 | Get links for missing parts | The uploader | none | `UploadLinks` |
| `POST /attachments/{attachmentId}/complete` | 13 | Check and scan | The uploader | none | `Attachment` |
| `GET /attachments/{attachmentId}/download` | 13 | Open a file | Anyone who may see it | none | `url`, `expiresAt` |
| `PATCH /attachments/{attachmentId}` | 19 | Share with the client, or allow AI use | Role | `visibility?`, `aiUse?` | `Attachment` |

```ts
UploadLinks = { partSizeBytes, expiresAt, parts: [{ partNumber, url?, isUploaded }] }
SopDocument = { id, processId, name, contentType, sizeBytes, scanStatus, uploadedBy, createdAt }
Attachment  = { id, recordId?, name, contentType, sizeBytes, scanStatus, visibility, aiUse,
                fieldKey?, uploadedBy, createdAt, allowedActions }
```

| File | Types | Largest |
| --- | --- | --- |
| SOP | PDF, Word (`.docx`), pasted text | 25 MB and 50 pages. The page limit is checked during conversion |
| Attachment | PDF, Word, Excel (`.xlsx`), JPEG, PNG, WebP | 25 MB |

- A file that fails a check is deleted. Nobody can download a file until it is clean.
- `scanStatus` is `pending`, `clean`, `infected` or `rejected`. An SOP is `rejected` when its type is wrong, when its content is not what was announced, or when nobody finished the upload within 24 hours (API-39). It cannot be continued.
- The real type comes from the content. A Word file with macros is refused.
- A refused file gives an error: `file_type_not_allowed`, `file_changed` or `file_infected`. Asking again gives `invalid_state`, or `file_infected` again.
- If parts are missing, "Complete" gives `invalid_state` and changes nothing. If storage or the scanner is down, it gives `dependency_unavailable`. The file stays, and "Complete" can be sent again without uploading again.
- Pasted text is stored and scanned at once, so the first reply already says that it is clean.
- An attachment may be uploaded before its record exists, because a new request can need a file. It is visible only to its uploader and is deleted after 24 hours if it is not used (API-4).
- Download links last 5 minutes, always save the file rather than opening it in the page, and are created only after a permission check.
- `aiUse` starts as `blocked`. The core refuses `allowed` for any file on a payment step or payment field, whoever asks.

## 7. Processes and SOP intake

Requirements: FR-TEN-04, FR-INT-01 to FR-INT-07 except the deferred ones, FR-PIP-01, FR-PIP-06, FR-PIP-14, FR-PIP-15, FR-CLQ-01 to FR-CLQ-04, FE-INT-03 to FE-INT-05, FE-BPE-01.

| Endpoint | Phase | Purpose | Who | Request | Response |
| --- | --- | --- | --- | --- | --- |
| `GET /processes` | 3 | List processes by department | Signed in, only those they may see | Filters `departmentId`, `status`, `q` | List of `Process` |
| `POST /processes` **K** | 3 | Create a process | Owner, Builder | `departmentId`, `name`, `ownerUserId`, `recordPrefix` | 201 `Process` |
| `GET /processes/owners` | 3 | People who can own a process (API-29) | Owner, Builder, Admin | none | List of `{ id, name }` |
| `GET /processes/{processId}` | 3 | One process | As in the list | none | `Process` |
| `PATCH /processes/{processId}` | 3 | Rename or change owner. An admin may only change the owner (API-24) | Owner, Admin | `name?`, `ownerUserId?` | `Process` |
| `GET /processes/{processId}/roles` | 12 | Process roles and their members | Admin, Owner | none | `[{ id, roleKey, name, isExternal, members }]` |
| `PUT /processes/{processId}/roles/{roleId}/members` | 12 | Set who holds a role | Admin | `userIds[]` | Same item |
| `GET /processes/{processId}/inbound-address` | 18 | Email address of the process | Admin, Owner | none | `address?`, `isEnabled` |
| `PUT /processes/{processId}/inbound-address` | 18 | Switch it on or off | Admin | `isEnabled` | Same item |
| `POST /intake-jobs` **K** | 4 | Start a job for a clean SOP | Owner | `sopDocumentId` | 202 `IntakeJob` |
| `GET /intake-jobs` | 6 | Jobs of a process | Owner | Filters `processId`, `state` | List of `IntakeJob` |
| `GET /intake-jobs/{jobId}` | 6 | State, progress and cost | Owner | none | `IntakeJob` |
| `GET /intake-jobs/{jobId}/sections` | 6 | Sections and their labels | Owner | none | List of `Section` |
| `GET /intake-jobs/{jobId}/blocks` | 6 | Source text for a passage | Owner, Builder | Filters `firstBlock`, `lastBlock` | List of `{ blockNumber, page?, kind, content }` |
| `GET /intake-jobs/{jobId}/sub-jobs` | 9 | AI sub-jobs with model, tokens, cost and errors | Owner | Filter `state` | List of `SubJob` |
| `POST /intake-jobs/{jobId}/cancel` | 9 | Stop the job | Owner | none | `IntakeJob` |
| `POST /intake-jobs/{jobId}/sub-jobs/{subJobId}/rerun` **K** | 9 | Run a failed sub-job again | Owner | none | 202 `IntakeJob` |
| `GET /intake-jobs/{jobId}/questions` | 10 | Questions, most important first | Owner | Filter `status`. `limit` is 10 by default and at most | List of `Question` |
| `POST /questions/{questionId}/answer` **K** | 10 | Answer and update the draft | Owner | `answer` | `Question` with `changeSummary` |
| `POST /questions/{questionId}/skip` **K** | 10 | Skip, and mark the item as unresolved | Owner | none | `Question` |

```ts
Process = { id, name, department: { id, name }, owner: { id, name }, status,
            liveVersion?: { id, versionNumber }, testVersion?: { id, versionNumber },
            openDraftId?, allowedActions }
IntakeJob = { id, processId, sopDocumentId, state, progress: { sectionsDone, sectionsTotal },
              draftId?, openQuestions, costMicroUsd, errorCode?, errorMessage?,
              requestedBy, createdAt, finishedAt?, allowedActions }
Section = { id, position, title, label, aiAllowed, firstBlock, lastBlock }
SubJob = { id, sectionId?, taskType, state, attempts, model?, inputTokens, outputTokens,
           costMicroUsd, durationMs?, errorCode?, allowedActions }
Question = { id, elementId, question, answerType, options?, sourceAnchor?, status,
             answer?, changeSummary? }
```

- Answers are structured: `answerType` is `role`, `step`, `duration`, `choice` or `yes_no` (API-5). The core changes the draft by rule, without AI.
- When no question is open, the job moves from `waiting_for_answers` to `ready_for_review`.
- To retry after `error` or `cancelled`, start a new job for the same document. Finished sections come from the cache.
- **One working job (API-42).** A document has at most one job in `queued`, `converting`, `planning`, `running` or `waiting_for_answers`. Starting another returns `intake_job_active` with the ID and state of that job. A new job may start from `ready_for_review`, `needs_review`, `cancelled` or `error`. A unique index in the database enforces this, so two requests at the same moment cannot both get through.
- A repeat with the same `Idempotency-Key` returns the first job, not `intake_job_active` (section 2.5). While the first request is still running, it gets `request_in_progress` and can be sent again.
- The job, its event and its message are saved together. Only a `clean` document can start a job.
- **Replacing a draft (API-43).** An open draft does not stop a new job. The web app warns first: "This will replace the current draft when the new one is ready". This includes a draft that was built by hand.
- While the job asks its questions, its draft is `preparing` and the current draft stays open. When the job reaches `ready_for_review` or `needs_review`, one transaction marks the current draft `replaced` and makes the new one `editing`. A failed or cancelled job changes nothing, and a replaced draft stays in the history.
- If the open draft waits for approval (`submitted`), `POST /intake-jobs` returns `draft_exists`. The owner decides on that draft first.
- Payment sections have `label: "payment"` and `aiAllowed: false`. The screen shows "Set up manually, no AI".

## 8. Blueprints, versions and test space

Requirements: FR-BPE-01 to FR-BPE-08, FR-GEN-01 to FR-GEN-04, FR-GEN-08, FR-GEN-09, BE-BPS-01 to BE-BPS-06, BE-RUN-08, FE-BPE-02 to FE-BPE-09.

| Endpoint | Phase | Purpose | Who | Request | Response |
| --- | --- | --- | --- | --- | --- |
| `GET /blueprint-templates` | 11 | List templates | Owner, Builder | none | `[{ key, name }]` |
| `POST /processes/{processId}/drafts` **K** | 11 | Start a draft | Owner, Builder | `source`: `blank`, `template` or `version`, with `templateKey?` or `versionId?` | 201 `Draft` |
| `GET /drafts/{draftId}` | 11 | Read a draft | Owner, Builder | none | `Draft` |
| `PUT /drafts/{draftId}` | 11 | Save | Owner, Builder | `revision`, `content` | `revision`, `problems[]` |
| `POST /drafts/{draftId}/submit` | 12 | Ask the owner to approve | Owner, Builder | `revision` | `Draft` |
| `POST /drafts/{draftId}/reviews` **K** | 12 | Approve, or ask for changes | Owner | `revision`, `decision`, `comment?` | `Draft`, with `versionId` when approved |
| `POST /drafts/{draftId}/discard` | 11 | Drop the draft | Owner | none | `Draft` |
| `GET /processes/{processId}/versions` | 12 | Versions, newest first | Owner, Builder | none | List of `Version` |
| `GET /versions/{versionId}` | 12 | One version with its content | Owner, Builder | none | `Version` with `content` |
| `GET /processes/{processId}/comparison` | 12 | Differences between two Blueprints | Owner, Builder | `baseVersionId`, then `versionId` or `draftId` | `Comparison` |
| `POST /versions/{versionId}/releases` **K** | 12 | Send to test, or publish live | Owner | `stage`: `test` or `live` | `Version` |
| `POST /versions/{versionId}/send-back` **K** | 12 | Withdraw a version that is not live and open a new draft from it | Owner | `comment` | 201 `Draft` |
| `POST /processes/{processId}/test-cases` **K** | 16 | Start a sample case | Owner, Builder | `fields`, `startNodeKey?`, `agentMode?`: `simulated` or `real` | 201 `Record` |
| `GET /versions/{versionId}/test-estimate` | 19 | Estimated cost of a test case with real AI | Owner | none | `estimatedTokens`, `estimatedCostMicroUsd`, `budget`: `ok`, `near_limit` or `used_up` |
| `POST /test-cases/{recordId}/advance-time` **K** | 16 | Move the time of one test case forward | Owner, Builder | One of `duration`, `workingDays` or `until`: `next_deadline` | `Record` |
| `POST /processes/{processId}/run-migrations` **K** | 16 | Preview or move open records to a newer version | Owner | `toVersionId`, `recordIds?`, `isPreview` | `[{ record: { id, reference }, result: "can_move", "moved" or "stays", reason? }]` |

```ts
Draft = { id, processId, basedOnVersionId?, status, revision, schemaVersion, content,
          problems: [Problem], updatedBy?, updatedAt, allowedActions }
Problem = { elementId, code, severity: "must_fix" | "warning", message }
Version = { id, processId, versionNumber, approvedBy, approvedAt, comment?,
            releases: [{ stage, releasedBy, releasedAt }], sentBack?: { by, at, comment },
            finishedTestCases, untestedPaths: [{ transitionId, name }], allowedActions }
Comparison = { added: [Change], removed: [Change], changed: [Change] }
Change = { elementId, elementType, name, before?, after?, sourceAnchor? }
```

- `content` follows the Blueprint schema in `contracts/json-schema/`. A draft may be incomplete, but it must have the right structure.
- Saving with an old `revision` returns `stale_version`. Nothing is overwritten.
- Approval is refused while a `must_fix` problem remains, including an agent on a payment step or an agent that is granted a money field.
- `amountKind` on a money field says that it holds the quote or invoice amount. `canSeeAmounts` on a role lets it see business amounts (section 3). A missing mark means no.
- A condition compares a field with `value` or with `otherField`, never both. Money is in whole kobo. The core refuses to publish a comparison of two fields with different types or currencies.
- `onTaken` on a transition that leaves a decision, and `onLate` on an exception, name an action and a role: `{ "action": "open_case", "roleId": "inside_sales" }`. `onLate`, like `onLimit` on a loop, can also be `escalate`.
- `stateId` on a step is the state the record takes when that step starts.
- `isIrreversible` marks a task, approval, agent task or sub-process that cannot be undone, such as a delivery. `process.cancellationEscalationRoleId` and `process.cancellationFinalEscalationRoleId` name the roles told when Finance is late (section 9.1). If a process has a payment step, a missing role is `must_fix`, and no step marked `isIrreversible` is a `warning`.
- A version goes live only after it has been released to test and at least one test case has run from start to end on that exact version. A cancelled or unfinished test case does not count, and does not block. `untestedPaths` is only a reminder.
- **Sending back (API-33).** `send-back` works on a version that is not live. The version stays as it was approved and is marked `withdrawn`. The new draft is a copy of it, and the next approval gets a new number. `comment` is required here, and also when the owner asks for changes to a draft that is not approved yet. The builder is notified. If the process already has an open draft, the reply is `draft_exists`.
- **Moving open records (API-34).** Without `recordIds`, the preview covers every open record. A record moves completely or not at all. It stays when any of its current steps, on every parallel path, is missing in the new version, when a step or connection directly before or after a current step differs, or while Finance decides on its cancellation. The core checks again when it moves the record. Each move is in the record's timeline and cannot be undone.
- Publishing and moving records are offered only on screens of at least 1024 px. This is a rule of the web app. The core checks who the person is, not their screen.
- **Agent steps (API-31).** Each has an action type with a highest level: `read_and_summarise` 3, `draft_for_review` 1, `update_internal_fields` 3, `client_message` 1 and `delete_data` 1. A higher level is a `must_fix` problem. At level 3 the step also needs `maxActionsPerDay` and `changeableFieldIds`, and has `lowerAfterFailures`, the number of errors or rejections after which it drops to level 1. It can have a condition on the record. Payment and money fields can never be changeable fields.
- **Quick answers.** A task step can have quick answers, each with a label and what it fills in: a fixed value, the value of another field, or nothing. `Form` returns them with the values already worked out. They cannot fill a payment field.
- **When the approver cannot decide (API-37).** An approval step can name a role that decides instead. Without one, it is the process owner. If the approval depends on a value limit, a missing role, or a role without `canSeeAmounts`, is `must_fix`. Payment steps and the decision on a cancellation have no fallback. The person who takes over must also pass the rule on earlier steps. If nobody passes, the step stays open for a tenant admin (API-45, section 10).
- Test cases use the normal task endpoints. There, and only there, the caller may send `actingRoleKey` to act as another role. It is recorded, and refused on a live run. There, the rule that different people must do certain steps compares roles, not people.
- **Test clock (API-35).** Time moves forward only, and only for that test case. `testClock` on the record gives its current time.
- **Agents in tests (API-35).** They are `simulated` unless the owner chooses `real`. A simulated agent makes no AI call. Real use counts against the token budget and is marked as a test. When the budget is used up, `real` returns `ai_budget_used`.
- Test cases send no email to clients and create no payment requests.

## 9. Records and search

Requirements: FR-RUN-01, FR-RUN-06, FR-RUN-07, FR-GEN-02, FR-API-05, FE-WRK-03, FE-WRK-05, FE-POR-04.

| Endpoint | Phase | Purpose | Who | Request | Response |
| --- | --- | --- | --- | --- | --- |
| `GET /search` | 13 | Find records, processes and people | Signed in | `q`, 2 characters or more | `{ records[], processes[], people[] }`, 5 of each at most |
| `GET /processes/{processId}/record-types` | 13 | Fields, for lists, filters and forms | Anyone who sees the process | none | `[{ key, name, fields: [Field], states }]` |
| `GET /processes/{processId}/start-form` | 13 | Form for a new record | Role | none | `Form` |
| `GET /processes/{processId}/records` | 13 | List and filter | Section 3 rule | `q`, `state`, `status`, `ownerUserId`, `organisationId`, `createdFrom`, `createdTo`, `field.<key>`, `isTest`, `sort` | List of `RecordSummary` |
| `GET /processes/{processId}/records/export` | 23 | Same list as a file | Section 3 rule | Same filters, `format`: `csv` or `xlsx` | File |
| `POST /processes/{processId}/records` **K** | 13 | Create a record and start its run | Role | `fields`, `organisationId?`, `personId?` | 201 `Record` |
| `GET /records/{recordId}` | 13 | One record | Section 3 rule | none | `Record` |
| `PATCH /records/{recordId}` | 13 | Correct fields | Role, if the Blueprint allows it | `rowVersion`, `fields` | `Record` |
| `POST /records/{recordId}/cancellation` **K** | 14 | Cancel the record | Owner | `rowVersion`, `reason` | 200 `Record` when cancelled, 202 `Record` when Finance must approve |
| `GET /records/{recordId}/timeline` | 13 | All actions, comments, files and agent activity | Section 3 rule | Filter `kind` | List of `TimelineEntry` |
| `GET /records/{recordId}/attachments` | 13 | Files | Section 3 rule | none | List of `Attachment` |
| `GET /records/{recordId}/comments` | 13 | Comments | Section 3 rule | none | List of `Comment` |
| `POST /records/{recordId}/comments` **K** | 13 | Add a comment | Role, Owner, Manager | `body`, `visibility` | 201 `Comment` |
| `DELETE /comments/{commentId}` | 13 | Remove own comment. Its place stays | The author | none | 204 |
| `GET /records/{recordId}/payments` | 21 | Each payment request and transaction, read live from payments | Payment role | none | `[RecordPayment]` |
| `GET /records/{recordId}/supplier-payments` | 21 | Payments to suppliers that Finance recorded | Payment role | none | `[SupplierPayment]` |
| `POST /records/{recordId}/supplier-payments` **K** | 21 | Record a payment to a supplier, made outside Swift Lab | Payment role | `method`, `reference`, `amount`, `paidOn`, `proofId`, `supplierId?`, `note?` | 201 `SupplierPayment` |
| `POST /records/{recordId}/supplier-payment-proofs` **K** | 21 | Start the upload of a proof file for it | Payment role | `name`, `contentType`, `sizeBytes`, `sha256` | 201 `PaymentProof` |
| `POST /records/{recordId}/access-links` **K** | 20 | Email the client a new signed link | Role | `personId` | 201 `id`, `expiresAt` |
| `POST /access-links/{linkId}/revoke` | 20 | Cancel a link | Role | none | 204 |
| `GET /organisations` | 20 | Search clients and suppliers | Signed in | `q`, `kind` | List of `Organisation` |
| `POST /organisations` **K** | 20 | Add | Role | `name`, `kind` | 201 `Organisation` |
| `GET /people` | 20 | Search contacts | Signed in | `q`, `organisationId` | List of `Person` |
| `POST /people` **K** | 20 | Add | Role | `name`, `email?`, `phone?`, `organisationId?` | 201 `Person` |

```ts
RecordSummary = { id, reference, title, state: { key, name }, status, owner?, organisation?,
                  dueAt?, amounts?: BusinessAmounts, paymentState?: "waiting" | "confirmed", mark?: "delivered_during_cancellation_review",
                  isTest, createdAt, updatedAt }
BusinessAmounts = { quoteTotal?: Money, invoiceAmount?: Money, amountDue?: Money, amountPaid?: Money,
                    paymentStatus?, dueOn? }
Record = RecordSummary & { process, versionNumber, rowVersion, fields, fieldDefinitions: [Field],
                  person?, openTasks: [TaskSummary], cancellation?: Cancellation,
                  testClock?, allowedActions }
Cancellation = { status: "waiting_for_finance" | "done" | "refused", reason, requestedBy, requestedAt,
                 decisionDueAt?, escalations: [{ role, dueAt, notifiedAt? }], heldSteps: [{ key, name }],
                 deliveredDuringReviewAt?, decidedBy?, decidedAt?, comment? }
Form = { fields: [Field], submitLabel, quickAnswers?: [{ id, label, values: [{ key, value }] }] }
Field = { key, name, type, isRequired, isReadOnly, options?, min?, max?, helpText?, isPayment }
TimelineEntry = { id, kind, at, actor: { type, id?, name }, action, fromState?, toState?, text?,
                  commentId?, attachmentId?, agentActionId? }
Comment = { id, author, body?, visibility, createdAt, isRemoved }
Organisation = { id, name, kind }
Person = { id, name, email?, phone?, organisationId? }
RecordPayment = { id, purpose, amount: Money, paid: Money, status, dueOn?,
            transactions: [{ method, provider?, manualReference?, paid: Money, paidAt?, status, proofId?, recordedBy? }] }
```

- Field `type` values are those of the Blueprint schema, such as `money`, `percent`, `file`, `enum`, `list` and `ref`.
- `paymentState` is `confirmed` once Finance has confirmed the payment, and `waiting` before that. It is missing when the record has no payment step, or the person has no role in the process.
- `paymentStatus` is one of `not_paid`, `checking`, `part_paid`, `paid`, `failed`, `overdue` and `cancelled`. `amountDue` is what was asked for and is not yet paid.
- `manualReference` is what Finance typed for a bank transfer or cash. A provider's reference is never returned.
- Search returns only what the person may see, and never searches amounts.
- An export needs the same permission as the list and is recorded as an event. Cells that start with `=`, `+`, `-` or `@` are made harmless.
- A signed link is sent only by email. It is never returned to staff. It lasts 14 days (API-6).
- Prices for quotes are loaded as set-up data. They have no endpoint in the MVP.

### 9.1 Cancelling a record

- Only a process owner of that process can cancel, and `reason` is required. Agents, other roles, email and the portal cannot.
- **No money received:** in one transaction, the record and its runs become `cancelled`. Open tasks, timers and waits are cancelled, late agent results are refused, and the events `events.domain.record` and `events.domain.run` are written with the action `cancelled`. The reason is on the record and in the timeline, not in the event.
- **Payment confirmed, or any money received:** Finance gets a task of kind `cancellation`. A person with the payment role decides with `POST /tasks/{taskId}/decision`. The person who asked cannot decide. The task's `facts` list the steps marked `isIrreversible` that are already done or in progress.
- **While Finance decides,** steps marked `isIrreversible` that have not started are held, and all other work continues:
  - A marked step that the run reaches does not start. It creates no task and sends nothing to an agent.
  - A marked task that is open but not started is held too. It has `isHeld: true`, and starting or closing it returns `step_held`. A marked approval is always held, because the decision itself is what cannot be undone. A late agent result is kept and not applied.
  - **A marked task already in progress may be finished,** so a driver on the road can still record proof of delivery. A task is in progress once its assignee has used `POST /tasks/{taskId}/start`. Being assigned is not enough.
  - Finishing it sets the record's `mark` to `delivered_during_cancellation_review`, shown as "Delivered during cancellation review", and notifies Finance at once. The mark stays, whatever Finance decides. The next marked step is held as usual.
  - The time limits of held steps stop. `cancellation.heldSteps` lists the steps, so people can see why nothing happens.
- **Finance has 24 business hours** (`decisionDueAt`), counted with the tenant's working calendar (section 5). Without a decision, two roles are notified, once each:
  - After 24 business hours, the role in `cancellationEscalationRoleId`: the Sales Manager in the procurement pilot.
  - After 48 business hours, the role in `cancellationFinalEscalationRoleId`: the Managing Director in the procurement pilot.
  - Neither role can decide. The hold stays until Finance does.
- **Refused:** in one transaction, held steps resume without any action by a person. Their due times move by the length of the hold.
- **Approved:** the record is cancelled as in the first case, including the held steps and a delivery still in progress.
- The request and each step's start and completion lock the same runs. A delivery started at the same moment is therefore either in progress before the request or held after it, never both.
- If the payment service cannot be reached, the core uses the last payment status it holds. Afterwards, a worker cancels open payment requests, so that no new checkout link can be made.
- Money that arrives after cancelling is recorded and Finance is notified. The record stays cancelled.
- **People handle refunds,** in the provider's own dashboard or at the bank. No endpoint, agent or service sends a refund.
- A cancelled record cannot be opened again. The client sees the state "Cancelled", without the reason.

## 10. Tasks, approvals and cases

Requirements: FR-RUN-02 to FR-RUN-05, BE-RUN-02, BE-RUN-03, FE-WRK-01, FE-WRK-02, FE-WRK-04, FE-NFR-12.

| Endpoint | Phase | Purpose | Who | Request | Response |
| --- | --- | --- | --- | --- | --- |
| `GET /tasks` | 13 | Own inbox, most urgent first | Signed in | `status`, `kind`, `processId`, `assigned`: `me`, `my_roles` or `any`, `isTest`, `sort` | List of `TaskSummary` |
| `GET /tasks/{taskId}` | 13 | One task with its form or facts | Role | none | `Task` |
| `PUT /tasks/{taskId}/form-draft` | 13 | Save an unfinished form | Role | `form` | 204 |
| `POST /tasks/{taskId}/start` **K** | 20 | Start a task marked `isIrreversible`, such as leaving with a delivery | The assignee | none | `Task` |
| `POST /tasks/{taskId}/complete` **K** | 13 | Submit a normal task | Role | `form` | `TaskResult` |
| `POST /tasks/{taskId}/decision` **K** | 14 | Decide an approval, an agent draft or a cancellation | Role | `decision`: `approved` or `rejected`, `comment?`, `output?` | `TaskResult` |
| `POST /tasks/{taskId}/payment-confirmation` **K** | 20 | Finance confirms a payment | Payment role | `manualPayment?`: `ManualPayment` | `TaskResult` |
| `POST /tasks/{taskId}/payment-proofs` **K** | 21 | Start the upload of a proof file | Payment role | `name`, `contentType`, `sizeBytes`, `sha256` | 201 `PaymentProof` |
| `POST /payment-proofs/{proofId}/upload-links` | 21 | Get links for missing parts | The uploader | none | `UploadLinks` |
| `POST /payment-proofs/{proofId}/complete` | 21 | Check and scan | The uploader | none | `PaymentProof` |
| `GET /payment-proofs/{proofId}/download` | 21 | Open a proof file | Payment role | none | `url`, `expiresAt` |
| `POST /tasks/{taskId}/resolution` **K** | 14 | Resolve an exception case | Role | `outcome`, `resolution` | `TaskResult` |
| `GET /stuck-approvals` | 14 | Approvals that nobody may decide | Admin | none | List of `StuckApproval` |
| `GET /tasks/{taskId}/assignees` | 13 | Who could take the task | Role. Admin, for a stuck approval only | none | `[{ id, name }]` |
| `POST /tasks/{taskId}/assignments` **K** | 13 | Take, reassign or delegate | Role, Owner, Manager. Admin, for a stuck approval only | `kind`: `assigned`, `reassigned` or `delegated`, `toUserId`, `reason?` | `Task`, or `StuckApproval` for an admin |
| `GET /cases` | 14 | Exception cases | Role, Owner, Manager | `status`, `processId` | List of `Case` |
| `GET /payment-mismatches` | 22 | Daily reconciliation differences | Payment role | `isResolved` | List of `PaymentMismatch` |
| `POST /payment-mismatches/{mismatchId}/resolve` | 22 | Mark as dealt with | Payment role | none | `PaymentMismatch` |

```ts
TaskSummary = { id, kind, title, record: { id, reference, title }, process: { id, name },
                assignee?, startedAt?, dueAt?, sla: "on_track" | "at_risk" | "overdue", status, isHeld, isIrreversible, isTest }
Task = TaskSummary & { form?: Form, formDraft?, facts?: [{ name, value, limit? }],
                agentAction?: AgentAction, amounts?: BusinessAmounts, allowedActions }
TaskResult = { task: TaskSummary, record: RecordSummary, nextTasks: [TaskSummary] }
ManualPayment = { method: "bank_transfer" | "cash", reference, amount: Money, paidOn, proofId, note? }
PaymentProof = { id, name, contentType, sizeBytes, scanStatus }
SupplierPayment = { id, method: "bank_transfer" | "cash", reference, amount: Money, paidOn, proofId,
                    supplier?: { id, name }, recordedBy, recordedAt, note? }
StuckApproval = { taskId, recordReference, step, reason, since }
Case = { id, exceptionKey, summary, status, record, taskId?, resolution?, createdAt, resolvedAt? }
PaymentMismatch = { id, provider, day, kind, record?: { id, reference }, ours?: Money, providers?: Money,
                    resolvedAt? }
```

- Each task kind has exactly one closing action. Using another returns `invalid_state`.
- When `isIrreversible` is true, the web app always asks for confirmation, with a summary, before it sends the closing action.
- `comment` is required to reject. `output` is allowed only for an agent draft: it carries the person's edits, and the original draft is kept.
- If two people act at once, one succeeds and the other gets `already_done`.
- **When nobody may decide (API-45).** If the fallback cannot decide an approval either, the task stays open and never approves itself. Tenant admins get an `important` notice. An admin gives the task to another person with `kind`: `reassigned`. The reply to an admin is a `StuckApproval`, never a `Task`, because a task shows record data.
- `assignees` lists only people who can already see the record, may see any amount that the step needs, and pass the rule on earlier steps. The core checks this again when the task is assigned. If the list is empty, the admin first gives someone the role. Reminders and overdue rules go on. Each handover, by rule or by an admin, is an event and is on the timeline.
- **Cases.** `exceptionKey` is the ID in the Blueprint of the exception, or of the transition that opened the case. Resolving a case opened by a decision path moves the record along that path, and `nextTasks` holds the new tasks. Resolving a case about a late step leaves that step open.
- `limit` in `facts` names the rule that made the approval necessary, such as "Discount above 10%".
- **Payment confirmation.** Without `manualPayment`, the core refuses unless payments reports the money as received. In phase 20, before the payment service exists, Finance only confirms, and no amount is recorded.
- **Manual payments** (API-3, phase 21). Finance records a bank transfer or cash. Method, reference, amount, date and proof file are all required. The same method and reference cannot be recorded twice in a tenant (409).
- The core passes the method, reference, date, note and proof to payments and keeps none of them. It keeps only the new total paid. Proof files follow the four steps in section 6, but the links come from payments and lead to its own bucket. PDF, JPEG or PNG, 25 MB at most.
- Every manual payment is written to the audit log, with the person, record, time and method, but no amount or reference. Finance can open both from the record.
- **Payments to suppliers (API-44, phase 21).** Swift Lab never pays a supplier. Finance pays outside it and records the payment with the three operations for supplier payments in section 9. Method, reference, amount, date and proof file are required, and the same method and reference cannot be recorded twice (409). The other steps for the proof file are the four above.
- The core keeps none of it and shows it only to the payment role. It writes the audit log like a manual payment. These payments are never part of the total paid by a client.
- `record` in a mismatch is missing when the payment is not known here. Finance then finds it in the provider's own dashboard by day and amount.

## 11. Agents

Requirements: FR-AGT-01 to FR-AGT-05, FR-AGT-07, FR-AGT-08, BE-ANL-01, FE-WRK-04.

| Endpoint | Phase | Purpose | Who | Request | Response |
| --- | --- | --- | --- | --- | --- |
| `GET /agents` | 19 | Agents with status and levels | Admin, Owner | `processId` | List of `Agent` |
| `PUT /agents/{agentId}/kill-switch` | 19 | Stop or restart one agent | Admin, Owner | `isOn` | `Agent` |
| `POST /agents/{agentId}/restore-level` | 19 | Give a step that dropped to level 1 its own level again | Owner | `stepKey` | `Agent` |
| `PUT /settings/agents/kill-switch` | 19 | Stop or restart all agents | Admin | `isOn` | `isOn`, `changedAt`, `changedBy` |
| `GET /agent-actions` | 19 | What agents did | Admin, Owner | `agentId`, `recordId`, `status`, `createdFrom`, `createdTo` | List of `AgentAction` |
| `GET /agent-actions/{actionId}` | 19 | One action, with inputs and output | Owner, or Role for that record | none | `AgentAction` with `input` |

```ts
Agent = { id, processId, name, goal, isLead,
          actions: [{ stepKey, type, autonomyLevel, maxActionsPerDay?, loweredAt? }],
          fallbackRole, isStopped, stoppedBy?, stoppedAt?, allowedActions }
AgentAction = { id, agent: { id, name }, action, autonomyLevel, status, recordId?, output?,
                finalOutput?, reasoningSummary?, sources: [{ title, quote, anchor? }],
                decidedBy?, decidedAt?, isTest, isSimulated, createdAt }
```

- `isOn: true` means that the agent is **stopped**. The core checks it before each request and again before using a result.
- **Who may use it (API-32).** A process owner can stop the agents of their own processes. A tenant admin can stop any agent, or all of them. An owner cannot restart an agent that an admin stopped. Stopping an agent covers live work, tests and drafts. Waiting work goes to the step's fallback role.
- The switch for all agents is separate from the switch of each agent. Restarting all agents leaves an agent stopped if it was stopped by itself.
- **Limits at level 3 (API-31).** Actions are counted per step and day, in the tenant's time zone. Work outside working hours, over the daily maximum or not matching the condition goes to the fallback role. The core checks the condition, so no amount leaves it. A drop to level 1 and its restoring are events.
- **Condition not met (API-46).** The core sends no request to the agent, and the fallback role gets a normal task. The timeline says "Agent skipped: condition not met", and neither it nor the event holds the amount. It counts as neither an action, an error nor a rejection, so the step keeps its level.
- Approving, editing and rejecting a draft use `POST /tasks/{taskId}/decision`. There is no second way.
- An admin sees the list and counts. Inputs and outputs contain record data, so they follow the record rule in section 3.
- Agents, their goals, levels and limits change only through a Blueprint version. The one exception is a step that dropped to level 1, which the owner can restore to the level in the version.

## 12. Notifications and live updates

Requirements: FR-CHN-06, BE-RT-01 to BE-RT-03, FE-ADM-02, BE-NFR-04.

| Endpoint | Phase | Purpose | Who | Request | Response |
| --- | --- | --- | --- | --- | --- |
| `GET /notifications` | 18 | Own notifications, newest first | Signed in, Client | `isRead` | List of `{ id, kind, params, recordId?, createdAt, readAt? }`, plus `unreadCount` |
| `POST /notifications/read` | 18 | Mark as read | Signed in, Client | `ids[]`, or `before` | `unreadCount` |
| `GET /me/notification-preferences` | 18 | Read choices | Signed in, Client | none | `[{ kind, inApp, email }]` |
| `PUT /me/notification-preferences` | 18 | Replace choices | Signed in, Client | Same list | Same list |
| `POST /live-sessions` | 6 | Set the 60-second real-time cookie | Signed in | none | 204 |
| `POST /client-errors` | 3 | Report a browser error | Signed in, Client | `message`, `path`, `release`, `requestId?` | 204 |

**Kinds (API-38).** The seven kinds with a choice are `task_assigned`, `due_soon`, `overdue`, `escalated`, `record_completed`, `draft_ready` and `version_live`.

- In-app and email are separate choices, all on by default. Turning off `inApp` for `task_assigned` or `escalated` returns 422, for a person and for the workspace defaults.
- `important` is an eighth kind that is always sent and is not in the preferences. It covers an approval that nobody may decide, a version sent back, agent actions that people must know about, KPI alerts, AI budget warnings, notices to Finance and security messages.
- Notifications and emails never include payment details.
- A client account sees only the kinds that it can receive.

**The live connection.** On the real-time service, `GET /live` (phase 6) with an optional `lastEventId` returns server-sent events:

```text
id: 01J...
event: record.updated
data: {"subjectType":"record","subjectId":"5c1e..."}
```

| Event | The browser then reads |
| --- | --- |
| `intake_job.updated` | The job |
| `draft.updated` | The draft's revision |
| `task.updated` | The inbox |
| `record.updated` | The record and timeline |
| `notification.created` | Notifications |
| `resync` | Everything on the page, because updates older than 5 minutes are gone |

- The app calls `POST /live-sessions` before every connection and reconnection. A heartbeat every 25 seconds keeps the line open.
- A connection closes after 15 minutes and must be renewed, so a person who signed out or lost access stops receiving updates. Ending a session, or deactivating a user, closes it at once through `notify.user`.
- If the connection is lost, the app checks the core every 30 seconds.
- `client-errors` accepts no form values, page text or tokens, and removes query strings.

## 13. Dashboards and insights

Requirements: FR-KPI-01 to FR-KPI-04, FR-GEN-06, FR-MIN-01 to FR-MIN-03, BE-ANL-03, FE-DSH-01, FE-DSH-02.

| Endpoint | Phase | Purpose | Who | Request | Response |
| --- | --- | --- | --- | --- | --- |
| `GET /processes/{processId}/dashboard` | 23 | KPIs for a period | Owner, Manager | `from`, `to`, `departmentId?`, `branchId?`, `organisationId?` | `Dashboard` |
| `GET /processes/{processId}/dashboard/export` | 23 | The same as a file | Owner, Manager | Same, `format` | File |
| `GET /kpis/{kpiId}/records` | 23 | Records behind a number | Owner, Manager | Same filters | List of `RecordSummary` with `value` |
| `POST /processes/{processId}/kpis` **K** | 23 | Add a KPI | Owner, Manager | `name`, `formula`, `unit`, `target?`, `lowerIsBetter`, `alertAfterDays?` | 201 `Kpi` |
| `PATCH /kpis/{kpiId}` | 23 | Rename, set a target, or remove | Owner, Manager | `name?`, `target?`, `alertAfterDays?`, `isActive?` | `Kpi` |
| `GET /processes/{processId}/insights` | 24 | SOP vs reality on the process map | Owner, Manager | `from`, `to`, `versionId?` | `Insights` |
| `GET /processes/{processId}/deviations` | 24 | Each difference, with its record | Owner, Manager | Same, `kind`, `stepKey` | List of `Deviation` |

```ts
Kpi = { id, name, origin, unit, target?, lowerIsBetter, alertAfterDays?, isActive }
Dashboard = { from, to, updatedAt,
              kpis: [Kpi & { value?, previousValue?, status: "met" | "missed" | "no_data",
                             series: [{ day, value? }] }] }
Insights = { from, to, updatedAt, runs, followedBlueprint,
             steps: [{ stepKey, name, visits, medianWaiting, medianWorking?, skipped,
                       outOfOrder, rework, isBottleneck }] }
Deviation = { id, kind, stepKey, expectedAfter?, visits?, record: { id, reference }, at }
```

- Managers get numbers for their own team or branch only. The core adds that filter and does not trust one from the browser.
- `updatedAt` tells the user how fresh the figures are. Test data is never included.
- Who did the work is not shown. Results per person need a rule and approval first.

## 14. Audit, usage and privacy

Requirements: FR-EVT-04, FR-LLM-04, FR-LLM-07, BE-SEC-12, BE-SEC-14, FE-ADM-01, FE-ADM-03.

| Endpoint | Phase | Purpose | Who | Request | Response |
| --- | --- | --- | --- | --- | --- |
| `GET /audit-events` | 17 | The audit log | Admin | `from`, `to`, `processId`, `recordId`, `actorId`, `action` | List of `AuditEvent` |
| `GET /audit-events/export` | 17 | The same as a file | Admin | Same, `format` | File |
| `GET /usage` | 19 | Tokens against budget, and agent action counts | Admin | `month` | `Usage` |
| `GET /data-requests` | 27 | Requests to export or erase a person | Admin | `status` | List of `DataRequest` |
| `POST /data-requests` **K** | 27 | Record a request | Admin | `kind`, and `userId` or `personId` | 201 `DataRequest` |
| `POST /data-requests/{requestId}/complete` **K** | 27 | Carry it out | Admin | `confirmName` when erasing | `DataRequest` |
| `POST /data-requests/{requestId}/refuse` | 27 | Refuse, with the legal reason | Admin | `reason` | `DataRequest` |
| `GET /data-requests/{requestId}/file` | 27 | Download a person's data | Admin | none | JSON file |
| `POST /consents` **K** | 27 | Record consent given or withdrawn | Admin | `purpose`, `isGranted`, and `userId` or `personId` | 201 |

```ts
AuditEvent = { id, at, actor: { type, id?, name? }, action, processId?, versionNumber?,
               record?: { id, reference }, stepKey?, fromState?, toState?, outcome? }
Usage = { month, usedTokens, budgetTokens, costMicroUsd, byTask: [{ taskType, tokens, costMicroUsd }],
          agents: [{ agentId, name, actions, approved, rejected, failed }] }
DataRequest = { id, kind, subjectName, status, createdAt, completedAt?, handledBy? }
```

- The audit log shows a record's reference, but the admin cannot open the record without a role for it.
- Actor names are looked up when the log is read. After a person is erased, the log shows "Erased person".
- Swift Lab operators have no API in the MVP. They use recorded procedures, and each access to tenant data appears in the audit log.

## 15. Portal

Requirements: FR-CHN-01, FR-CHN-02, BE-TEN-05, FE-POR-01 to FE-POR-04.

These endpoints serve external accounts and signed links. They are separate from the staff endpoints, so that an internal field cannot reach a client by mistake.

| Endpoint | Phase | Purpose | Who | Request | Response |
| --- | --- | --- | --- | --- | --- |
| `POST /portal/access` | 20 | Open a signed link and set its cookie | Public | `token` | `recordId` |
| `POST /portal/access/renewal` | 20 | Email a new link after one expired | Public | `token` | 202, always the same |
| `GET /portal/request-types` | 25 | Requests this person can make | Client account | none | `[{ processId, name, form: Form }]` |
| `POST /portal/requests` **K** | 25 | Send a request | Client account | `processId`, `fields` | 201 `PortalRequest` |
| `GET /portal/requests` | 25 | Own requests | Client | `status` | List of `PortalRequestSummary` |
| `GET /portal/requests/{recordId}` | 20 | Status, timeline, files and what to do next | Client | none | `PortalRequest` |
| `POST /portal/requests/{recordId}/comments` **K** | 25 | Send a message | Client | `body` | 201 `Comment` |
| `POST /portal/tasks/{taskId}/complete` **K** | 20 | Submit a step, such as approving a quote with a PO | Client | `form` | `PortalRequest` |
| `POST /portal/requests/{recordId}/checkout` | 21 | Get the address of the hosted checkout | Client | `taskId`, `provider` | `checkoutUrl` |

```ts
PortalRequestSummary = { id, reference, title, state: { key, name }, updatedAt, needsAction }
PortalRequest = PortalRequestSummary & {
  fields: [{ key, name, value }],
  timeline: [{ at, title }],
  comments: [Comment], attachments: [Attachment],
  tasks: [{ id, title, form: Form, dueAt? }],
  amounts?: BusinessAmounts,
  payment?: { taskId, providers: ["paystack" | "opay"] }     // only when the client can pay now
}
```

- The Blueprint says which states, fields and files a client may see. Everything else is left out by default.
- A signed link opens one request. A link cannot create a request or list others. Its secret is removed from the address bar as soon as it is exchanged.
- Files use the attachment endpoints in section 6. A client's file is always `shared`.
- **The Pay button.** The web app calls `checkout` with the chosen provider and redirects to `checkoutUrl`. It does nothing else with payments. The payment service makes the address, and the core returns it only if it is `https` and on the provider's own domain.
- Returning from checkout changes nothing. The page shows "Checking payment" until the server knows more.

## 16. Internal payment API

Requirements: FR-API-03, FR-AGT-04, BE-PAY-01 to BE-PAY-07, BE-SEC-04.

Only the core can reach this API. It has its own private address, separate from the webhook entrance.

**Every call carries**

| Header | Rule |
| --- | --- |
| `Authorization: Bearer <token>` | The service token. Compared in constant time. Two tokens may be valid during a change |
| `X-Tenant-Id` | Set by the core from the session. Payments uses it for row-level security |
| `X-Correlation-Id` | Required |
| `Idempotency-Key` | Required on `POST` |

| Endpoint | Phase | Purpose | Request | Response |
| --- | --- | --- | --- | --- |
| `POST /payment-requests` | 21 | Say what a client should pay | `recordId`, `runStepId`, `purpose`, `amountKobo`, `currency`, `dueOn?` | `PaymentRequest` |
| `POST /payment-requests/{paymentRequestId}/cancel` | 21 | Allow no new checkout links | none | `PaymentRequest` |
| `GET /payment-requests/{paymentRequestId}` | 21 | Current status and amounts | none | `PaymentRequest` |
| `POST /payment-requests/{paymentRequestId}/checkout-links` | 21 | **Create link** | `provider`, `payerEmail`, `returnUrl` | `url`, `expiresAt?` |
| `POST /payment-requests/{paymentRequestId}/manual-transactions` | 21 | Record money received another way | `method`, `reference`, `amountKobo`, `currency`, `paidOn`, `proofId`, `recordedBy`, `note?` | `PaymentRequest` |
| `POST /payment-requests/{paymentRequestId}/proof-files` | 21 | Start a proof file | `name`, `contentType`, `sizeBytes`, `sha256`, `uploadedBy` | `PaymentProof` |
| `POST /proof-files/{proofId}/upload-links` | 21 | Links for missing parts | none | `UploadLinks` |
| `POST /proof-files/{proofId}/complete` | 21 | Check and scan | none | `PaymentProof` |
| `GET /proof-files/{proofId}/download` | 21 | Link to open the file, for 5 minutes | none | `url`, `expiresAt` |
| `GET /payment-requests` | 21 | **List payments** for a record | `recordId`, `limit`, `cursor` | List of `PaymentRequest` |
| `GET /supplier-payments` | 21 | Payments to suppliers for a record | `recordId`, `limit`, `cursor` | List of `SupplierPayment` |
| `POST /supplier-payments` | 21 | Record a payment to a supplier | `recordId`, `supplierId?`, `method`, `reference`, `amountKobo`, `currency`, `paidOn`, `proofId`, `recordedBy`, `note?` | `SupplierPayment` |
| `POST /supplier-payment-proofs` | 21 | Start a proof file for one | `recordId`, `name`, `contentType`, `sizeBytes`, `sha256`, `uploadedBy` | `PaymentProof` |
| `GET /providers` | 22 | Providers of the tenant | none | `[{ provider, isEnabled, isReady }]` |
| `PUT /providers/{provider}` | 22 | Switch on or off | `isEnabled` | Same item |
| `GET /reconciliation-items` | 22 | Differences found | `isResolved`, `limit`, `cursor` | List of `ReconciliationItem` |
| `POST /reconciliation-items/{itemId}/resolve` | 22 | Mark as dealt with | `resolvedBy` | `ReconciliationItem` |

```ts
PaymentRequest = { id, recordId, runStepId, purpose, amountKobo, currency, paidKobo, status, dueOn?,
                   transactions: [{ id, method, provider?, reference?, amountKobo, currency, status,
                                    paidAt?, proofId?, recordedBy? }] }
ReconciliationItem = { id, provider, day, kind, reference, recordId?, ourAmountKobo?, providerAmountKobo?, currency?,
                       resolvedAt?, resolvedBy? }
```

**Rules**

- **One request per step.** Sending the same `runStepId` again returns the same payment request. A different amount returns 409.
- **The link is made when the client selects Pay,** because only then is the provider known. An unexpired link for the same provider is returned again, so a double click never makes two.
- **The amount** comes from the approved quote or instalment plan, worked out by the core. The browser never sends it.
- **The core keeps the total paid.** After each `payment.status.changed` it reads the payment request, saves `paidKobo` and the status, and shows them as business amounts. It never keeps or passes on a provider's reference or transaction ID.
- **Part payment.** Less than the amount due gives `part_paid`. The full amount or more gives `paid`, and Finance sees any extra.
- **Manual transactions** need a clean proof file of the same payment request. The database refuses a repeated method and reference.
- **Cancelling** a payment request does not close a checkout page that is already open, so money may still arrive. It is recorded and reported.
- **Supplier payments** need a clean proof file of the same record. They only record what happened, and have no provider, checkout link or status message.
- Payments has no refund endpoint, and no way to send money out.
- `payerEmail` is passed to the provider and is not stored or logged.
- `returnUrl` must be on our own address.
- Errors use the format in section 2.3. Provider messages are logged as codes and never passed on.

## 17. Incoming webhooks

### 17.1 Rules for every webhook

1. Read the raw body, at most 256 KB. Check the signature on those exact bytes, before trusting any value in it.
2. Refuse a wrong or missing signature with 401. Log the attempt without the body.
3. Save the message, reply 200, and do the work afterwards.
4. Treat a repeat as success without doing anything twice.
5. Compare signatures in constant time.

### 17.2 Payment webhooks

On the separate payments entrance. Requirements: BE-PAY-03, BE-PAY-04, BE-SEC-11.

| Endpoint | Phase | Purpose |
| --- | --- | --- |
| `POST /webhooks/paystack` | 21 | Paystack events |
| `POST /webhooks/opay` | 22 | OPay callbacks. **Off until a real test callback confirms the signing method** |

If each tenant has its own provider account (DB-Q1), each has its own secret. The steps are therefore:

| # | Step |
| --- | --- |
| 1 | Read only the payment reference from the body and find our checkout link. This picks the tenant and secret. Nothing else is trusted yet |
| 2 | If the reference is not ours, reply 200 and stop. Nothing is stored |
| 3 | Check the signature with that tenant's secret |
| 4 | Store the message once, using its body hash, and reply 200 |
| 5 | Ask the provider's API for the payment. **Only that answer counts** |
| 6 | Check that the reference, currency and test or live mode match, and take the amount from that answer |
| 7 | Save the transaction once and publish `payment.status.changed` |

**Paystack**

| Topic | Rule |
| --- | --- |
| Signature | Header `Paystack-Signature: t=<unix seconds>,v1=<key id>:<hex>`. The hex value is HMAC-SHA512 of `<t>.<raw body>`, keyed with the webhook signing secret (`whsec_...`). Several `v1` entries can appear while a secret is changed, and one match is enough |
| Replay | Refuse a time more than 5 minutes from our clock |
| Old signature | `X-Paystack-Signature` is deprecated by Paystack and has no time in it. We do not accept it |
| Event used | `charge.success`. Others are stored and ignored |
| Start a payment | `POST https://api.paystack.co/transaction/initialize`, amount in kobo |
| Confirm a payment | `GET https://api.paystack.co/transaction/verify/{reference}`, where `data.status` must be `success` |
| Key | A restricted key with only the rights needed for transactions |

**OPay**

| Topic | Rule |
| --- | --- |
| Signature | In the body field `sha512`, keyed with the merchant's secret key. **OPay's documents disagree** on the method: one page says HMAC-SHA3-512 over a fixed list of fields, another says HMAC-SHA512. The method is fixed in phase 22 from a real test callback, and until then OPay stays off |
| Replay | A repeat is harmless, because of the body hash and step 5 |
| Repeats from OPay | Until it receives a 2xx reply, for 72 hours |
| Start a payment | `POST /api/v1/international/cashier/create`. The amount is in the smallest unit of the currency |
| Confirm a payment | `POST /api/v1/international/cashier/status`, signed with HMAC-SHA512 of the request body. The status must be `SUCCESS` |
| To confirm with OPay | The method above, and that these addresses serve Nigerian merchants |

Paystack's documents could not be opened by our tools. The Paystack rows come from the code of its own WooCommerce plugin, and phase 21 checks them against the live documents.

**If no webhook arrives,** payments asks the provider about each open link after 5, 15 and 60 minutes, then every 6 hours until the link expires. The daily reconciliation catches the rest.

### 17.3 Email webhooks

Requirements: FR-CHN-03, BE-SEC-11.

| Endpoint | Phase | Purpose |
| --- | --- | --- |
| `POST /api/v1/webhooks/email/inbound` | 18 | A message to a process address. Creates a record and starts a run |
| `POST /api/v1/webhooks/email/status` | 18 | A sent email was delivered or bounced |

- The provider is not chosen yet (D26). It must sign its webhooks with a time. The adapter turns its format into ours: `providerMessageId`, `from`, `to`, `subject`, `text`, `attachments[]`, `authentication`.
- The address decides the tenant and process. An unknown address gets 200 and is ignored, so senders cannot test addresses.
- Mail that fails SPF, DKIM or DMARC is stored as `rejected` and starts nothing.
- HTML is dropped and only text is kept. Attachments are scanned, stay blocked from AI, and are treated as in section 6.
- **A sender is never treated as signed in.** An email can start a request. It cannot approve, pay or change a record.

## 18. Outgoing webhooks

Not in the MVP (FR-API-02, D6). No endpoint or table is built. The form below is reserved so that a later version stays consistent:

- `POST` to an HTTPS address of the customer, with the event ID, type and record ID, and never payment details.
- `Swift-Lab-Signature: t=<unix seconds>,v1=<hex>`, HMAC-SHA256 of `<t>.<raw body>` with a secret per address.
- Receivers refuse a time more than 5 minutes old. Failed calls are repeated for 24 hours.
- Private and internal network addresses are refused, so the feature cannot be used to reach our own systems.

## 19. Queue messages

Requirements: BE-EVT-01, BE-EVT-02, BE-INT-01, BE-PAY-07, BE-RT-02.

### 19.1 Envelope

```json
{
  "id": "0b6f...",
  "type": "intake.job.requested",
  "schemaVersion": 1,
  "tenantId": "7d1c...",
  "occurredAt": "2026-12-25T10:15:00Z",
  "correlationId": "c2a4...",
  "data": {}
}
```

- `type` is the same as the subject. `id` is also sent as the NATS message ID, which removes quick repeats.
- A consumer checks the message against its schema, sets the tenant, checks that it has not handled the `id`, does the work, and only then confirms.
- A message is at most 256 KB. Anything larger goes by file reference: `{ "bucket", "key", "sha256" }`.
- A consumer accepts the current and previous `schemaVersion`.

### 19.2 Subjects

| Subject | From | To | Phase |
| --- | --- | --- | --- |
| `intake.job.requested` | Core | Intelligence | 4 |
| `intake.job.progress` | Intelligence | Core | 5 |
| `intake.job.completed` | Intelligence | Core | 10 |
| `intake.job.cancelled` (**new**) | Core | Intelligence | 9 |
| `intake.subjob.requested` (**new**) | Core | Intelligence | 9 |
| `knowledge.article.changed` (**new**) | Core | Intelligence | 19 |
| `agent.task.requested` | Core | Intelligence | 19 |
| `agent.task.completed` | Intelligence | Core | 19 |
| `events.domain.*` | Core | Core modules, intelligence | 4, complete in 17 |
| `payment.status.changed` | Payments | Core | 21 |
| `notify.user` | Core | Real-time | 6 |

### 19.3 Data in each message

| Type | `data` |
| --- | --- |
| `intake.job.requested` | `jobId`, `processId`, `sopDocumentId`, `file`, `contentType` |
| `intake.job.progress` | `jobId`, `sequence`, `state`, `sectionsDone`, `sectionsTotal`, `errorCode?` |
| `intake.job.completed` | `jobId`, `sequence`, `state`: `waiting_for_answers`, `ready_for_review` or `needs_review`, `result`: file with the draft Blueprint and questions |
| `intake.job.cancelled` | `jobId` |
| `intake.subjob.requested` | `jobId`, `subJobId` |
| `knowledge.article.changed` | `articleId`, `processId?`, `audience`, `status`, `file?` |
| `agent.task.requested` | `actionId`, `agentKey`, `action`, `autonomyLevel`, `goal`, `input`, `files[]`, `searchScope`: `{ processIds, audience }`, `outputSchema`: `{ name, version }`, `expiresAt` |
| `agent.task.completed` | `actionId`, `status`: `succeeded` or `failed`, `output?`, `reasoningSummary?`, `sources[]`, `confidence?`, `errorCode?` |
| `payment.status.changed` | `paymentRequestId`, `recordId`, `sequence`, `status`: `checking`, `part_paid`, `paid`, `failed` or `reversed` |
| `notify.user` | `recipientUserIds[]`, `event`, `subjectType`, `subjectId`. Or `event: "session.ended"` with `sessionIds[]` |
| `events.domain.*` | Section 19.4 |

- `sequence` rises with each message for the same item, so a late message cannot undo a newer one.
- The core validates a draft, output and questions again before saving them. Intelligence has already checked them, and is not trusted for that reason.
- `input` holds only what the action was granted. Payment fields and every money field are removed, so an agent works with items and quantities, and the core adds prices and totals by rule. These two agent subjects are deleted as soon as they are confirmed, and after 24 hours at most.
- `failed` and `reversed` never change a record by themselves.
- If a payment is `reversed` after Finance confirmed it, the order does not move back by itself. The payment role is notified and decides.

### 19.4 Domain events

The last part of the subject is the kind of item: `record`, `run`, `task`, `approval`, `comment`, `attachment`, `case`, `agent`, `intake`, `draft`, `version`, `process`, `kpi`, `user`, `person`, `session`, `tenant`, `export` and `payment`.

`data` has the columns of `events.event_log`: `eventId`, `action`, `subjectType`, `subjectId`, `processId?`, `blueprintVersionId?`, `recordId?`, `runId?`, `stepKey?`, `stepVisit?`, `actorType`, `actorId?`, `roleKey?`, `fromState?`, `toState?`, `startedAt?`, `endedAt?`, `outcome?`, `departmentId?`, `branchId?`, `organisationId?`, `isTest` and `metadata`.

- Cancelling adds the `record` actions `cancellation_requested`, `cancellation_escalated`, `cancellation_refused`, `delivered_during_cancellation_review` and `cancelled`, the `run` actions `step_held` and `step_released`, and the `task` action `started`. The reason is never in an event.
- Payment events are `payment` items: `status_changed`, `confirmed` and `manual_payment_recorded`. They name the person, record and method only.
- Uploading an SOP adds the `intake` actions `upload_started`, `file_accepted` and `file_refused`. `outcome` is `clean`, `infected`, `wrong_type`, `changed` or `abandoned`. The item is the document, and its name is never in an event. Starting a job adds `job_requested`, where the item is the job and `metadata` has `sopDocumentId`.
- `eventId` is the same as the message `id`. A consumer that skips an `id` it has handled therefore never acts on an event twice.
- `metadata` accepts only listed keys, per action. The list starts empty, and each phase adds the keys it needs (DB-21). No names, contact details, comment text, amounts or references.
- `events.domain.payment` is recorded by the core and says only that a status changed or was confirmed. Intelligence's account cannot subscribe to it.
- Two events have a special job: `events.domain.tenant` with action `ai_settings_changed` carries the token budget and excluded providers, and `events.domain.person` or `events.domain.user` with action `erased` makes intelligence delete that person's text and cache entries.

### 19.5 Who may use which subject

| Service | May publish | May read |
| --- | --- | --- |
| Core | `intake.job.requested`, `intake.job.cancelled`, `intake.subjob.requested`, `knowledge.article.changed`, `agent.task.requested`, `events.domain.*`, `notify.user` | `intake.job.progress`, `intake.job.completed`, `agent.task.completed`, `payment.status.changed`, `events.domain.*` |
| Intelligence | `intake.job.progress`, `intake.job.completed`, `agent.task.completed` | `intake.job.requested`, `intake.job.cancelled`, `intake.subjob.requested`, `knowledge.article.changed`, `agent.task.requested`, `events.domain.*` except `payment` |
| Payments | `payment.status.changed` | Nothing |
| Real-time | Nothing | `notify.user` |

## 20. Rate limits

Requirement: BE-SEC-10. Limits are counted in Redis. The strictest one that applies is used. These are starting values, set by configuration.

| What | Limit | Counted by |
| --- | --- | --- |
| Reads | 300 a minute | User or signed link |
| Changes | 60 a minute | User or signed link |
| All requests | 3,000 a minute | Tenant |
| Sign-in, codes | 10 in 15 minutes | Email in a workspace, or one sign-in for its codes |
| Sign-in, codes | 60 in 15 minutes | Network address |
| Password reset, link renewal | 3 an hour | Email in a workspace, or link |
| Opening signed links | 30 in 15 minutes | Network address |
| Search | 60 a minute | User |
| File uploads, and separately their checks | 60 an hour | User or signed link |
| Intake jobs | 20 in 24 hours, and from phase 5 also 3 at once | Tenant |
| Exports | 10 an hour | User |
| Checkout links | 10 an hour | Record |
| Live connections | 5 at once | User |
| Webhooks | 600 a minute | Provider |

- Offices often share one network address, so address limits are looser than account limits. Opening an invitation, setting a new password and looking up a workspace count towards the sign-in limit of the address.
- The address is the one that connects to the core. A forwarded address is trusted only when `TRUST_FORWARDED_ADDRESS` is on, and then only the last one, which our own forwarding layer wrote (API-22).
- A tenant that reaches its limit does not slow other tenants.
- Intake jobs are counted in the database, not in Redis. The number is then exact, also when Redis is down, and a refused request does not count.
- AI use is limited by the token budget, not here.
- If Redis is down, sign-in, codes, resets and signed links use a stricter limit in memory. Other limits are skipped and an alert is raised.

## 21. Timeouts, retries and failures

| Call | Time limit | Retries | If it still fails |
| --- | --- | --- | --- |
| Browser to core | 15 s | Reads: 2. Changes: 1, with the same key | Show the error and keep the input |
| Browser to core, "Complete" of an upload | 150 s | 1, with the same key | Show the error. The file is not sent again |
| Core to database | 5 s a query | None | 503. Nothing is saved |
| Upload part to storage | 2 min | 3 for each part | Resume later |
| Core to virus scan | 60 s | 1 | 503. The file is not accepted |
| Core to payments, read | 3 s | 1 | `payments_unavailable` |
| Core to payments, create link | 12 s | 1, with the same key | `payments_unavailable` |
| Payments to provider | 10 s | 1 for reads. None for creating a link | Reported to the core, or checked later |
| Core to Google or Microsoft | 5 s | Settings: 1. Sign-in codes: none, because a code works once | Offer another way to sign in |
| Core to email provider | 10 s | 5: after 1 min, 5 min, 30 min, 2 h and 12 h | Marked `failed` and shown to the admin |
| Outbox to NATS | 5 s | Until sent, with growing delays up to 5 min | Alert when the oldest is over 2 min old |
| Handling a message | 30 s. Intake work renews it | 5, with growing delays | Set aside, alert, replay by hand |
| Agent task | Set by the action, 10 min by default | Gateway rules only | The fallback role gets the task |
| AI call | 30 s. 120 s for drafting | One switch after an error, one retry after an invalid result | Needs review |

- A call is repeated only when repeating is safe: reads, or changes with a key. Delays grow and include a random part.
- After five failures in a row, calls to that dependency pause for 30 seconds, so one slow part does not hold up the rest.
- An export runs for 60 seconds at most.

## 22. Data privacy rules

- **Payment details never go on the queue or to AI.** `payment.status.changed` carries a status and IDs. Intelligence receives no amounts at all: money fields, prices and fields marked as payment are removed from agent input, events and search, and the gateway checks again.
- **Business amounts** appear only in `amounts`, record fields with an `amountKind`, `GET /records/{recordId}/payments`, the operations for supplier payments and `GET /payment-mismatches`, and only for the people in section 3.
- **Provider references, account details, keys and webhook data** stay in payments. They are in no public answer, no live update and no message.
- No API accepts or returns a card number, bank account, PIN or bank code.
- Events and messages name people by ID. Agent input may contain names and business text the task needs, and is removed as section 19.3 says.
- Secrets, tokens, cookies, signed links and message bodies are never logged. Addresses are logged without their query string, and without the token in invitation paths.
- Personal data never appears in a path or query, except the search text a person types.
- SOP, email, comment and AI text is returned as plain text. The web app never treats it as HTML.
- Webhook payloads are kept for 90 days, and messages for 7 days at most.

## 23. Environment variables

Names only. Every variable is required unless marked "optional", and a missing one stops the service at start-up. The phase shows when it is added.

**All services**

| Name | Use |
| --- | --- |
| `APP_ENV` | `development`, `staging` or `production` |
| `LOG_LEVEL` | How much to log |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | Telemetry address. Optional in development |
| `SENTRY_DSN` | Error reports. Optional in development |

**Core**

| Name | Use | Phase | Secret |
| --- | --- | --- | --- |
| `HTTP_ADDR` | Listening address | Now | |
| `OPERATOR_IDS` | IDs that the operator command accepts, with commas between them. Only that command needs it | 3 | |
| `DEV_SMTP_ADDR` | Test inbox (Mailpit). Refused unless `APP_ENV` is `development`. Phase 18 replaces it | 3 | |
| `DATABASE_URL` | Running user. The release step has its own `MIGRATION_DATABASE_URL` | Now, 2 | Yes |
| `NATS_URL` | Queue, with the core's account | Now | Yes |
| `REDIS_URL` | Cache and limits | 3 | Yes |
| `PUBLIC_URL` | Our public address, for links and the origin check | 3 | |
| `TOTP_ENCRYPTION_KEY` | Encrypts two-factor secrets. 64 hexadecimal characters | 3 | Yes |
| `TRUST_FORWARDED_ADDRESS` | Optional, off by default. `true` only when every request passes through our own forwarding layer | 3 | |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | Google sign-in. Optional, but both or none | 3 | Yes |
| `MICROSOFT_CLIENT_ID`, `MICROSOFT_CLIENT_SECRET` | Microsoft sign-in. Optional, but both or none | 3 | Yes |
| `S3_ENDPOINT`, `S3_REGION` | Storage | 4 | |
| `S3_PUBLIC_ENDPOINT` | Storage address used in signed links. The browser must be able to reach it | 4 | |
| `S3_ACCESS_KEY_ID`, `S3_SECRET_ACCESS_KEY` | The core's own storage account | 4 | Yes |
| `S3_BUCKET_SOP_UPLOADS`, `S3_BUCKET_ATTACHMENTS` | Buckets | 4 | |
| `S3_BUCKET_AI_OUTPUT`, `S3_BUCKET_AI_INPUT` | Buckets | 10, 19 | |
| `CLAMAV_ADDR` | Virus scan | 4 | |
| `REALTIME_SIGNING_KEY` | Private key for the live cookie | 6 | Yes |
| `EMAIL_API_KEY`, `EMAIL_WEBHOOK_SECRET`, `EMAIL_FROM` | Email provider | 18 | Yes |
| `PAYMENTS_URL`, `PAYMENTS_SERVICE_TOKEN` | Internal payment API | 21 | Yes |

**Intelligence**

| Name | Use | Phase | Secret |
| --- | --- | --- | --- |
| `HTTP_ADDR` | Health checks only | Now | |
| `DATABASE_URL` | Running user | 5 | Yes |
| `NATS_URL` | Queue, with its own account | Now | Yes |
| `S3_ENDPOINT`, `S3_REGION`, `S3_ACCESS_KEY_ID`, `S3_SECRET_ACCESS_KEY` | Its own limited storage account | 5 | Yes |
| `S3_BUCKET_SOP_UPLOADS`, `S3_BUCKET_AI_OUTPUT`, `S3_BUCKET_AI_INPUT` | Buckets. Never the attachments bucket | 5, 10, 19 | |
| `ANTHROPIC_API_KEY`, `OPENAI_API_KEY`, `GEMINI_API_KEY` | AI providers. At least one | 7 | Yes |
| `LLM_ENABLED_PROVIDERS` | Providers whose data terms are approved | 7 | |

**Payments**

| Name | Use | Phase | Secret |
| --- | --- | --- | --- |
| `HTTP_ADDR` | Internal API | Now | |
| `WEBHOOK_HTTP_ADDR` | Webhook entrance | 21 | |
| `DATABASE_URL` | Running user | Now | Yes |
| `NATS_URL` | Queue. Can publish one subject | 1 | Yes |
| `SERVICE_TOKENS` | Accepted tokens, one or two | 21 | Yes |
| `S3_ENDPOINT`, `S3_REGION`, `S3_PUBLIC_ENDPOINT` | Storage | 21 | |
| `S3_ACCESS_KEY_ID`, `S3_SECRET_ACCESS_KEY` | Its own storage account | 21 | Yes |
| `S3_BUCKET_PAYMENT_FILES` | The only bucket it can use | 21 | |
| `CLAMAV_ADDR` | Virus scan of proof files | 21 | |
| `PAYMENTS_MODE` | `test` or `live`. Keys of the other kind stop the service | 21 | |
| `PUBLIC_URL` | Checks `returnUrl` | 21 | |
| `PAYSTACK_SECRET_KEY`, `PAYSTACK_WEBHOOK_SECRET` | Laptop only. Test keys | 21 | Yes |
| `OPAY_MERCHANT_ID`, `OPAY_PUBLIC_KEY`, `OPAY_SECRET_KEY` | Laptop only. Test keys | 22 | Yes |

In staging and production, provider keys come from the secrets manager, by the name stored for each tenant. The variables for that depend on the cloud provider (D25).

**Real-time**

| Name | Use | Phase | Secret |
| --- | --- | --- | --- |
| `HTTP_ADDR` | Listening address | Now | |
| `NATS_URL` | Queue. Can read one subject | Now | Yes |
| `REALTIME_PUBLIC_KEY` | Checks the live cookie | 6 | |
| `PUBLIC_URL` | Origin check | 6 | |

**Web app**

| Name | Use | Phase | Secret |
| --- | --- | --- | --- |
| `PORT` | Listening port | Now | |
| `CORE_API_URL` | Core address, for the server side only | Now | |
| `REALTIME_URL` | Real-time address, for forwarding on a laptop | Now | |

The web app has no secret and no variable that starts with `NEXT_PUBLIC_`.

## 24. Contract files

Every operation carries `x-phase` with the phase that builds it. Each phase implements only its own operations.

| File in `contracts/` | Covers | Generated for |
| --- | --- | --- |
| `openapi/core.yaml` | Sections 4 to 15 | Core, web app |
| `openapi/core-payments.yaml` | The 10 payment operations for Finance and admins, listed below | Core, web app |
| `openapi/payments-internal.yaml` | Section 16 | Core, payments **only** |
| `json-schema/envelope.json` | Section 19.1 | Every service on the queue |
| `json-schema/messages/<type>.json` | One per message in section 19.3 | Its publisher and its readers. `payment.status.changed`: core and payments **only**. `events.domain.payment`: core **only** |
| `json-schema/blueprint.json` | The Blueprint, schema 1.0 | Core, intelligence, web app |
| `json-schema/intake-result.json` | The file with a draft Blueprint and its questions | Core, intelligence |
| `samples/` | Examples that must stay valid. `blueprint-order-to-cash.json` is the example from the SRS in the approved format, with the changes in API-13 | Tests |

- OpenAPI 3.1. Each operation has a fixed `operationId`, such as `completeTask`, and lists its error codes.
- Webhook formats belong to the providers, so they are not contracts of ours. Recorded samples are kept with the adapter's tests.
- `targets.json` decides which service gets each file. Payment contracts are marked `internal` (core and payments only) or `finance` (core and web app only). The build fails if an internal type or word reaches the web app, or if any payment type, payment word or business amount reaches intelligence or real-time (`ARCHITECTURE.md`, section 7).
- These 10 public operations are in `core-payments.yaml`: both for `/settings/payment-providers`, `GET /records/{recordId}/payments`, `payment-confirmation`, the four for payment proofs, and both for `/payment-mismatches`. The three for supplier payments join them before phase 21 (API-44). The web app has their types for Finance's own screens. No answer contains a provider's reference, and intelligence and real-time never get this file.
- Payment types have names that no other contract uses, such as `RecordPayment`, so that the build can find a copy of one in the wrong service.
- Business amounts and portal `checkout` are in `core.yaml`, so the web app has types for them (API-10, API-11).

## 25. Not in the MVP

| Item | Why |
| --- | --- |
| Customer API keys (FR-API-01) | Deferred in `PLAN.md` section 4 |
| Outgoing webhooks (FR-API-02) | No pilot needs them |
| Import from Excel, CSV and Google Sheets (FR-API-04) | Deferred |
| Plain-language questions (FR-ANL-01, FE-DSH-03) | Deferred |
| Undoing or trying out agent actions (FR-AGT-06, FR-AGT-09) | Deferred |
| Approving by email reply (FR-CHN-05) and WhatsApp (FR-CHN-04) | Deferred |
| Operator console and billing | D20, D22 |
| Self-service workspace sign-up | Won't for the MVP. Operators invite pilots (API-2) |
| Managing price lists and knowledge articles | No screen exists. They are loaded as set-up data (API-7) |
| Pausing a process | The tables allow it, but no requirement or screen describes it (API-7) |
| Refunds | Handled by people outside Swift Lab |

## 26. Approved decisions

| # | Decision | Reason |
| --- | --- | --- |
| API-1 | The rule in section 3 for who sees a record. Tenant admins do not see records unless they have another role | It protects privacy. Dashboards need owners and managers to open the records behind a number |
| API-2 | In the MVP and pilots, only a Swift Lab operator creates a workspace, by invitation, on a free `pilot` plan with no billing | Pilots are chosen, and there is no billing. Self-service sign-up is a Won't for the MVP |
| API-3 | Finance can record a bank transfer or cash payment, with method, reference, amount, date and proof file. All of it stays in payments, and the action is in the audit log | PRD journey 4.3 requires it |
| API-4 | A file can be uploaded before its record exists, for 24 hours | A new request may require a file |
| API-5 | Answers to clarifying questions are structured and applied by rule | It keeps AI out of the step and makes "what changed" exact |
| API-6 | The limits in this document: 25 MB files, signed links for 14 days, exports of 50,000 rows, and the rate limits in section 20 | The sources give no numbers. All can be changed by configuration |
| API-7 | Process owners can cancel a record, as in section 9.1. While Finance decides, within 24 business hours, only steps that cannot be undone and have not started are held. There are still no endpoints for price lists, knowledge articles or pausing a process | A cancelled order would otherwise stay open for ever |
| API-8 | Accept only Paystack's new signature. Check it against Paystack's live documents in phase 21. OPay stays off until a real test callback confirms its method in phase 22 | Paystack's old signature is deprecated and has no protection against replay |
| API-9 | The checkout link is made when the client selects Pay, not when the step starts | The client chooses the provider at that moment |
| API-10 | Business amounts are core data, shown on records, tasks and portal requests to roles allowed to see them | The isolation rule keeps payment details away from AI. It does not hide business amounts from people |
| API-11 | The core returns the address of the hosted checkout, and the web app only redirects to it | The browser needs nothing else from the payment service |
| API-12 | The web app has the types for Finance's own screens, but never those of the internal payment API | These screens call the public API, and no answer holds a provider reference |
| API-13 | Blueprint conditions can compare two fields, transitions and exceptions can open a case for a role, and a state applies when its step starts. The version stays 1.0, because no Blueprint has been published yet | The hand-made Blueprint showed that these were missing (PRD D35) |
| API-14 | A workspace address uses lowercase letters, digits and single hyphens, is 3 to 40 characters long, and cannot be `admin`, `api`, `app`, `www`, `support`, `status` or `docs` | It may later become part of a web address, where these names belong to Swift Lab (DB-17) |
| API-15 | Every consumer skips an event ID it has already handled | The database cannot rule out the same event ID in two months (DB-18) |
| API-16 | The operator command accepts only operator IDs from a configured list, and records the ID in its events. The operator types the workspace address | Operator accounts come in phase 27, and every new workspace must be traceable to a person |
| API-17 | Invitation links last 7 days and reset links 1 hour. They work once, are stored only as hashes, and are never logged | A leaked database or log cannot be used to take over an account |
| API-18 | Until phase 18, email goes to a test inbox that works only in development. It is sent after the change is saved. If that fails, the invitation can be sent again | Real email needs a provider, and a lost email must not undo the workspace |
| API-19 | Sign-in starts with the workspace address. There is no list of workspaces to choose from | Accounts are never searched across tenants, and nobody can learn which emails exist |
| API-20 | Access, refresh and challenge tokens are random and checked in the database. Nothing is signed | Ending a session works at once, and there is no signing key to protect |
| API-21 | Ten recovery codes, shown once. An admin can reset another person's two-factor sign-in, and only an operator can reset that of the last admin | One stolen admin session must not be able to remove its own second factor |
| API-22 | A forwarded network address is trusted only after switching it on | Otherwise a caller could choose their address and avoid the limits |
| API-23 | A person's roles decide which processes they see, as listed in section 3 | The PRD gives the roles but not this rule. Staff gain access through process roles in phase 12 |
| API-24 | Deactivating a process owner always works at once. A tenant admin can then give the process a new owner, but cannot rename or edit it. The change is an event | Blocking a leaver must not wait for a handover, and a process must not stay without an owner |
| API-25 | A Google or Microsoft account is linked only through the person's own invitation, and is found by its ID, never by email address | The email address of a Microsoft account is not proven and can change, so matching it would let someone take over an account |
| API-26 | Starting at Google or Microsoft is a `POST` that returns the address | A `GET` would put the invitation in a web address, and so in logs and browser history (API-17) |
| API-27 | `GET /auth/workspaces/{address}` shows the company name of a workspace to anyone. Decided by the product owner on 28 December 2026 | People see that they are signing in to the right company. The accepted risk: someone who tries addresses can learn which companies use Swift Lab. The limit per network address slows this down |
| API-28 | The code step says that an account is locked and for how long. The password step does not. Decided by the product owner on 28 December 2026 | The person has already entered the right password, so it reveals nothing about which emails exist |
| API-29 | `GET /processes/owners` lists the people who can own a process, with only their ID and name. Decided by the product owner on 28 December 2026 | A new process needs an owner, and only admins may list users. Builders and process owners learn nothing else about their colleagues |
| API-30 | The amount due, amount paid and detailed payment status are only for the payment role and the client. Other process roles get `paymentState` with two values. This narrows API-10 (DD-31) | Staff need to know whether to continue, not how much was paid |
| API-31 | Every agent step has an action type with a highest level, and limits at level 3. The core enforces both. A step can drop to level 1 by itself, and only the owner restores it (DD-23, DD-24) | A builder cannot give an agent more freedom than the type of work allows |
| API-32 | Process owners can stop agents in their own processes. They cannot restart one that a tenant admin stopped (DD-25) | The person closest to the work can act at once, and an admin's decision stands |
| API-33 | Sending a version back withdraws it and opens a new draft (DD-20) | Approved versions never change |
| API-34 | Records, not runs, are moved to a new version, completely or not at all (DD-17) | People think in records, and half a move would leave parallel work on two versions |
| API-35 | A test case has its own clock, checks different people by role, and uses simulated agents unless the owner chooses real AI (DD-21, DD-22) | One person must be able to test a whole process, without AI cost by surprise |
| API-36 | Turning off two-factor sign-in or making new recovery codes needs the password or a current code. Tenant admins cannot turn it off (DD-34) | A stolen session must not remove the second factor (API-21) |
| API-37 | An approval step names who decides when the approver cannot. A value limit needs a named role, and payment steps have none (DD-30) | Work does not get stuck, and a limit cannot be avoided |
| API-38 | Seven notification kinds have preferences. Important notices are always sent (DD-35) | People can reduce messages without missing something they must act on |
| API-39 | An SOP that fails a check other than the virus scan, or is not finished within 24 hours, is `rejected`. Its file is deleted and the entry stays. Decided by the product owner on 28 December 2026 | "Infected" would be untrue, and abandoned parts would stay in storage for ever |
| API-40 | "Complete" may take 150 seconds, and goes on when the browser goes away. Decided by the product owner on 28 December 2026 | A virus scan may take a minute and is tried twice. A dropped connection must not waste it |
| API-41 | The limit of 20 intake jobs applies now, and "3 at once" from phase 5. Decided by the product owner on 28 December 2026 | No job can finish before phase 5, so three uploads would block a workspace |
| API-42 | A document has at most one working job. The refusal is `intake_job_active`, with the ID and state of that job. Decided by the product owner on 30 December 2026 (DD-36) | Two jobs for one document cost twice and give two drafts. The web app can link to the job that is running |
| API-43 | A new job does not wait for the owner to discard the open draft. It replaces the draft when its own is ready, except one that waits for approval. Decided by the product owner on 30 December 2026 (DD-36) | A failed job must not cost the current draft, and an approver must not lose what they are reading |
| API-44 | Finance records payments to suppliers by hand, in payments and apart from money received. Swift Lab pays nobody. Decided by the product owner on 29 and 30 December 2026 (DD-37) | Payouts are not in the MVP. Money in and money out must never be added together |
| API-45 | When nobody may decide an approval, a tenant admin gives it to another person, and sees only the record number, step and reason. Decided by the product owner on 29 and 30 December 2026 (DD-38) | Work does not get stuck, nothing approves itself, and API-1 still holds |
| API-46 | A level 3 step whose condition is not met is skipped. It is not an error or a rejection. Decided by the product owner on 29 December 2026 (DD-39) | The limit worked as planned, so the agent's level must not drop |

**Open question**

**API-Q1. What if the current draft is sent for approval while a job is working?** API-43 checks for this only when the job starts. The proposal is that the new draft stays `preparing` until the owner has decided. If the draft was approved, the new one simply opens. If changes were asked for, the new one replaces it. Decide before phase 10.

The related changes to `DATABASE.md` (DB-9 to DB-13), `ARCHITECTURE.md` (AD-22 to AD-24), `PRD.md` (D31 to D33) and `PLAN.md` were made with this approval.
