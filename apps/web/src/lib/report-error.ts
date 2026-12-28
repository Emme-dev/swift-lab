import { ApiError } from "./api-client";

const MOST_REPORTS = 5; // A page that fails in a loop must not flood the core.
let sent = 0;

/** Sends a browser error to the core, for people who are signed in. Never holds what a person typed. */
export function reportError(error: unknown, reference?: string): void {
  if (error instanceof ApiError || sent >= MOST_REPORTS) return;
  sent += 1;
  const { name, message } =
    error instanceof Error ? error : new Error(typeof error);
  const digest =
    error instanceof Error && "digest" in error
      ? ` (${String(error.digest)})`
      : "";
  fetch("/api/v1/client-errors", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      "Idempotency-Key": crypto.randomUUID(),
    },
    body: JSON.stringify({
      message: `${name}: ${message}${digest}`.slice(0, 2000),
      path: window.location.pathname.slice(0, 500),
      release: process.env.APP_RELEASE,
      requestId: reference,
    }),
    keepalive: true,
  }).catch(() => {
    // Without a connection the report is lost. Reporting that would fail too.
  });
}
