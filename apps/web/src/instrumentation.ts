import type { Instrumentation } from "next";

function log(
  level: "INFO" | "ERROR",
  msg: string,
  fields: Record<string, unknown> = {},
): void {
  const time = new Date().toISOString();
  console.log(JSON.stringify({ time, level, msg, service: "web", ...fields }));
}

export function register(): void {
  log("INFO", "web app starting");
}

/** Logs the route pattern, never the address, because signed links carry a token in it. */
export const onRequestError: Instrumentation.onRequestError = (
  error,
  request,
  context,
) => {
  const isError = error instanceof Error;
  log("ERROR", "request failed unexpectedly", {
    error: isError ? error.message : String(error),
    stack: isError ? error.stack : undefined,
    digest: isError && "digest" in error ? error.digest : undefined,
    method: request.method,
    route: context.routePath,
  });
};
