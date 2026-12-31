# Swift Lab: Design

**Status:** Approved by the product owner on 25 December 2026, including decisions DD-1 to DD-12. DD-13 was approved on 27 December 2026, DD-14 to DD-35 on 28 December 2026, and DD-36 to DD-39 on 30 December 2026.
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
18. Approved decisions

## 1. Principles

1. **Work first.** The next action is the clearest thing on the screen. Staff finish a routine task in 3 taps or fewer.
2. **Calm and business-like.** Plain surfaces, clear text and few colours. No gradients, glows, emoji labels or decoration. The one exception is the line behind the sign-in pages, which is never used on working pages (DD-15).
3. **Colour carries meaning.** Colour marks status, the current item or the main action. It is never the only signal.
4. **Show where things came from.** AI content always shows its source, or says that it is a suggestion.
5. **Built for a mid-range phone.** Every screen works at 360 px on a slow connection, except the work in section 14 that needs a computer. Laptops get more information, not different rules.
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
| Base | Astryx core defaults for everything except colour. Section 3 replaces every default colour |
| Font | The device's system font (section 4) |
| Radius | Astryx defaults: 4 px inside, 8 px controls, 12 px containers |
| Shadow | None on page content. Low for menus. Medium for dialogs and sheets. In dark mode, a border also marks the edge |
| Motion | Fast and medium durations with standard easing. No bounce |
| Touch devices | A theme adaptation for touch input makes controls at least 44 px high and input text 16 px |
| Colour modes | Light and dark, both required. See section 2.3 |

Every theme change is reviewed in light and dark mode, on a phone and a laptop.

### 2.3 Light and dark mode

- The first visit follows the device's light or dark setting.
- A manual switch offers **System**, **Light** and **Dark**. It is in the user menu, and also on the sign-in and portal pages. On the sign-in pages it is one small button that goes through the three.
- The choice is remembered on that device. "System" keeps following the device if its setting changes.
- The right theme is applied before the page first appears, so the other one never flashes.
- Both modes have the same content, layout and features.

### 2.4 Tenant branding

A tenant admin can set two things: a **logo** and a **company name**. Tenants cannot change any colour, font or spacing.

| Item | Rule |
| --- | --- |
| Where they appear | Portal header, sign-in for that tenant, and the navigation header |
| Logo | PNG, or an SVG made safe on upload. Shown at most 32 px high and 160 px wide |
| Behind the logo | A plain plate in the light Surface colour, or the dark Text primary colour in dark mode, so that most logos stay readable |
| Company name | Shown as text beside the logo, or alone if there is no logo. A long name is shortened on screen, with the full name available |
| Preview | Show the header in both modes before saving, and warn that a white logo will not be visible |
| Logo colours | Shown as supplied. They are never copied into the interface |

The portal shows "Powered by Swift Lab" in small secondary text in the footer.

## 3. Colour

### 3.1 Rules

- The colours in section 3.2 are the only ones allowed. No others may be added, and there are no gradients.
- This section is the only place hex values are written down. The theme turns them into Astryx tokens, and components use the tokens only.
- Hover, pressed, selected-row, shadow and dialog-backdrop effects may use a palette colour at reduced opacity, as set in section 3.4. No other tints or shades are allowed.
- Images keep their own colours: tenant logos, uploaded documents and photos. Nothing else is exempt. Sign-in and payment providers are named in text, without coloured logos.
- Emails and generated PDFs use the light palette.
- Avoid Astryx parts that draw a gradient or fade, such as `Carousel`, or turn the effect off in the theme.

### 3.2 Palette

**Light theme**

| Name | Hex | Use |
| --- | --- | --- |
| Primary (deep green) | #0E3B2E | App header, sidebar, bottom bar, primary buttons, links and headings |
| Accent (lime) | #B6F06E | Highlights, active states, key call-to-action fills and focus rings |
| Background | #F5F5EE | Page |
| Surface | #FFFFFF | Cards, panels, dialogs, and text on deep green buttons |
| Text primary | #0B2A21 | Main text, and text on lime |
| Text secondary | #5F6F68 | Supporting text and the edges of inputs |
| Border | #E2E5DC | Dividers, card edges and quiet fills |

**Dark theme**

| Name | Hex | Use |
| --- | --- | --- |
| Primary (lime) | #B6F06E | Main action, links, active states and focus rings |
| Background | #0A1F18 | Page, and text on lime |
| Surface | #102A22 | Cards, panels, header, sidebar and bottom bar |
| Raised surface | #16362C | Menus, dialogs and sheets |
| Text primary | #F2F5EF | Main text and headings |
| Text secondary | #A7B5AE | Supporting text and the edges of inputs |
| Border | #23443A | Dividers, card edges and quiet fills |

