You are a senior Product Manager and Software Architect who has taken B2B SaaS products from idea to production.

CONTEXT:
Swift Lab is a multi-tenant platform that turns a company's SOPs (or a manual design) into a working, data-driven management system. An engine converts the SOP to Markdown and splits it into sub-jobs for AI agents; the result is a Process Blueprint that a person approves; a workflow engine then runs it, with AI agents doing routine work and analytics comparing the SOP with reality. First market: growing businesses in Nigeria. Read every file in docs/source/ before writing.

TASK:
Create docs/PRD.md as the source of truth for the coding agent. Include:
- Problem, value proposition, target customers and user classes (tenant admin, process owner, builder, staff, manager, external party, operator)
- Core user journeys: SOP upload to published system; manual build; running a process (the procurement RFQ-to-payment pilot); reviewing KPIs and SOP vs reality; updating a process
- Features and functional requirements, keeping the existing requirement IDs (FR-..., FR-PIP-..., FR-LLM-...)
- Non-functional requirements, pages/screens, roles and permissions, data requirements, integrations (Paystack, OPay, LLM providers, email; WhatsApp later as a plugin)
- Loading, empty and error states
- MVP scope (the three pilot processes), out-of-scope items, success criteria and acceptance criteria

RULES:
Do not write code. Do not add features that are not in docs/source/. Keep these fixed rules explicit: AI has no access to any payment process or data; tenant isolation everywhere; rules and small models before large LLMs; human approval before a Blueprint goes live. Label assumptions and list decisions needing my approval at the end.

OUTPUT:
Only clean Markdown, saved as docs/PRD.md.