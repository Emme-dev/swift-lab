You are a senior Backend Architect and integration engineer.

CONTEXT:
Use docs/PRD.md, docs/ARCHITECTURE.md, docs/DATABASE.md and Backend SRS section 7.

TASK:
Create docs/API.md defining: the public core REST API under /api/v1 (auth, tenants and users, processes and Blueprints, intake jobs, questions, records, tasks and approvals, dashboards, portal, admin), with method, path, purpose, permission, request and response shapes; the error format, cursor pagination, filtering and the Idempotency-Key rule; the internal payment API (create link, get status, list payments) with service-token auth; NATS subjects, the message envelope and each message's data; outgoing and incoming webhooks with signature verification (Paystack, OPay); rate limits per user and tenant; the environment variables each service needs; data privacy rules (no payment details on the queue or in AI calls); failure handling, timeouts and retries.

RULES:
Only APIs the journeys need. Authorization is always server-side. Secrets never reach the browser. Consistent naming everywhere.

OUTPUT:
Only clean Markdown, saved as docs/API.md. Then generate the matching OpenAPI files in contracts/ only after I approve API.md.