**Status colours**

| Status | Light theme | Dark theme |
| --- | --- | --- |
| On track (green) | #1B7A43 | #4FCB86 |
| At risk (amber) | #8A5A00 | #F2B544 |
| Breached (red) | #B3261E | #FF8F85 |
| Neutral (grey) | #5F6F68 | #A7B5AE |

### 3.3 Using the palette

- Use one filled primary button per region: deep green with white text in light mode, and lime with dark text in dark mode. Other actions are secondary or plain.
- In light mode, a lime button is only for the one key call to action of an area, such as "New request" on the portal home page. It has dark text and a deep green edge, and it replaces the primary button.
- Lime is never used for text, icons, thin lines or chart lines on a light background. It is too pale to see.
- The header, sidebar and bottom bar are dark in both modes, so their content uses the dark theme's text, status and lime colours. The current item is filled lime with dark text.
- Selected tabs, filters and dates are filled lime with dark text. On light backgrounds they also have a deep green edge or underline.
- Selected table rows use a light lime tint and a ticked box.
- Links in running text are underlined, because deep green is close to the main text colour.
- Text on a Border-coloured fill, such as a neutral badge or secondary button, uses Text primary only.
- Status colours sit only on page, surface and raised backgrounds, or on the dark header and sidebar. Never put them on solid lime.
- Use the breached colour on a button only for actions that destroy something or cannot be undone.

**Focus ring.** On dark backgrounds the ring is lime. Lime alone cannot be seen on light backgrounds, so there the ring is lime with a deep green line around it.

### 3.4 Astryx token map

Names refer to section 3.2. Astryx uses "accent" for the main action colour, which is not the same as the Swift Lab lime accent in light mode.

| Astryx token | Light | Dark |
| --- | --- | --- |
| `--color-background-body` | Background | Background |
| `--color-background-surface`, `--color-background-card` | Surface | Surface |
| `--color-background-popover` | Surface | Raised surface |
| `--color-background-muted` | Background | Raised surface |
| `--color-background-inverted` | Primary | Raised surface |
| `--color-background-error-inverted` | Breached | Raised surface |
| `--color-text-primary`, `--color-icon-primary` | Text primary | Text primary |
| `--color-text-secondary`, `--color-icon-secondary` | Text secondary | Text secondary |
| `--color-text-disabled`, `--color-icon-disabled` | Text secondary | Text secondary |
| `--color-accent`, `--color-text-accent`, `--color-icon-accent` | Primary | Primary |
| `--color-on-accent` | Surface | Background |
| `--color-accent-muted` | Lime at 30% | Lime at 10% |
| `--color-border` | Border | Border |
| `--color-border-control`, `--color-border-emphasized` | Text secondary | Text secondary |
| `--color-neutral`, `--color-track`, `--color-skeleton` | Border | Border |
| `--color-success`, `--color-warning`, `--color-error` | On track, At risk, Breached | On track, At risk, Breached |
| `--color-info` | Neutral | Neutral |
| `--color-on-success`, `--color-on-warning`, `--color-on-error`, `--color-on-info` | Surface | Background |
| `--color-success-muted`, `--color-warning-muted`, `--color-error-muted`, `--color-info-muted` | Surface | Surface |
| `--color-on-success-muted`, `--color-on-warning-muted`, `--color-on-error-muted`, `--color-on-info-muted` | Text primary | Text primary |
| `--color-on-dark` | Dark theme Text primary | Text primary |
| `--color-on-light` | Text primary | Light theme Text primary |
| `--color-overlay-hover` | Lime at 20% | Text primary at 5% |
| `--color-overlay-pressed` | Lime at 30% | Text primary at 8% |
| `--color-tint-hover` | Text primary | Text primary |
| `--color-overlay` | Dark theme Background at 50% | Background at 50% |
| `--color-shadow`, `--shadow-low`, `--shadow-med`, `--shadow-high` | Dark theme Background at 10% | Background at 40% |
| `--focus-outline-color` | Primary, with lime filling the gap inside it | Primary |

Three needs have no core Astryx token. Add them as local tokens of the Swift Lab theme:

| Theme token | Light | Dark | Use |
| --- | --- | --- | --- |
| `--swift-lab-navigation` | Primary | Surface | Header, sidebar and bottom bar |
| `--swift-lab-highlight` | Accent | Primary | Solid lime fills and the lime part of the focus ring |
| `--swift-lab-on-highlight` | Text primary | Background | Text and icons on lime |

Astryx also has named-colour tokens. Override all of them, so that no default colour can appear:

