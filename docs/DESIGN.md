# Swift Lab: Design

**Status:** Draft, awaiting approval by the product owner.
**Based on:** `docs/PRD.md` (approved) and the Frontend SRS in `docs/source/`. Astryx names and values were checked against version 0.7.35.

This document sets the reusable design rules for the web app. The PRD decides what a screen must do. This document decides how it looks and behaves. If they conflict, the PRD wins.

## Contents

1. Principles
2. Astryx and theming
3. Colour
4. Typography and icons
5. Spacing and layout
6. Navigation
7. Shared components
8. Screen patterns
9. Blueprint editor
10. Forms
11. Loading, empty and error states
12. AI content and agent actions
13. Payments
14. Responsive rules
15. Accessibility
16. Content rules
17. Design review checklist
18. Decisions needing approval

## 1. Principles

1. **Work first.** The next action is the clearest thing on the screen. Staff finish a routine task in 3 taps or fewer.
2. **Calm and business-like.** Plain surfaces, clear text and few colours. No gradients, glows, emoji labels or decoration.
3. **Colour carries meaning.** Colour marks status, AI content or the main action. It is never the only signal.
4. **Show where things came from.** AI content always shows its source, or says that it is a suggestion.
5. **Built for a mid-range phone.** Every screen works at 360 px on a slow connection. Laptops get more information, not different rules.
6. **Never lose work.** Input survives errors, dropped connections and accidental navigation.
7. **One way to do each thing.** Reuse a pattern from this document before creating another.

## 2. Astryx and theming

### 2.1 Rules

- Use an Astryx component first. If none fits, build one from Astryx parts and tokens, and add it to section 7.
- A component found through 21st MCP may only fill a gap. Rebuild it with Astryx tokens before merging.
- Use tokens for every colour, space, size, radius and shadow. Do not write raw colour or size values in screens. Raw pixels are allowed only for the structural widths in section 5.
- Start each new page from the closest Astryx template, then replace its content.
- Change the look of a component in the theme, not on one page.

### 2.2 Swift Lab theme

There is one theme, named Swift Lab. It extends the Astryx core defaults and is built with the Astryx theme tools.

| Part | Rule |
| --- | --- |
| Base | Astryx core defaults, which need no extra theme package |
| Font | The device's system font (section 4) |
| Radius | Astryx defaults: 4 px inside, 8 px controls, 12 px containers |
| Shadow | None on page content. Low for menus. Medium for dialogs and sheets |
| Motion | Fast and medium durations with standard easing. No bounce |
| Touch devices | A theme adaptation for touch input makes controls at least 44 px high and input text 16 px |
| Colour modes | Light, dark and system. System is the default, and each user can change it |

Every theme change is reviewed in light and dark mode, on a phone and a laptop.

### 2.3 Tenant branding

A tenant admin can set two things: a **logo** and a **primary colour**. Fonts, spacing, status colours and AI colours never change per tenant.

| Item | Rule |
| --- | --- |
| Where it applies | Portal, sign-in for that tenant, and the navigation header. It also sets the main button, link and selected-item colour |
| Logo | PNG, or an SVG made safe on upload. Shown at most 32 px high and 160 px wide. An optional second logo suits dark mode. Without a logo, show the company name as text |
| Primary colour | Maps to the Astryx accent tokens only |
| Text on the primary colour | White or near-black, whichever has more contrast. It must reach 4.5:1 |
| Primary colour as text or link | Must reach 4.5:1 against the page and card backgrounds, in both modes |
| Colour that fails | Adjust its lightness until it passes, show the admin the result, and keep the original for reference |
| Close to a status colour | Warn the admin if the colour could be mistaken for red, amber or green status |
| Preview | Show a button, link, selected item and portal header in both modes before saving |

The portal shows "Powered by Swift Lab" in small secondary text in the footer.

## 3. Colour

### 3.1 Roles

| Use | Astryx token | Light | Dark |
| --- | --- | --- | --- |
| Page background | `--color-background-body` | #F1F4F7 | #111112 |
| Content surface | `--color-background-surface` | #FFFFFF | #1F1F22 |
| Main text | `--color-text-primary` | #0A1317 | #DFE2E5 |
| Secondary text | `--color-text-secondary` | #445564 | #B0B5BB |
| Main action | `--color-accent` | #0064E0 | #0171E3 |
| Links | `--color-text-accent` | #0064E0 | #3E9EFB |

