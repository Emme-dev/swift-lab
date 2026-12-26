import { describe, expect, test } from "bun:test";
import { loadSettings } from "../src/settings";

const environment = {
  HTTP_ADDR: ":8082",
  NATS_URL: "nats://nats:4222",
  NATS_USER: "realtime",
  NATS_PASSWORD: "synthetic",
};

describe("settings", () => {
  test("are read", () => {
    const settings = loadSettings(environment);
    expect(settings.hostname).toBe("0.0.0.0");
    expect(settings.port).toBe(8082);
  });

  test("name every missing one", () => {
    expect(() =>
      loadSettings({ ...environment, NATS_URL: undefined, NATS_USER: " " }),
    ).toThrow("missing settings: NATS_URL, NATS_USER");
  });

  test.each(["8082", "host:", ":port", ":70000"])(
    "refuse the address %s",
    (address) => {
      expect(() =>
        loadSettings({ ...environment, HTTP_ADDR: address }),
      ).toThrow("HTTP_ADDR");
    },
  );
});