| Token family | Maps to |
| --- | --- |
| Green, and `success` text, icons and borders | On track, on a Surface fill |
| Yellow and orange, and `warning` text, icons and borders | At risk, on a Surface fill |
| Red, and `error` text, icons and borders | Breached, on a Surface fill |
| Blue, cyan, teal, purple, pink and gray, and `info` | Text primary for text, Neutral for icons and borders, Border for fills |
| `--shadow-inset-*` | The matching status colour. Text secondary for hover and Primary for selected |
| `--color-syntax-*` | Text primary, with Text secondary for comments and punctuation |
| `--color-data-*` | Section 3.7 |

**Theme settings that are easy to miss**

- Headings use the Primary colour in light mode and Text primary in dark mode.
- The header, sidebar and bottom bar use Astryx's dark-surface context (`MediaTheme`). Its default main action colour is the light text colour, so the theme must set it to lime.
- Selected tabs, dates and navigation items need a component rule in the theme to use the highlight token.
- Status banners have a plain fill, so the theme gives them an edge in their status colour.
- A switch that is off, and any other control with a Border fill, needs an edge in the control border colour.

### 3.5 Contrast

Calculated from the hex values above. Text needs 4.5:1. Icons with meaning, control edges and focus rings need 3:1.

| Light theme pair | On Background | On Surface |
| --- | --- | --- |
| Text primary | 14.03 | 15.36 |
| Text secondary, and Neutral | 4.84 | 5.30 |
| Primary, for headings and links | 11.39 | 12.47 |
| On track | 4.90 | 5.37 |
| At risk | 5.41 | 5.93 |
| Breached | 5.97 | 6.54 |

| Dark colours | On Background | On Surface | On Raised surface | On deep green |
| --- | --- | --- | --- | --- |
| Text primary | 15.61 | 13.87 | 11.94 | 11.33 |
| Text secondary, and Neutral | 8.07 | 7.17 | 6.17 | 5.86 |
| Lime | 12.83 | 11.39 | 9.81 | 9.31 |
| On track | 8.36 | 7.42 | 6.39 | 6.07 |
| At risk | 9.38 | 8.33 | 7.18 | 6.81 |
| Breached | 7.79 | 6.92 | 5.96 | 5.65 |

| Text on a fill | Ratio |
| --- | --- |
| White on deep green | 12.47 |
| Light Text primary on lime | 11.47 |
| Dark Background on lime | 12.83 |
| Text primary on Border | 12.05 light, 9.74 dark |
| White on a light status fill | 5.30 or more |
| Dark Background on a dark status fill | 7.79 or more |

**Pairs that fail and must not be used**

| Pair | Ratio | Use instead |
| --- | --- | --- |
| Lime on white or the light background | 1.34 and 1.22 | Deep green. Lime may only be a fill behind dark text |
| Border colour as the edge of an input | 1.27 light, 1.42 dark | The control border token |
| Light Text secondary on lime | 3.96 | Text primary |
| Light Text secondary on a Border fill | 4.16 | Text primary |
| Light status colours on lime | 4.01 to 4.88 | Put the status on a surface |

Text secondary and the status colours also stay at 4.5:1 or above with the hover, pressed and selected-row tints. The lowest result is 4.52. Do not stack two tints. Repeat these checks whenever a value changes.

### 3.6 Status and AI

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
- Astryx `info` is for helpful notices only. It uses the neutral colour with an "i" icon, and is not a fifth status.

**AI content has no colour of its own.** It is marked by an AI icon, a label that includes the word "AI" or the agent's name, and a dashed edge in the control border colour. Use the dashed edge for nothing else. Never use lime or a status colour to mean "made by AI".

### 3.7 Charts

A chart has at most three series, because the palette has only three suitable colours in each mode.

| Series | Token | Light | Dark | Line or fill |
| --- | --- | --- | --- | --- |
| 1 | `--color-data-categorical-blue` | Primary | Primary | Solid |
| 2 | `--color-data-categorical-orange` | Text secondary | Text secondary | Dashed, or striped with flat lines |
| 3 | `--color-data-categorical-teal` | Accent, with a deep green edge | Text primary | Dotted, or a plain fill |

- In light mode, a third line is a dotted deep green line, because a lime line cannot be seen.
- Neighbouring series do not always differ by 3:1, so always add the line style or pattern and a direct label.
- For more than three series, use small separate charts or a table.
- Targets and reference lines use `--color-data-neutral`, which is Text secondary, as a thin line with a label.
- All other data tokens map to Text secondary and are not used. Do not build heat maps from shades. Show the numbers.
- Use status colours in a chart only to show status.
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
| App frame | Our own small frame (DD-14). The sidebar is 256 px wide and uses `SideNavSection` and `SideNavItem`. On tablets it is 88 px wide and shows each icon with its short label |
| Page header | On the page background. Title, one line of context, status if there is one, and one primary action |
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
- The avatar opens the user menu, with My account, the colour mode and sign out. My account is there for every user, in every area.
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
- A notification never takes focus or covers a form, and never includes payment details.
- The Notifications page has a "Preferences" button. My account opens the same preferences.