These are the default values for reference. Screens use the token names.

- Use one filled primary button per region. Other actions are secondary or plain.
- Use the error colour on a button only for actions that destroy something or cannot be undone.
- Never use accent colour as decoration.

### 3.2 Status

The four status meanings are the same in every list, page, chart and message.

| Status | Meaning | Astryx status | Icon | Label example |
| --- | --- | --- | --- | --- |
| On track | Within its time limit or target | success | check in a circle | Due in 6 hours |
| At risk | Close to its limit, as the process defines | warning | triangle | Due in 40 minutes |
| Breached | Past its limit or target | error | exclamation in a circle | Overdue by 2 hours |
| Neutral | No limit, not started, or finished | neutral | small ring | No due date |

- Show colour, a differently shaped icon **and** text together.
- In a dense list, use the icon and text. Reserve filled badges for one important state on a record page.
- Workflow states, such as "Quoted", are names and not judgements. Show them in neutral style.
- Blue `info` is for helpful notices only. It is not a fifth status.

### 3.3 AI colour

Purple means "made by AI" and nothing else. Use the Astryx purple tokens for AI labels, icons and thin borders. Never fill a large area with purple. The label always includes the word "AI" or the agent's name.

### 3.4 Charts

- Use the Astryx data colours for series and its neutral data colour for targets and reference lines.
- Use status colours in a chart only to show status.
- Label lines and bars directly where there is room. Show no more than five series, then group the rest as "Other".
- Every chart has a text summary and can be viewed as a table.
- The charting library is chosen later (`docs/PLAN.md` section 5, item 12).

## 4. Typography and icons

### 4.1 Type

Swift Lab uses the system font: Roboto on most Android phones, Segoe UI on Windows and San Francisco on Apple devices. It loads instantly and uses no data.

| Use | Astryx style | Size |
| --- | --- | --- |
| Page title | Heading 1 | 24 px, semibold |
| Section title | Heading 2 | 20 px, semibold |
| Group title | Heading 3 | 17 px, semibold |
| Body, table text, labels | Body or Label | 14 px |
| Portal body text and all input text on touch devices | Body, raised by the theme | 16 px |
| Dates, hints, captions | Supporting | 12 px |
| KPI value | Display 3 | 29 px |

- 12 px is the smallest text. Never use it for something a user must read to act.
- Each page has one Heading 1, and heading levels are never skipped.
- Rank text with weight and secondary colour before adding another size.
- Align numbers to the right in tables, with equal-width digits.
- Keep lines of reading text to about 60 characters.
- Text still works when enlarged to 200%.

### 4.2 Icons

- Use one outline icon set across the app, supplied through the Astryx theme. Start with the Astryx built-in icons.
- Icons support words. Only common actions such as close, search and menu may appear without visible text, and those still need an accessible name.
- Never use emoji as an icon or label.

## 5. Spacing and layout

### 5.1 Spacing

Use the Astryx scale, based on 4 px.

| Use | Step | Size |
| --- | --- | --- |
| Icon to its text, label to its field | 1 to 2 | 4 to 8 px |
| Items inside a group | 3 | 12 px |
| Fields in a form, page padding on phones | 4 | 16 px |
| Page padding on larger screens, between groups | 6 | 24 px |
| Between page sections | 8 | 32 px |

The container sets the padding. Children do not add outer margins.

### 5.2 Page structure

| Region | Rule |
| --- | --- |
| App frame | `AppShell` with `SideNav`, 256 px wide |
| Page header | Title, one line of context, status if there is one, and one primary action |
| Reading and form column | At most 640 px wide |
| Mixed content | At most 960 px wide |
| Tables, dashboards and the editor | Full width of the region |
| Side panel | 380 px wide. Becomes a dialog or bottom sheet on smaller screens |

- Show records as rows in a list or table. Do not put each record in its own card.
- Use a card only for a self-contained item, such as a KPI tile or approval panel.
- Separate sections with space and headings before adding lines or boxes.

## 6. Navigation

### 6.1 Rules

