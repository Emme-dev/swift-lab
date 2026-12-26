# Real-time service rules

This service delivers updates that the core has already authorised. Read `docs/ARCHITECTURE.md` section 5.3 and `docs/API.md` section 12 first. Ask if an audience or authorization rule is unclear.

- Listen to one NATS subject, `notify.user`, and publish nothing.
- The core names the recipients in each message. Never work out, widen or guess who may see something.
- Send only what changed: an event, a type and an ID. Never send content, a payment status or an amount. The browser fetches the data from the core.
- Check the live cookie with the core's public key. This service cannot create tokens.
- Close a connection at once when a `session.ended` message names its session.
- Hold no business data. Do not connect to PostgreSQL, storage or the payments network.
- Validate every message envelope. Handle disconnects and repeated messages explicitly.
- Never log message contents, cookies or secrets.
- Use Bun, strict TypeScript, ESLint, Prettier, structured logs and the generated contract types.
- This is a health-only skeleton until phase 6.
- Test wrong recipients, expired tokens, reconnecting and repeated messages.