## 7. Shared components

Build these once and reuse them in every feature. Astryx has no component for a bottom bar, timeline, money field or KPI tile, so those are assembled from the Astryx parts named here.

### 7.1 Task card

One item of work in the inbox. It is a row in a list on every screen size, so many tasks can be scanned quickly.

| Part | Rule |
| --- | --- |
| Astryx parts | `List` and `ListItem` |
| First line | What to do, starting with a verb: "Approve quote" |
| Second line | Record name, client and process |
| Status | Icon and due time (section 3.6) |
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
| Agents | Square AI icon with a dashed edge, the agent's name and an "AI agent" label |
| System rules | Neutral icon and the name "Swift Lab" |
| State changes | "Moved from Quoted to Quote Approved" |
| Version changes | "Ada moved this record from version 4 to version 5" |
| Handovers | One entry each: "Chidi wrote this quote, so it went to Ada", then "Bola (admin) gave this step to Musa" (DD-38) |
| Skipped agent | "Agent skipped: condition not met", from "Swift Lab". Never show the amount or the limit (DD-39) |
| Agent details | Reasoning summary, sources and approver, collapsed by default |
| Filters | All, Comments, Documents, Agent activity |
| Length | Show the latest 20 entries, then "Show earlier activity" |

Entries cannot be edited or deleted. In the portal, the timeline shows only client-safe states and messages.

### 7.3 Form renderer

Builds a form from the definitions the server returns. Section 10 gives the rules for fields.

- Fields follow the definition's order and group headings.
- A field type the app does not know shows a clear message and is reported to monitoring. It never disappears silently.
- Quick answers are buttons above the fields. Choosing one fills in the fields, which stay visible and can still be changed before "Finish step" (DD-27).
- "Finish step" is the button text when the builder gave the step no text of its own.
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
| Sent on | When the approver cannot decide, show the new approver why: "Chidi wrote this quote, so it came to you" |
| Nobody can decide | "Nobody can approve this yet. An admin has been told." The due time stays visible (DD-38) |
| Result | The panel changes to show who decided and when |

On phones, the actions stay visible at the bottom of the screen. Approving is one tap and needs no second confirmation, unless the action cannot be undone.

### 7.5 AI-suggestion badge

A small neutral `Token` with the AI icon, a dashed edge and one of these labels.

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
| Status label | `Icon` and `Text`, or `Badge` | The four statuses in section 3.6 only |
| Bottom bar | Custom, from tokens | Phones only. 56 px high, plus the device's safe area |
| Confirm dialog | `AlertDialog` | Only for actions that destroy something or cannot be undone. The button repeats the verb: "Cancel job". A step that cannot be undone always has one, with a short summary and "This can't be undone." (DD-28) |
| Message after an action | `Toast` | For success only. Errors stay on the page |
| Page notice | `Banner` | For something that affects the whole page |
| Money value | `Text` or `NumberInput` with a ₦ prefix | Section 16.2 |
| Data table | Our own plain HTML table (DD-16) | Sort, filter and load in pages. Becomes a list on phones |

## 8. Screen patterns