- Show only the areas and screens the user's permissions allow.
- Use a left sidebar on laptops and a bottom bar on phones.
- The bottom bar holds up to four destinations plus "More". Each has an icon and a visible label.
- Someone with access to several areas switches between them from the sidebar header, or from "More" on a phone.
- The app opens in the area the user last used. Staff start in the inbox and external parties in the portal.
- Every page has a stable URL. The browser's Back button always works. Filters are kept in the URL.
- Pages below the top level show breadcrumbs on laptops and a back link on phones.

### 6.2 Destinations

| Area | Sidebar | Bottom bar |
| --- | --- | --- |
| Workspace | Inbox, Approvals, Records, Dashboard | Inbox, Approvals, Records, Dashboard, More |
| Studio | Processes, Upload SOP, Insights | Processes, Upload, Insights, More |
| Portal | Home, New request | Home, New request, More |
| Admin | Users and roles, Settings, Usage and audit | Users, Settings, Usage, More |

Intake jobs, questions, the editor, version compare and the test space open from a process. They are not top-level destinations.

### 6.3 Search and notifications

- Global search sits at the top of the sidebar on laptops and under "More" on phones. It finds records, processes and people the user can see, grouped by type.
- The notification bell shows an unread count. Notifications open the item they refer to.
- A notification never takes focus or covers a form.

## 7. Shared components

Build these once and reuse them in every feature. Astryx has no component for a bottom bar, timeline, money field or KPI tile, so those are assembled from the Astryx parts named here.

### 7.1 Task card

One item of work in the inbox. It is a row in a list on every screen size, so many tasks can be scanned quickly.

| Part | Rule |
| --- | --- |
| Astryx parts | `List` and `ListItem` |
| First line | What to do, starting with a verb: "Approve quote" |
| Second line | Record name, client and process |
| Status | Icon and due time (section 3.2) |
| Action | The whole row opens the task in one tap |
| Order | Breached, then at risk, then by due time. Tasks without a due date come last |
| Marks | "AI draft" when an agent's work is waiting. "Reassigned" when it came from someone else |

New tasks do not move the list while someone is reading it. Show "3 new tasks" at the top to load them.

### 7.2 Record timeline

The full history of a record, from newest to oldest.

| Part | Rule |
| --- | --- |
| Astryx parts | An ordered `List` with `Avatar`, `Icon`, `Text` and `Timestamp` |
| Each entry | Who, what they did, when, and any comment or document |
| People | Round avatar with initials |
| Agents | Square purple AI icon, the agent's name and an "AI agent" label |
| System rules | Neutral icon and the name "Swift Lab" |
| State changes | "Moved from Quoted to Quote Approved" |
| Agent details | Reasoning summary, sources and approver, collapsed by default |
| Filters | All, Comments, Documents, Agent activity |
| Length | Show the latest 20 entries, then "Show earlier activity" |

Entries cannot be edited or deleted. In the portal, the timeline shows only client-safe states and messages.

### 7.3 Form renderer

Builds a form from the definitions the server returns. Section 10 gives the rules for fields.

- Fields follow the definition's order and group headings.
- A field type the app does not know shows a clear message and is reported to monitoring. It never disappears silently.
- Fields the user may not edit appear as plain text, not disabled inputs.

### 7.4 Approval panel

| Part | Rule |
| --- | --- |
| Astryx parts | `Card`, `MetadataList`, `TextArea` and `Button` |
| Heading | The decision needed: "Approve this quote?" |
| Facts | The few values the decision depends on, and the rule that caused it: "Above ₦5,000,000, so a Sales Manager approves" |
| Actions | Approve (primary), Reject (secondary), Delegate (in a menu) |
| Comment | Optional to approve, required to reject |
| Not allowed | Explain why: "You wrote this quote, so someone else must approve it" |
| Result | The panel changes to show who decided and when |

On phones, the actions stay visible at the bottom of the screen. Approving is one tap and needs no second confirmation, unless the action cannot be undone.

### 7.5 AI-suggestion badge

A small purple `Token` with an icon and one of these labels.

| Label | Use |
| --- | --- |
| AI suggestion | Added by AI or a template, with no SOP source |
| AI extracted | Taken from the SOP by AI, with a source |
| AI draft | Prepared by an agent and waiting for a person |

- For low confidence, add "Check this" with the warning icon. Show the confidence level (High, Medium or Low) in the details, not a percentage.
- When a person accepts or edits the item, replace the badge with "Reviewed by" and their name in the details.

