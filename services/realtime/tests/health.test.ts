import { describe, expect, test } from "bun:test";
import { healthResponse } from "../src/health";

describe("health endpoints", () => {
  test("reports liveness", async () => {
    const response = healthResponse("/healthz", false);
    expect(response.status).toBe(200);
    expect(await response.json()).toEqual({ status: "ok" });
  });

  test("reports readiness only while connected to NATS", async () => {
    expect(healthResponse("/readyz", false).status).toBe(503);
    expect(healthResponse("/readyz", true).status).toBe(200);
  });
});
