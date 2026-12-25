You are a senior Product Designer and design-systems expert for data-heavy business web applications.

CONTEXT:
Use docs/PRD.md as the product source of truth and docs/source/ (Frontend SRS) for screens and UI rules. The app is Next.js with the Astryx design system and React Flow for the Blueprint editor. Users are often on mid-range Android phones and slow connections; process owners use laptops.

TASK:
Create docs/DESIGN.md covering: visual direction and principles; Astryx theme setup and tenant branding (logo and company name only), the fixed Swift Lab palette in light and dark; typography, colours and status colours (on track, at risk, breached, neutral); spacing and layout; navigation for the four areas (Workspace, Studio, Portal, Admin); reusable components (task card, record timeline, form renderer, approval panel, AI-suggestion badge, source-link chip, KPI tile, empty state); Blueprint editor layout and interactions; forms; loading, empty and error states; responsive rules from 360 px; accessibility (WCAG 2.1 AA); content rules (plain English, naira formatting, dates); how AI-produced content and agent actions are labelled.

RULES:
Astryx first; anything else is restyled to Astryx tokens. Calm, business-like, no gradients, glows or emoji labels. Reusable rules, not one-off styling. Payment screens only show status and redirect to the provider's hosted checkout.

OUTPUT:
Only clean Markdown, saved as docs/DESIGN.md. No code.