| Screen | Pattern |
| --- | --- |
| Sign-in | Three steps, shown at the top on a phone and in a green side panel on a laptop. The workspace address first, remembered in the browser, then the company name appears. Then email and password, or a Google or Microsoft button, then the code. Never say whether the email or the password was wrong. Say that an account is locked only at the code step (API-28). The design is on the page "Sign-in" of the Pencil file (DD-15). When setting up two-factor sign-in, the key is hidden until "Show key" is chosen, next to "Copy key", and is never shown again (DD-33) |
| Task inbox | List of task cards with tabs for "To do" and "Done". Filters for process and status |
| Record page | Header with state and next actions. Fields and documents in the main column, with the timeline beside it. On phones, the next action comes first, then fields, then the timeline |
| Record list | Table with saved filters in the URL, and export for users who may do so |
| Approvals | The inbox filtered to approvals, using the approval panel |
| Dashboard | Filters, then KPI tiles, then charts |
| Processes | List grouped by department, with status, version and owner |
| SOP upload | Department, then a drop zone or pasted text, with limits shown before choosing a file. If the process has an open draft, a warning above the start button: "This will replace the current draft when the new one is ready". It does not block (DD-36) |
| Intake job | Progress through the stages, then sections and sub-jobs. The stage name is always visible as text |
| Clarifying questions | Up to 10 questions, each with its source passage, an answer field and "Skip". After an answer, show "What changed" |
| Version compare | Added, changed and removed elements, side by side on laptops and in one list on phones. Use words and icons as well as colour. The version history shows who approved, published or sent back each version, with the comment |
| Test space | A permanent banner: "Test space. Nothing here is live." Choose which role to act as ("Acting as Finance"). "Advance time" offers 1 hour, 1 working day, until the next deadline and a custom time, next to a test clock that is always visible. A "Phone preview" switch shows the step at 360 px (DD-21) |
| Publish | On the version page, for the process owner. "Publish live" is disabled until a test case has finished on this version, with the reason beside it: "Run one test case from start to end first". Untested paths are a list below it, as a reminder. "Send back to builder" is the secondary action and needs a comment (DD-18 to DD-20) |
| Move open records | Opens after publishing. A table of open records with check boxes, all movable ones selected. Records that must stay are listed apart, each with its reason: "The step Check stock was removed". A confirmation says "This can't be undone" (DD-17) |
| Insights | The process map with problem steps marked, and a ranked list of the same findings |
| Portal home | Open requests with their status, and "New request" as the main action |
| Portal request page | Current status in plain words, the one thing the client must do now, then documents and history |
| Users and roles | Table with invite, change role and deactivate |
| Stuck approvals | In Admin settings, for tenant admins. A list with only the record number, step and reason, each with "Choose someone". Offer only people who may decide. No link to the record and no amounts (DD-38) |
| Settings | Sections for departments, working hours, agents, integrations and notification defaults. Working hours show the days, hours, public holidays and the workspace's own exceptions. Process settings show the same values as plain text, with "Set by your admin" (DD-26) |
| Usage and audit | Token use against the budget, agent actions, and the audit log with filters and export |
| My account | One column with sections: password, two-factor sign-in, recovery codes ("7 of 10 left"), signed-in devices, each with "Sign out", and notification preferences. A tenant admin sees "Required for admins" instead of a way to turn two-factor sign-in off (DD-34) |
| Notifications | List, newest first, with "Preferences" in the header |
| Notification preferences | Seven rows, each with an in-app and an email switch. In-app "New task" and "Escalated" show "Always on" instead of a switch. A line below says that important notices are always sent (DD-35) |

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
| agent_task | Agent task | Rectangle with a dashed edge and AI label |
| decision | Decision | Diamond |
| parallel_split | Split | Narrow bar, one to many |
| parallel_join | Join | Narrow bar, many to one |
| wait | Wait | Rectangle with a clock icon |
| subprocess | Sub-process | Rectangle with a double edge |
| end | End | Rounded pill with a thick edge |

- Connections show their condition as a short label, such as "Total above ₦5,000,000". Default paths say "Otherwise".
- A loop shows its limit: "Up to 3 times".
- A connection that opens a case says so and names the role: "Opens a case for Inside Sales". It is offered only on connections from a decision.
- Payment steps show a lock and the words "Payment, no AI". They never offer an agent option, and the panel explains why.
- Selected, focused, problem and AI-suggested steps each look different without relying on colour alone. A selected step has a thick Primary edge, a problem step has the breached icon, and a suggested step has the AI badge.
- Connections use the Text secondary colour. The selected connection is thicker and uses Primary.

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
| Conditions | Choose a field, a comparison, and a value or another field of the same type, joined by "and" or "or". A plain-English sentence shows the result, such as "PO total equals quote total" |
| Agent step | Choose the action type first. Only the levels that it allows are offered, with a line that explains the limit: "A person approves every message to a client" (DD-23) |
| Agent limits | At level 3, the panel asks for the most actions a day and the fields it may change. It also has the number of errors or rejections before it drops to level 1, and an optional condition. "Works in working hours only" is shown as text (DD-24) |
| Approver cannot decide | "If the approver can't decide this one, send to:" with a role. The default is the process owner. With a value limit, a role must be chosen. Not shown on payment steps (DD-30) |
| Quick answers | On a task step, add an answer with its text and what it fills in: a fixed value, the value of another field, or nothing (DD-27) |

### 9.4 Source and problems

- The top of the property panel shows the source chip, confidence and AI badge for the selected element.
- Problems have two levels: **Must fix**, which blocks approval, and **Suggestion**, which does not. Selecting a problem moves to its element.
- Each problem says what is wrong and how to fix it: "The step 'Check stock' has no role. Choose who does it."

### 9.5 List view and small screens

