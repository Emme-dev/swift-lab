import { expect, test, vi } from "vitest";
import { onRequestError } from "./instrumentation";

test("an error is logged without the address or headers", async () => {
  const output = vi.spyOn(console, "log").mockImplementation(() => {});
  await onRequestError(
    new Error("failed"),
    {
      path: "/portal/links/synthetic-token",
      method: "GET",
      headers: { cookie: "synthetic-cookie" },
    },
    {
      routerKind: "App Router",
      routePath: "/portal/links/[token]",
      routeType: "render",
      renderSource: "react-server-components",
      revalidateReason: undefined,
    },
  );
  const line = String(output.mock.calls[0]?.[0]);
  expect(JSON.parse(line)).toMatchObject({
    level: "ERROR",
    service: "web",
    route: "/portal/links/[token]",
  });
  expect(line).not.toContain("synthetic");
  output.mockRestore();
});
