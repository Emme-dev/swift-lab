# Web application rules

Read `docs/DESIGN.md` and the relevant part of `docs/API.md` before building a screen. Ask if a route, state or behaviour is not described.

## Boundaries

- The browser calls only the core, at `/api/v1`, and `/live` for updates. Never call intelligence or payments.
- Nothing secret belongs in this app, and no variable may start with `NEXT_PUBLIC_`.
- Hiding a button is not security. Use `allowedActions` from the core to show or hide it. The core checks again.
- Show SOP, message, user and AI content as plain text. Never put it into the page as HTML.

## Payments

- Show business amounts and the payment status only from `amounts` in the core's answers. If `amounts` is missing, the person may not see them: show nothing, not a zero.
- The Pay button asks the core for `checkoutUrl` and redirects to it. Do nothing else with payments.
- Returning from checkout proves nothing. Show "Checking payment" until the core says more.
- Never build a field for a card number, bank account, PIN or bank code. Never copy an internal payment type here: the build fails.

## Code

- Use Next.js App Router, strict TypeScript and Astryx. Keep the `/app`, `/studio`, `/portal` and `/admin` areas.
- Put feature code in `src/features/`, and shared helpers in `src/lib/`.
- Use the generated types in `src/generated/`. Do not write request types by hand.
- Draw process forms from the definitions the core returns.
- The Swift Lab theme is the only place for colour values. Where the Astryx notes below differ from `docs/DESIGN.md`, `docs/DESIGN.md` wins.
- Design the 360 px layout first. Every screen has loading, empty and error states, works with a keyboard and meets WCAG 2.1 AA.
- Never use sparkles, glows or gradients, and always label AI content.
- Put all interface text in `messages/`: sign-in and the frame of the areas in `en.ts`, and everything behind sign-in in `en-work.ts`. Sign-in is close to its size limit, so it must not import `en-work.ts` or `src/lib/work-icons.tsx`.
- Call the core only with `call` from `src/lib/api-client.ts`. It renews the session, and it turns every failure into an `ApiError`. Send errors that people see through `FailureNotice`.
- After changing `src/themes/swift-lab/swiftLabTheme.ts`, run `npm run theme:build` and hand over the built files with it. Never edit the built files.

## Size

- `npm run test:web` fails when a first view goes over its limit in `docs/DESIGN.md` section 14. Laptop pages are close to the portal's limit of 300 KB.
- Load menus, dialogs, bottom sheets and large tables only when they are opened, with `useLoaded`, as in `src/features/shell/lazy-menu.tsx`.
- `Popover`, `DropdownMenu`, `Selector`, `Table`, `AppShell` and `SideNav` each add 40 to 130 KB.
- Data tables use `Records` in `src/lib`, never Astryx's `Table` (DD-16). This replaces the `Table` advice in the Astryx section below.

## Tests

- Test plain logic with Vitest, next to the code. Test screens in `tests/e2e/` with Playwright, and call `expectGoodScreen` on each new screen and state. It checks light and dark, accessibility and sideways scrolling.

<!-- ASTRYX:START -->

Astryx v0.7.35 · 90+ components
CLI: run every command as `npx @astryxdesign/cli@0.7.35 <cmd>` (shown below as `astryx ...`).

SETUP (once, in app entry e.g. main.tsx) — without these, components render unstyled:
import "@astryxdesign/core/reset.css";
import "@astryxdesign/core/astryx.css";
reset.css makes the page follow the OS light/dark setting. Existing app whose own colors don't follow it (no light-dark() or prefers-color-scheme): add :where(html:not([data-theme])) { color-scheme: light } after the imports, plus .dark { color-scheme: dark } if it puts .dark on <html>. A <Theme> doesn't change the app's own colors.

WORKFLOW — start every page from a template, never from scratch:

1. `astryx build "<idea>"` — names the template to scaffold from and the parts it lacks.
2. `astryx template <name> <path>` — scaffold it; keep its frame, gap and padding; replace the content.
3. `astryx component <Name>` to read props before using one; `astryx template <Block>` prints a block example to read for a part it lacks. Astryx names differ from other libraries: buttons, badges, tokens and tabs take their text in `label` (Text, Heading and Link take children), booleans start with `is` or `has` (`isOpen`, `isDisabled`), and every input takes `value` and `onChange`.
   Changing an existing page? Keep it: skip step 2 and add components inside its sections; read a block example when it helps.

RULES:

- No <div> — components handle all layout and spacing.
- Read `astryx docs layout` before changing a template's frame.
- Dense data = rows (Table, List/Item), not Card-wrapped lists. Badge = counts only.
- Style with component props first, then tokens (var(--color-_|--spacing-_|--radius-\*)). No raw hex/px. No StyleX/Tailwind compiler here — don't use xstyle/utility classes directly. Some templates use StyleX and need a compiler plugin; see `astryx docs styling-overview`.
- Palettes and custom colors go through the theme, never :root overrides; so does a denser or roomier app, never gap and padding changes page by page. A change to one kind of part (the sidebar, its selected item, the gaps in a form) is a theme change too, not props on one page. Run `astryx theme add <slug>` to import; in code, extend an imported theme to customize it; `theme eject <slug>` only forks source. See `astryx docs theme`.
- SELF-CHECK: re-read the file; replace any raw <div>/<span>, imported .css/@apply, or hardcoded #hex/px with the component or a token.

`astryx help` lists every command. Key ones beyond the workflow:
search "<query>" find any component / hook / doc / template
discover <words> integrations you could add
docs <topic> getting-started, principles, tokens, theme … (`astryx docs` lists all)
docs cli commands and API reference
docs authoring build an integration package, and every field it holds
upgrade --from <old version> --apply run after a dependency bump
To remove this block, run `astryx init --remove-agents`, which removes it from the agent files at the project root and in the folder you run it in; from any other file it leaves, delete everything from ASTRYX:START to ASTRYX:END.

<!-- ASTRYX:END -->