- A **list view** shows the same Blueprint as an ordered, nested list. Everything that can be done on the canvas can also be done there with a keyboard.
- Below 1024 px, the Blueprint is read-only. It opens in list view, with the canvas available to view.
- A note explains: "Open this on a laptop to make changes." Clarifying questions and approval still work on phones. Publishing does not: phones show the status and "Publish from a computer" (DD-18).

## 10. Forms

| Topic | Rule |
| --- | --- |
| Layout | One column, with labels above fields. Two short related fields may share a row on wide screens |
| Labels | Always visible. A placeholder never replaces a label |
| Required fields | Most fields are required, so mark the optional ones "Optional" |
| Help | One short line under the label, only when needed |
| Choices | Up to 5: radio buttons. More: a selector. More than 15: add search |
| Validation | Check when the user leaves a field, and again on submit. Clear the message as soon as it is fixed |
| Error on submit | Show a summary at the top with links to each field, and move focus to it. A form with one field shows only the message below that field, and moves focus there. After a refused password or code, announce the message and move focus to that field |
| Submit button | Names the action: "Send quote". It stays enabled, shows progress, and ignores a second press |
| Saving | Long forms save drafts automatically and say so |
| Leaving | Warn only if there are changes that have not been saved |
| Offline | Keep the entries on the phone and show "Saved on this phone. Finish when you're back online." beside a disabled "Finish step". Nothing is sent automatically. Photos and files need a connection. Signing out deletes the entries, after a warning (DD-29) |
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
| Job already running | On the upload page | A job for this document is already running. *Open job* |
| Draft waits for approval | On the upload page | This process has a draft waiting for approval. Decide on it before you start a new job. *Open draft* |
| No permission or not found | Full page | You cannot open this page. It may not exist, or you may not have access. |
| Unexpected | Full page or section | Something went wrong. Reference: 7F3K-21. *Try again* |
| No live updates | Thin banner | Live updates paused. Checking every 30 seconds. |
| Offline | Thin banner | You are offline. What you type is saved on this phone. |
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
| Agent draft | "AI draft" heading, a dashed edge, and Approve, Edit and Reject |
| Agent reasoning | "Why" section with a short summary and sources, collapsed by default |
| Agent acted on its own | Timeline entry with the agent's name, and a notification to the owner |
| Answer to a question | "AI answer" label with numbered sources. If none is found, say so and do not guess |
| Agent off or failed | "This agent is off. The task has gone to Inside Sales" |
| Agent skipped | At level 3, when the condition is not met: "Agent skipped: condition not met". The fallback role gets a normal task, without an AI badge (DD-39) |
| Agent switched off | "Turned off by Ada, 23 Dec 2026, 14:30", and where its work goes now |
| Agent dropped to level 1 | "This agent now needs approval, after 5 errors", with "Restore level 3" for the process owner |
| Agent in a test | The plain label "Simulated agent". With real AI, the label "Test" |
| Real AI in a test | "Use real AI" with the estimated cost, for the process owner only. A warning at 80% of the budget. Disabled with "This month's AI budget is used up" when it is used |
| Agent status text | Say what it is doing: "Drafting the quote". Never pretend it is a person |

- An edited draft shows both the agent and the person who edited it.
- Never use sparkles, glows or typing effects to show AI.
- A person approves every message that an agent writes to a client. It goes out under the name of the person who approved it. A message sent by a fixed rule says that it was sent automatically.
- The kill switch is a clearly labelled switch, on the agent step's panel in the editor for the process owner, and in Admin settings for tenant admins (DD-25). It needs one confirmation and takes effect immediately. Admin settings also have "Turn off all agents" and "Turn on all agents". An agent that was turned off by itself stays off, and the confirmation says so.

## 13. Payments

Swift Lab shows business amounts and the payment **status**, to people allowed to see them (DD-31). The provider's hosted checkout handles everything else.

| Element | Rule |
| --- | --- |
| Pay action | "Pay with Paystack" or "Pay with OPay", with the note "You will continue on Paystack's secure page" |
| Amount due, amount paid | Shown only to Finance, and to the client for their own request |
| Other staff with a role in the process | Only "Payment confirmed" or "Waiting for payment". The payment section is left out completely, with no lock, placeholder or "hidden" note |
| Status labels, for Finance and the client | Not paid, Checking payment, Part paid, Paid, Payment failed, Overdue |
| Returning from checkout | Show "Checking payment" until the server confirms it. Never show "Paid" because the browser returned |
| Failed or abandoned | "No payment was confirmed. You can try again." |
| Finance confirmation | A normal approval panel for permitted Finance users. No AI badge, draft or suggestion ever appears on it |
| Paying a supplier | Swift Lab has no "Pay supplier" action. Finance pays outside Swift Lab and chooses "Record supplier payment", with method, reference, amount, date and a proof file. Only Finance sees it (DD-37) |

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
- **Work that needs a computer.** Editing a Blueprint, testing, "Publish live" and "Move open records" need 1024 px or more. Smaller screens show the status or the results, and say "Publish from a computer" or the same for the other work (DD-18, DD-21).
- Targets for touch are at least 44 by 44 px, with 8 px between them.
- Menus and tooltips can appear away from their button in browsers older than Chrome 125, so check them on the oldest supported phone.