### 7.6 Source-link chip

A small neutral chip, built from `Citation` or `Token`, that names the source: "Sales SOP, page 4" or "Sales SOP, section 3.2".

- Selecting it opens the exact passage, highlighted, with a little text around it. Use a side panel on laptops and a bottom sheet on phones.
- SOP text is shown as plain text only.
- An item with several sources shows the first one and "+2".
- If the passage cannot be opened, the chip says why. It does not vanish.

### 7.7 KPI tile

| Part | Rule |
| --- | --- |
| Astryx parts | `Card` in a `Grid` |
| Content | Name, value with unit, target, status, and change from the previous period |
| Change | Say whether it is better or worse, because lower is often better |
| Action | Selecting the tile opens the records behind the number |
| No data | "Not enough data yet" and what is needed. Never show 0 by mistake |

### 7.8 Empty state

Astryx `EmptyState` with a short title, one sentence and one action where useful. Illustrations are not needed. Section 11.2 has the standard wording.

### 7.9 Other shared parts

| Part | Built from | Rule |
| --- | --- | --- |
| Status label | `Icon` and `Text`, or `Badge` | The four statuses in section 3.2 only |
| Bottom bar | Custom, from tokens | Phones only. 56 px high, plus the device's safe area |
| Confirm dialog | `AlertDialog` | Only for actions that destroy something or cannot be undone. The button repeats the verb: "Cancel job" |
| Message after an action | `Toast` | For success only. Errors stay on the page |
| Page notice | `Banner` | For something that affects the whole page |
| Money value | `Text` or `NumberInput` with a ₦ prefix | Section 16.2 |
| Data table | `Table` | Sort, filter and load in pages. Becomes a list on phones |

## 8. Screen patterns

| Screen | Pattern |
| --- | --- |
| Sign-in | One narrow column. Email and password, then the code, or a Google or Microsoft button. Never say which part was wrong |
| Task inbox | List of task cards with tabs for "To do" and "Done". Filters for process and status |
| Record page | Header with state and next actions. Fields and documents in the main column, with the timeline beside it. On phones, the next action comes first, then fields, then the timeline |
| Record list | Table with saved filters in the URL, and export for users who may do so |
| Approvals | The inbox filtered to approvals, using the approval panel |
| Dashboard | Filters, then KPI tiles, then charts |
| Processes | List grouped by department, with status, version and owner |
| SOP upload | Department, then a drop zone or pasted text, with limits shown before choosing a file |
| Intake job | Progress through the stages, then sections and sub-jobs. The stage name is always visible as text |
| Clarifying questions | Up to 10 questions, each with its source passage, an answer field and "Skip". After an answer, show "What changed" |
| Version compare | Added, changed and removed elements, side by side on laptops and in one list on phones. Use words and icons as well as colour |
| Test space | A permanent banner: "Test space. Nothing here is live." Choose which role to act as and move test time forward |
| Insights | The process map with problem steps marked, and a ranked list of the same findings |
| Portal home | Open requests with their status, and "New request" as the main action |
| Portal request page | Current status in plain words, the one thing the client must do now, then documents and history |
| Users and roles | Table with invite, change role and deactivate |
| Usage and audit | Token use against the budget, agent actions, and the audit log with filters and export |

**Insights about people.** Show results about individuals only to permitted roles. Use neutral wording, such as "Work waits longest here", and never a ranking of staff.

## 9. Blueprint editor

### 9.1 Layout

| Region | Content |
| --- | --- |
| Top bar | Process name, version, saved state, undo and redo, "Check for problems" and "Send for approval". A process owner sees "Approve" instead |
| Left palette | Step types to add. Can be collapsed |
| Canvas | Role lanes running left to right, with zoom, fit to screen and a small map |
| Right panel | Properties of the selected element. 380 px wide |
| Bottom panel | List of problems. Collapsed until there are any |

The editor uses the full screen, with the app sidebar collapsed.

### 9.2 Steps on the canvas

Each step shows an icon, its name and its type in words. Shape and icon separate the types, not colour.

