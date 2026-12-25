# Payments service rules

- Read the approved architecture, database, and API contracts before changes; ask when a provider or security decision is not specified.
- Keep this Go service and its module, database user, schema, and provider credentials isolated from all other services.
- Only the core may call the internal payment API. Do not add payment service routes to the public web/API surface.
- Never expose card/bank credentials to the core, queue, intelligence service, logs, or browser. Use provider-hosted checkout and return status only.
- Follow the Go conventions in the root guide, use chi and explicit error handling, and keep provider integrations behind interfaces.
- Keep this foundation as a health-only skeleton; add no payment flows until their contracts and security boundaries are approved.
- Test health behavior and any future provider adapter with test credentials only.