**Slow connections.** Keep the first view of each route under 300 KB of compressed JavaScript for sign-in, invitation and portal pages, and under 350 KB for the other areas (DD-13). The Blueprint editor is excepted. Load the editor, charts, menus, dialogs and large tables only when they are needed. Resize images on the server. Never load video or custom fonts.

## 15. Accessibility

The target is WCAG 2.1 AA, with no serious problems in the automated checks.

| Topic | Rule |
| --- | --- |
| Contrast | 4.5:1 for text. 3:1 for large text, icons that carry meaning, and control edges. Section 3.5 lists the checked pairs |
| Keyboard | Everything works without a mouse, in a logical order, with no traps |
| Focus | Always visible, using the focus ring in section 3.3. After a dialog closes, focus returns to where it was |
| Skip link | "Skip to content" in every area, provided by the app frame |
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
- [ ] It uses Astryx components and tokens, with no raw values, no colours outside section 3.2 and no gradients
- [ ] Status uses the four meanings, with an icon and text
- [ ] AI content is labelled, with its source or "Not in your SOP"
- [ ] No payment details appear beyond the rules in section 13
- [ ] It works with a keyboard, and axe reports no serious problems
- [ ] Text is plain and comes from the message files
- [ ] It still looks right with a tenant's logo and a long company name

## 18. Approved decisions

DD-1 to DD-12 were approved on 25 December 2026, DD-13 on 27 December 2026, DD-14 to DD-35 on 28 December 2026, and DD-36 to DD-39 on 30 December 2026. The document above already uses them. DD-17 to DD-35 come from the design review and also add requirements to `PRD.md` and the Frontend SRS, and so do DD-36 to DD-39, which answer the questions it raised.