| Type | Name in the interface | Shape |
| --- | --- | --- |
| start | Start | Rounded pill |
| task | Task | Rectangle |
| approval | Approval | Rectangle with a check icon |
| agent_task | Agent task | Rectangle with a purple edge and AI label |
| decision | Decision | Diamond |
| parallel_split | Split | Narrow bar, one to many |
| parallel_join | Join | Narrow bar, many to one |
| wait | Wait | Rectangle with a clock icon |
| subprocess | Sub-process | Rectangle with a double edge |
| end | End | Rounded pill with a thick edge |

- Connections show their condition as a short label, such as "Total above ₦5,000,000". Default paths say "Otherwise".
- A loop shows its limit: "Up to 3 times".
- Payment steps show a lock and the words "Payment, no AI". They never offer an agent option, and the panel explains why.
- Selected, focused, problem and AI-suggested steps each look different without relying on colour alone.

### 9.3 Interactions

| Action | Rule |
| --- | --- |
| Add | Drag from the palette, or use the "+" on a connection |
| Connect | Drag between handles, or choose "Connect to" in the panel |
| Edit | Select a step and change it in the panel |
| Delete | Remove at once and offer undo. Say which connections were removed |
| Undo and redo | At least the last 50 changes in the session |
| Save | Automatic. The top bar shows "Saving", "Saved" or "Not saved, retrying" |
| Conflict | If someone else changed the draft, say who and when. Offer to load their version or keep a copy of yours. Never overwrite silently |
| Conditions | Choose a field, comparison and value, joined by "and" or "or". A plain-English sentence shows the result |

### 9.4 Source and problems

- The top of the property panel shows the source chip, confidence and AI badge for the selected element.
- Problems have two levels: **Must fix**, which blocks approval, and **Suggestion**, which does not. Selecting a problem moves to its element.
- Each problem says what is wrong and how to fix it: "The step 'Check stock' has no role. Choose who does it."

### 9.5 List view and small screens

- A **list view** shows the same Blueprint as an ordered, nested list. Everything that can be done on the canvas can also be done there with a keyboard.
- Below 1024 px, the Blueprint is read-only. It opens in list view, with the canvas available to view.
- A note explains: "Open this on a laptop to make changes." Clarifying questions and approval still work on phones.

## 10. Forms

| Topic | Rule |
| --- | --- |
| Layout | One column, with labels above fields. Two short related fields may share a row on wide screens |
| Labels | Always visible. A placeholder never replaces a label |
| Required fields | Most fields are required, so mark the optional ones "Optional" |
| Help | One short line under the label, only when needed |
| Choices | Up to 5: radio buttons. More: a selector. More than 15: add search |
| Validation | Check when the user leaves a field, and again on submit. Clear the message as soon as it is fixed |
| Error on submit | Show a summary at the top with links to each field, and move focus to it |
| Submit button | Names the action: "Send quote". It stays enabled, shows progress, and ignores a second press |
| Saving | Long forms save drafts automatically and say so |
| Leaving | Warn only if there are changes that have not been saved |
| Files | Show type and size limits first, then progress for each file, with cancel and retry. On phones, allow the camera for photos |
| Phone keyboards | Match the field: number, email or phone |
| Dates | Date picker, with typing allowed |

## 11. Loading, empty and error states

### 11.1 Loading

- Show the page frame at once, with `Skeleton` shapes that match the final layout. Do not move content when data arrives.
- Use a small spinner only inside a button or for an action under way.
- For anything longer than about 10 seconds, show the current stage and let the user leave. Notify them when it finishes.
- Show main content before charts and images.
- Keep existing data on screen while refreshing it.

### 11.2 Empty states

| Place | Title | Text and action |
| --- | --- | --- |
| Inbox | No work waiting | New tasks appear here when they are assigned to you. |
| Search or filter | No matches | Try fewer filters. *Clear filters* |
| Processes | No processes yet | Upload an SOP or build one yourself. *Upload SOP*, *Build manually* |
| Dashboard | Not enough data yet | Numbers appear when the first records are completed. |
| Insights | Not enough completed work yet | This compares real work with your process once more records are closed. |
| Portal home | No requests yet | Send your first request and follow it here. *New request* |

### 11.3 Errors

Every error says what happened, whether the user's work is safe, and what to do next.

