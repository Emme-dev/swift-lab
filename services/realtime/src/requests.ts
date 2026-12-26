import { errorText, log } from "./logs";

const healthPaths = ["/healthz", "/readyz"];

/**
 * Gives each request its IDs, logs it, and turns an unexpected error into a 500 answer.
 * Browsers call this service, so IDs that they send are ignored.
 */
export function withRequestLogs(
  handle: (path: string) => Response,
): (request: Request) => Response {
  return (request) => {
    const started = performance.now();
    const path = new URL(request.url).pathname;
    const requestId = crypto.randomUUID();
    const ids = {
      request_id: requestId,
      correlation_id: crypto.randomUUID(),
    };

    let response: Response;
    try {
      response = handle(path);
    } catch (error) {
      log("ERROR", "request failed unexpectedly", {
        error: errorText(error),
        ...ids,
      });
      response = Response.json(
        {
          code: "internal_error",
          message:
            "Something went wrong. Try again, or contact support with the reference code.",
          details: [],
          requestId,
        },
        { status: 500 },
      );
    }
    response.headers.set("X-Request-Id", requestId);

    // Successful health checks arrive every few seconds.
    if (!response.ok || !healthPaths.includes(path)) {
      log("INFO", "http request", {
        method: request.method,
        path,
        status: response.status,
        duration_ms: Math.round(performance.now() - started),
        ...ids,
      });
    }
    return response;
  };
}