| # | Decision | Proposal | Reason |
| --- | --- | --- | --- |
| DD-1 | Palette and tenant branding | **Decided:** the fixed palette in section 3.2, with tenant logo and name only | Set by the product owner on 25 December 2026 |
| DD-2 | Font | The device's system font | Fast, free of data cost, and supported everywhere |
| DD-3 | How to mark AI content | AI icon, label and dashed edge, with no colour of its own | The fixed palette has no colour to spare |
| DD-4 | Confidence | High, Medium or Low, not a percentage | A percentage suggests more precision than the AI has |
| DD-5 | Clock | 24-hour | Avoids confusion between morning and afternoon in deadlines |
| DD-6 | Tablet editing | Read-only below 1024 px | Follows D27 in the PRD |
| DD-7 | "Powered by Swift Lab" in the portal | Shown in small text in the footer | Tells clients who runs the page. This is a business choice |
| DD-8 | Phone navigation | A custom bottom bar | The Frontend SRS asks for one. Astryx only provides a slide-out menu |
| DD-9 | Status hex values | The values in section 3.2 | They pass WCAG AA on every background where status is allowed |
| DD-10 | Focus ring on light backgrounds | Lime with a deep green line around it | Lime alone reaches only 1.34:1, and 3:1 is needed |
| DD-11 | Reduced opacity | Palette colours only, for hover, pressed, selected rows, shadows and backdrops | These effects need a tint, and this adds no new base colour |
| DD-12 | Charts | At most three series | The palette has only three suitable colours in each mode |
| DD-13 | Size of a first page view | At most 300 KB of compressed JavaScript for sign-in, invitation and portal pages, and 350 KB for the other areas, instead of 200 KB | An empty Next.js page is 134 KB, and the Astryx theme, button and text field add 131 KB. The server draws the page before the script arrives, and browsers keep the script after the first visit |
| DD-14 | App frame | Our own small frame around Astryx's navigation items, buttons and menus, instead of `AppShell` and `SideNav` | With both, every laptop page loads 371 KB of JavaScript, which is over the limits in DD-13. With our own frame it loads 299 KB |
| DD-15 | Look of the sign-in pages | The Swift Lab logo as drawn, with "Labb", and a lime line behind the page. Screen readers hear "Swift Lab". The device's own font stays, not Inter as in the design | Decided by the product owner on 28 December 2026. Nobody works on these pages, so the line does not distract. A custom font would slow the first page (section 14) |
| DD-16 | Data tables | A plain HTML table with our theme tokens, instead of Astryx's `Table` | With `Table`, the users page loads 375 KB of JavaScript on a laptop, over the 350 KB limit in DD-13. With our own table it loads 340 KB. Screen readers still get a real table |
| DD-17 | Open records after a new version | They finish on their version. The process owner can move them after a preview, completely or not at all. A record stays if a current step, or a step or connection directly around it, was removed or changed, or while Finance decides on its cancellation | Work in progress must not break or lose a parallel path |
| DD-18 | Publishing | Only the process owner, only on a computer (1024 px or wider), with an explicit "Publish live". The same goes for moving open records | Going live affects everyone in the process, so it must not happen by a stray tap |
| DD-19 | Test before publishing | One test case must run from start to end on that exact version. Untested paths are only a reminder | It proves that the version works without blocking on rare paths |
| DD-20 | Send back to builder | Needs a comment. The version is withdrawn and a new draft is made from it, because approved versions never change | The builder knows what to fix, and the history stays complete |
| DD-21 | Test space | One person can act as every role, which is recorded. Each test case has its own clock. Different people are checked by role. Phones show results only | One person must be able to test a whole process |
| DD-22 | Agents in tests | Simulated by default. Only the process owner can use real AI, after seeing the cost and within the token budget | Testing must not use up the budget by surprise |
| DD-23 | Agent action types | Read and summarise 3, Draft for review 1, Update internal fields 3, Message or commitment to a client 1, Delete data 1. Updating includes creating a record. The levels of the pilot agents changed with this | The type of work decides the risk. A draft always waits for a person |
| DD-24 | Limits at level 3 | A daily maximum, listed fields, working hours only, and a drop to level 1 after a set number of errors or rejections. The owner restores the level. Work outside a limit goes to the fallback role | Fully automatic work needs firm edges |
| DD-25 | Kill switch | Process owners for their own processes, tenant admins for any agent or all. An owner cannot turn on what an admin turned off | The person closest to the work can act at once |
| DD-26 | Working hours | Set once per workspace in Admin settings. Operators load the public holidays, and the workspace adds exceptions. Read-only in process settings | One calendar for every deadline |
| DD-27 | Quick answers | Set up per step by the builder. The filled values are shown before finishing | Faster on a phone, without hiding what is saved |
| DD-28 | Steps that cannot be undone | Always a confirmation with a summary. It does not count towards the 3 taps | A stray tap must not sign a delivery note |
| DD-29 | Offline | Form entries stay on the phone until the person finishes the step online. No files, and no automatic sending in the MVP. Sign-out deletes them | Nothing is lost, and nothing is sent without the person knowing |
| DD-30 | Approver cannot decide | Each approval names a role, with the process owner as default. A value limit needs a named role. Payment steps and cancellations have none | Work does not get stuck, and a limit cannot be avoided |
| DD-31 | Payment information | Finance sees everything, and the client their own request. Other roles in the process see only whether the payment is confirmed. Quote and invoice totals still follow the role | Staff need to know whether to continue, not how much was paid |
| DD-32 | Who sees records | Staff see all records in processes where they hold a role, owners those of their processes, managers those of their team or branch | Confirms API-1 |
| DD-33 | Two-factor key | Hidden by default, with "Show key" and "Copy key". Never shown again after setup | Someone nearby cannot read it, and it is easy to use on the same phone |
| DD-34 | My account | One page for every user: password, two-factor sign-in, recovery codes and devices. Turning two-factor off or making codes needs the password or a code. Admins cannot turn it off | People can secure their own account without an admin |
| DD-35 | Notification preferences | Seven kinds, in-app and email apart, all on by default. In-app "New task" and "Escalated" stay on. Important notices are outside the choices | Fewer messages, without missing work |
| DD-36 | One job per document | One working job at a time, with a link to it. Starting a job warns that the current draft will be replaced, but does not block. The draft is replaced when the new one is ready, and stays in the history. A draft that waits for approval blocks a new job | Work is not lost when a job fails, and nothing changes under an approver |
| DD-37 | Payments to suppliers | Finance pays outside Swift Lab and records the payment with a proof file. No payouts in the MVP | Sending money out carries more risk than receiving it, and the pilot does not need it |
| DD-38 | Nobody can approve | The step stays open. A tenant admin is told and gives it to another person, seeing only the record number, step and reason. Due times go on, and each handover is on the timeline | Nothing approves itself, and admins still do not see records (API-1) |
| DD-39 | Condition at level 3 not met | A normal task for the fallback role, and "Agent skipped: condition not met" on the timeline, without the amount. It does not count towards the drop to level 1 | The limit worked as planned, so the agent made no mistake |