| Case | Where | Example |
| --- | --- | --- |
| Field error | Beside the field | Enter a discount between 0 and 100. |
| Save failed | Banner near the action | Not saved. Your changes are still here. *Try again* |
| Someone acted first | On the record | Ada approved this 2 minutes ago. *Refresh* |
| No permission or not found | Full page | You cannot open this page. It may not exist, or you may not have access. |
| Unexpected | Full page or section | Something went wrong. Reference: 7F3K-21. *Try again* |
| No live updates | Thin banner | Live updates paused. Checking every 30 seconds. |
| Offline | Thin banner | You are offline. We will retry when you reconnect. |
| File rejected | In the upload area | This file is a scanned image, so we cannot read it yet. Paste the text or build the process yourself. |
| Session ending | Dialog | You will be signed out in 1 minute. *Stay signed in* |

If one part of a page fails, the rest still works.

### 11.4 Intake job states

| State | Style | Message |
| --- | --- | --- |
| Queued | Neutral | Waiting to start |
| Converting | Neutral, with progress | Reading your document |
| Planning | Neutral, with progress | Splitting it into sections |
| Running | Neutral, with progress | Finding roles, steps and rules: 6 of 14 sections |
| Waiting for answers | Info | Your draft is ready. Answer 7 questions to complete it |
| Ready for review | Success | Your draft is ready to review |
| Needs review | Warning | 2 sections need your attention |
| Cancelled | Neutral | You cancelled this job |
| Error | Error | We could not finish. The reason, and what to do next |

Payment sections say "Set up manually, no AI" with a lock icon.

## 12. AI content and agent actions

| Situation | What the user sees |
| --- | --- |
| Element taken from an SOP | "AI extracted" badge, source chip and confidence in the details |
| Element with no source | "AI suggestion" badge and the words "Not in your SOP" |
| Agent draft | "AI draft" heading, a purple edge, and Approve, Edit and Reject |
| Agent reasoning | "Why" section with a short summary and sources, collapsed by default |
| Agent acted on its own | Timeline entry with the agent's name, and a notification to the owner |
| Answer to a question | "AI answer" label with numbered sources. If none is found, say so and do not guess |
| Agent off or failed | "This agent is off. The task has gone to Inside Sales" |
| Agent status text | Say what it is doing: "Drafting the quote". Never pretend it is a person |

- An edited draft shows both the agent and the person who edited it.
- Never use sparkles, glows or typing effects to show AI.
- An AI draft sent to a client goes out under the name of the person who approved it. An automatic message says that it was sent automatically.
- The kill switch is a clearly labelled switch in Admin. It needs one confirmation and takes effect immediately.

## 13. Payments

Swift Lab shows payment **status** only. The provider's hosted checkout handles everything else.

| Element | Rule |
| --- | --- |
| Pay action | "Pay with Paystack" or "Pay with OPay", with the note "You will continue on Paystack's secure page" |
| Amount due | Taken from the invoice or quote, and shown to the client and permitted staff |
| Status labels | Not paid, Checking payment, Part paid, Paid, Payment failed, Overdue |
| Returning from checkout | Show "Checking payment" until the server confirms it. Never show "Paid" because the browser returned |
| Failed or abandoned | "No payment was confirmed. You can try again." |
| Finance confirmation | A normal approval panel for permitted Finance users. No AI badge, draft or suggestion ever appears on it |

Never build a field for a card number, bank account, PIN or one-time bank code. Never show provider account details.

## 14. Responsive rules

| Width | Name | Navigation | Layout |
| --- | --- | --- | --- |
| 360 to 767 px | Phone | Bottom bar | One column. Panels become bottom sheets. Tables become lists |
| 768 to 1023 px | Tablet | Collapsed sidebar | One or two columns. Side panels open as dialogs |
| 1024 to 1439 px | Laptop | Full sidebar | Two columns, with a side panel. Blueprint editing starts here |
| 1440 px and above | Wide | Full sidebar | Same structure, with more table columns. Checked up to 1920 px |

- Design the 360 px layout first. No page scrolls sideways, except the canvas and wide tables inside their own area.
- On phones, keep the main action within thumb reach at the bottom, above the bottom bar.
- A table row on a phone shows its name, status and two key values. The rest is on the record page.
- Do not hide information that a decision depends on. Move it instead.
- Targets for touch are at least 44 by 44 px, with 8 px between them.
- Menus and tooltips can appear away from their button in browsers older than Chrome 125, so check them on the oldest supported phone.

**Slow connections.** Keep each route under 200 KB of compressed JavaScript, except the editor. Load the editor and charts only when opened. Resize images on the server. Never load video or custom fonts.

