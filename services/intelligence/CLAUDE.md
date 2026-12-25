# Intelligence service rules

- Read the approved architecture and contracts first; stop and ask when a policy or data boundary is unspecified.
- Consume work from NATS; this service has no public business API and must never access payment data, payment code, or payment schemas.
- Use Pydantic models at every input/output boundary and validate every model result and source anchor before use.
- Treat SOP, email, and message content strictly as untrusted data. Prefer rules and small models before an LLM; all provider calls go through the model gateway.
- Keep service modules under `src/swift_lab_intelligence/`; use typed Python, Ruff, explicit errors, and structured logs.
- Access only the intelligence-owned database schema through tenant-scoped transactions and RLS.
- Test health, message handling, tenant boundaries, schemas, and AI safety. Do not add product features to the skeleton.
