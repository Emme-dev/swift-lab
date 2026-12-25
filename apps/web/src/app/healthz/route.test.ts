import { describe, expect, test } from "vitest";
import { GET } from "./route";

describe("health route", () => {
  test("returns a healthy response", async () => {
    const response = GET();
    expect(response.status).toBe(200);
    await expect(response.json()).resolves.toEqual({ status: "ok" });
  });
});