## 15. Accessibility

The target is WCAG 2.1 AA, with no serious problems in the automated checks.

| Topic | Rule |
| --- | --- |
| Contrast | 4.5:1 for text. 3:1 for large text, icons that carry meaning, and control edges |
| Keyboard | Everything works without a mouse, in a logical order, with no traps |
| Focus | Always visible, using the Astryx focus ring. After a dialog closes, focus returns to where it was |
| Skip link | "Skip to content" on every page, provided by `AppShell` |
| Names | Every control, icon button and chart has a clear accessible name |
| Live changes | Announce save results, errors and job stages politely. Do not announce every small update |
| Colour | Never the only signal |
| Motion | Respect the "reduce motion" setting. Nothing flashes |
| Zoom | Usable at 200% text size and 400% zoom |
| Dragging | Every drag action has a button or menu alternative |
| Time limits | Warn before sign-out and let the user continue |
| Language | Set the page language, so screen readers pronounce text correctly |

Test main tasks with a keyboard and with TalkBack on Android, as well as with axe.

## 16. Content rules

### 16.1 Voice

- Plain English, short sentences and sentence case.
- Buttons start with a verb: "Approve quote", not "OK" or "Submit".
- Say what happened and what to do next. Do not blame the user or make jokes about errors.
- Use the customer's own role and step names from the Blueprint.
- Keep all interface text in message files, ready for translation. Allow about 30% more length.

| Say | Avoid |
| --- | --- |
| Process | Workflow instance |
| Time limit, or Due | SLA (acceptable in Studio and Admin) |
| Section, Part of the document | Sub-job (acceptable in the intake details) |
| Publish | Deploy |
| Problem | Validation error |

### 16.2 Formats

| Type | Rule | Example |
| --- | --- | --- |
| Money | ₦ before the number, with thousands separators. Show kobo only when they are not zero | ₦5,000,000 and ₦1,250.50 |
| Large money in KPI tiles | May be shortened, with the full value available | ₦5.2m |
| Date | Day, short month, year | 23 Dec 2026 |
| Date and time | 24-hour clock in the user's time zone | 23 Dec 2026, 14:30 |
| Recent time | Relative for up to 7 days, with the full time available | 5 minutes ago |
| Due time | Relative when close, otherwise the date | Due in 3 hours |
| Duration | Largest two units | 2 days 4 hours |
| Percentage | No more than one decimal place | 87.5% |
| Phone | International format | +234 803 000 0000 |
| Missing value | Words, not a dash or 0 | Not set |

## 17. Design review checklist

Check each finished screen against this list, and run an unslop audit.

- [ ] The main action is obvious, and there is only one
- [ ] It works at 360 px, on a laptop, and in light and dark mode
- [ ] Loading, empty, success and error states all exist
- [ ] It uses Astryx components and tokens, with no raw values
- [ ] Status uses the four meanings, with an icon and text
- [ ] AI content is labelled, with its source or "Not in your SOP"
- [ ] No payment details appear beyond the rules in section 13
- [ ] It works with a keyboard, and axe reports no serious problems
- [ ] Text is plain and comes from the message files
- [ ] It still looks right with a tenant's logo and colour

## 18. Decisions needing approval

The sources do not settle these points. The document above already uses each proposal.

| # | Decision | Proposal | Reason |
| --- | --- | --- | --- |
| DD-1 | Swift Lab's own primary colour | Astryx blue, #0064E0 | No brand colour exists in the sources. It can change later in the theme alone |
| DD-2 | Font | The device's system font | Fast, free of data cost, and supported everywhere |
| DD-3 | Colour for AI content | Purple, used for nothing else | Separate from the action and status colours |
| DD-4 | Confidence | High, Medium or Low, not a percentage | A percentage suggests more precision than the AI has |
| DD-5 | Clock | 24-hour | Avoids confusion between morning and afternoon in deadlines |
| DD-6 | Tablet editing | Read-only below 1024 px | Follows D27 in the PRD |
| DD-7 | "Powered by Swift Lab" in the portal | Shown in small text in the footer | Tells clients who runs the page. This is a business choice |
| DD-8 | Phone navigation | A custom bottom bar | The Frontend SRS asks for one. Astryx only provides a slide-out menu |
