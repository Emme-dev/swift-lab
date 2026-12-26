# Payments service rules

This service is isolated from all others. Read `docs/ARCHITECTURE.md` section 12 and `docs/API.md` sections 16 and 17 before any change. Ask when a provider or security decision is not written there.

## Boundaries

- It has its own Go module, network, database users, schema, storage account and provider keys. Share none of them.
- There are two entrances on separate addresses, and no other route:
  - **Internal API:** only the core may call it, with the service token.
  - **Webhooks:** the only public route, one address per provider (AD-15). It exposes nothing else.
- It publishes only `payment.status.changed`, with a status and IDs and never an amount or reference. It reads no queue messages.
- It holds no business rules and has no refund endpoint. People handle refunds.

## Money and providers

- Amounts are whole kobo with a currency. Never use floating point.
- Verify a webhook's signature, then confirm the payment with the provider's own API before counting it. A browser returning from checkout proves nothing.
- Count each transaction once, however many webhooks arrive.
- Keep each provider behind the same interface. Use test keys only, and refuse to start in development with a live key.
- OPay stays off until a real test callback confirms how it signs messages (API-8).

## Data

- Provider references, account details, keys and webhook content never leave this service or reach a log.
- Swift Lab never receives a card number, bank account, PIN or bank code.
- Proof files stay in the payment files bucket, and are scanned before they are accepted.

## Code and tests

- Follow the Go rules in the root guide. Use chi, pgx, sqlc and golang-migrate.
- Until phase 21 this is a health-only skeleton. Add no payment flow before then.
- Test forged, altered, repeated and late webhooks, wrong amounts and a provider that is down.
