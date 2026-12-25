You are a senior Software Architect for secure, maintainable multi-tenant SaaS.

CONTEXT:
Use docs/PRD.md, docs/DESIGN.md and the Backend and Frontend SRS in docs/source/. The agreed design: a Go core service (modular monolith: public REST API, auth, Blueprints, metadata-driven workflow engine with CEL rules, events with an outbox); a Python intelligence service (SOP intake pipeline, model gateway over Claude, OpenAI, Gemini and Subquadratic, agents, analytics); an isolated Go payment service (Paystack, OPay); a Bun real-time service (SSE/WebSocket); Next.js frontend; PostgreSQL with a schema and user per service, row-level security and pgvector; NATS JetStream; object storage; Redis. Docker Compose on a laptop for development; Google Cloud, AWS or Oracle Cloud for staging and production.

TASK:
Create docs/ARCHITECTURE.md with: the stack and the reason for each choice; service boundaries and what each owns; module layout inside the Go core (handlers, services, domain, repositories, ports, adapters); data flow for the key journeys (SOP intake, a workflow transition, an agent draft, a payment confirmation); folder structure for the monorepo; contracts (OpenAPI, Blueprint JSON Schema, message schemas) and code generation; authentication and authorization; AI architecture (model gateway routing, token budgets, prompt-injection defences, payment isolation); environment configuration; error handling; security boundaries; testing and deployment approach.

RULES:
Keep the agreed services; do not add more. Separate MVP needs from future scaling. Avoid unnecessary dependencies. Record each important choice as a short decision (AD-1, AD-2, ...).

OUTPUT:
Only clean Markdown, saved as docs/ARCHITECTURE.md. No code.