import { expect, test } from "@playwright/test";
import { pretendSignedIn, refusal } from "./helpers";

const PAGES = [
  ...["/sign-in", "/invitation", "/forgot-password", "/reset-password"],
  ...["/app", "/studio", "/portal", "/admin", "/no-such-page"],
  ...["/admin/departments", "/admin/users/x", "/studio/processes/x"],
];
/** docs/DESIGN.md section 14. */
const MOST_SCRIPT = {
  "/sign-in": 300_000,
  "/invitation": 300_000,
  "/portal": 300_000,
  "/app": 350_000,
  "/studio": 350_000,
  "/admin": 350_000,
  "/admin/departments": 350_000,
};

test("every answer has strict security headers", async ({ request }) => {
  const seen = new Set<string>();
  for (const path of [...PAGES, "/healthz"]) {
    const headers = (await request.get(path)).headers();
    expect(headers, path).toMatchObject({
      "cross-origin-opener-policy": "same-origin",
      "referrer-policy": "same-origin",
      "strict-transport-security": "max-age=63072000",
      "x-content-type-options": "nosniff",
      "x-frame-options": "DENY",
    });
    expect(headers["x-powered-by"]).toBeUndefined();
    const policy = headers["content-security-policy"];
    expect(policy).toContain("default-src 'none'");
    expect(policy).toContain("frame-ancestors 'none'");
    expect(policy).not.toContain("unsafe-eval");
    expect(/script-src[^;]*/.exec(policy)?.[0]).not.toContain("unsafe-inline");
    seen.add(/'nonce-([^']+)'/.exec(policy)?.[1] ?? "");
  }
  expect(seen.size, "each answer has its own nonce").toBe(PAGES.length + 1);
});

test("only the public API is forwarded, with its cookies and errors", async ({
  request,
}) => {
  const answer = await request.get("/api/v1/auth/session");
  expect(answer.status()).toBe(401);
  expect(await answer.json()).toMatchObject({ code: "not_signed_in" });
  expect(answer.headers()["cache-control"]).toBe("no-store");
  for (const path of ["/readyz", "/api/readyz", "/api/v1/../../readyz"])
    expect((await request.get(path)).status(), path).toBe(404);
  // Another website cannot make someone's browser change anything.
  const foreign = await request.post("/api/v1/auth/sign-out", {
    headers: { Origin: "https://other.example.test" },
    data: { everywhere: true },
  });
  expect(foreign.status()).toBe(400);
});

test("the policy blocks foreign scripts and nothing of ours", async ({
  page,
}) => {
  const complaints: string[] = [];
  page.on("console", (message) => {
    if (message.type() === "error") complaints.push(message.text());
  });
  page.on("pageerror", (error) => complaints.push(error.message));
  await pretendSignedIn(page, {
    areas: ["workspace", "studio", "portal", "admin"],
  });
  await page.route("**/api/v1/*/x", (route) =>
    route.fulfill({ status: 404, json: refusal("not_found", "Not found.") }),
  );
  for (const path of PAGES) {
    await page.goto(path);
    await page.waitForLoadState("networkidle");
    expect(
      complaints.splice(0).filter((one) => !/status of 404/.test(one)),
      path,
    ).toEqual([]);
  }

  const ran = await page.evaluate(async () => {
    const script = document.createElement("div");
    script.innerHTML = '<img src="/none" onerror="window.planted = true">';
    document.body.append(script);
    await new Promise((resolve) => setTimeout(resolve, 500));
    return "planted" in window;
  });
  expect(ran).toBe(false);
});

test("each page loads little script", async ({ page }, info) => {
  await pretendSignedIn(page, {
    areas: ["workspace", "studio", "portal", "admin"],
  });
  for (const [path, most] of Object.entries(MOST_SCRIPT)) {
    await page.goto(path);
    await page.waitForLoadState("networkidle");
    const size = await page.evaluate(() =>
      performance
        .getEntriesByType("resource")
        .filter(({ name }) => new URL(name).pathname.endsWith(".js"))
        .reduce(
          (sum, one) =>
            sum + (one as PerformanceResourceTiming).encodedBodySize,
          0,
        ),
    );
    info.annotations.push({ type: path, description: `${size} bytes` });
    console.log(`${path}: ${Math.round(size / 1000)} KB of compressed script`);
    expect(size, path).toBeGreaterThan(0);
    expect.soft(size, path).toBeLessThan(most);
  }
});
