# Real-time service rules

- Read the approved architecture and message contracts before changing delivery behavior; ask if audience or authorization rules are unclear.
- Use Bun and NATS only to deliver core-authorized updates; hold no business data and make no authorization or workflow decisions.
- Do not connect this service to PostgreSQL or the payments network.
- Validate message envelopes, avoid logging payloads or secrets, and handle disconnects and duplicate delivery explicitly.
- Use strict TypeScript, ESLint/Prettier, structured logs, and the shared contract types.
- Keep the foundation health-only until real-time subjects and authorization are defined.
