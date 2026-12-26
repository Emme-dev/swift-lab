import { afterEach, beforeEach, describe, expect, spyOn, test } from "bun:test";
import { withRequestLogs } from "../src/requests";

const sentId = "0f8b1c1e-6f0e-4b0e-9d55-2f6f0c0d9a11";
let output: ReturnType<typeof spyOn<Console, "log">>;

beforeEach(() => {
  output = spyOn(console, "log").mockImplementation(() => {});
});
afterEach(() => output.mockRestore());

const lines = (): Record<string, unknown>[] =>
  output.mock.calls.map(([line]) => JSON.parse(String(line)));

const send = (path: string, handle: () => Response): Response =>
  withRequestLogs(handle)(
    new Request(`http://localhost${path}`, {
      headers: { "X-Request-Id": sentId, "X-Correlation-Id": sentId },
    }),
  );

describe("request logs", () => {
  test("carry new IDs and leave out the query", () => {
    const response = send("/work?token=synthetic", () => new Response());
    const [entry] = lines();
    expect(entry).toMatchObject({ service: "realtime", path: "/work" });
    expect(entry?.request_id).toBe(response.headers.get("X-Request-Id"));
    expect(entry?.request_id).not.toBe(sentId);
    expect(entry?.correlation_id).not.toBe(sentId);
    expect(entry?.correlation_id).toBeString();
    expect(entry?.duration_ms).toBeNumber();
  });

  test("hide an unexpected error from the caller", async () => {
    const response = send("/work", () => {
      throw new Error("secret detail");
    });
    const body = await response.text();
    expect(response.status).toBe(500);
    expect(body).toContain("internal_error");
    expect(body).not.toContain("secret detail");
    expect(lines()).toHaveLength(2);
  });

  test("skip successful health checks only", () => {
    send("/readyz", () => new Response());
    expect(lines()).toHaveLength(0);
    send("/readyz", () => new Response(null, { status: 503 }));
    expect(lines()).toHaveLength(1);
  });
});
