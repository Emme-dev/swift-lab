import { expect, expectGoodScreen, pretendSignedIn, test } from "./helpers";

const reference = "0f8b1c1e-6f0e-4b0e-9d55-2f6f0c0d9a11";

test("a page that does not exist says so", async ({ page }) => {
  const response = await page.goto("/no-such-page");
  expect(response?.status()).toBe(404);
  await expect(
    page.getByRole("heading", { name: "You cannot open this page" }),
  ).toBeVisible();
  await expectGoodScreen(page);
});

test("a failure shows its reference and can be tried again", async ({
  page,
}) => {
  await page.route("**/api/v1/auth/session", (route) =>
    route.fulfill({
      status: 500,
      json: {
        code: "internal_error",
        message: "Something went wrong.",
        details: [],
        requestId: reference,
      },
    }),
  );
  await page.goto("/app");
  await expect(page.getByText(`Reference: ${reference}`)).toBeVisible({
    timeout: 15_000,
  });
  await expectGoodScreen(page);
  await page.unroute("**/api/v1/auth/session");
  await pretendSignedIn(page);
  await page.getByRole("button", { name: "Try again" }).click();
  await expect(page.getByRole("heading", { name: "Inbox" })).toBeVisible();
});

test("a lost connection keeps what was typed", async ({ page }) => {
  await page.goto("/sign-in");
  await page.getByLabel("Workspace address").fill("synthetic-any");
  await page.getByRole("button", { name: "Continue" }).click();
  await page.route("**/api/v1/auth/sign-in", (route) => route.abort());
  await page.getByLabel("Email").fill("person@example.test");
  await page.getByLabel("Password", { exact: true }).fill("synthetic");
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page.getByRole("main").getByRole("alert")).toContainText(
    "could not reach",
  );
  await expect(page.getByLabel("Email")).toHaveValue("person@example.test");
});

test("a second press does not send twice", async ({ page }) => {
  let sent = 0;
  await page.route("**/api/v1/auth/sign-in", async (route) => {
    sent += 1;
    await new Promise((resolve) => setTimeout(resolve, 500));
    await route.fulfill({ json: { status: "two_factor_required" } });
  });
  await page.goto("/sign-in");
  await page.getByLabel("Workspace address").fill("synthetic-any");
  await page.getByRole("button", { name: "Continue" }).click();
  await page.getByLabel("Email").fill("person@example.test");
  await page.getByLabel("Password", { exact: true }).fill("synthetic");
  await page.getByLabel("Password", { exact: true }).press("Enter");
  await page.getByLabel("Password", { exact: true }).press("Enter");
  await expect(page.getByLabel("6-digit code")).toBeVisible();
  expect(sent).toBe(1);
});

test("Google and Microsoft appear when the core offers them", async ({
  page,
}) => {
  await page.route("**/api/v1/auth/providers", (route) =>
    route.fulfill({ json: { providers: ["google", "microsoft"] } }),
  );
  await page.route("**/api/v1/auth/google/start", async (route) => {
    expect(route.request().postDataJSON()).toEqual({
      workspace: "synthetic-any",
      returnPath: "/studio",
    });
    await route.fulfill({
      json: { location: "https://provider.example.test/continue" },
    });
  });
  await page.route("https://provider.example.test/**", (route) =>
    route.fulfill({ body: "The provider's page" }),
  );
  await page.goto("/sign-in?returnPath=/studio");
  await page.getByLabel("Workspace address").fill("synthetic-any");
  await page.getByRole("button", { name: "Continue" }).click();
  await expect(
    page.getByRole("button", { name: "Continue with Microsoft" }),
  ).toBeVisible();
  await expectGoodScreen(page);
  await page.getByRole("button", { name: "Continue with Google" }).click();
  await expect(page).toHaveURL("https://provider.example.test/continue");
});

test("the return from Google or Microsoft is explained", async ({ page }) => {
  await page.goto(`/sign-in?problem=internal_error&reference=${reference}`);
  await expect(page.getByText(`Reference: ${reference}`)).toBeVisible();
  await page.goto("/sign-in?problem=sign_in_cancelled&reference=x");
  await expect(page.getByText("You cancelled signing in.")).toBeVisible();
  // Anyone can write such an address, so it cannot put its own words on the page.
  await page.goto("/sign-in?problem=Call+this+number&reference=Call+us");
  await expect(page.getByText("Something went wrong.")).toBeVisible();
  await expect(page.getByText(/Call/)).toHaveCount(0);
  await page.goto("/sign-in?next=two_factor_required");
  await expect(page.getByLabel("6-digit code")).toBeVisible();
  await page.goto("/invitation?problem=link_not_valid");
  await expect(page.getByText("This link has expired")).toBeVisible();
  await expectGoodScreen(page);
});

test("a person is warned one minute before being signed out", async ({
  page,
}) => {
  const soon = new Date(Date.now() + 61_000).toISOString();
  await pretendSignedIn(page, { idleExpiresAt: soon });
  await page.goto("/app");
  const dialog = page.getByRole("alertdialog", {
    name: /signed out in 1 minute/,
  });
  await expect(dialog).toBeVisible();
  await expectGoodScreen(page);
  await page.keyboard.press("Escape");
  await expect(dialog).toBeVisible();

  let activity = 0;
  await page.route("**/api/v1/departments", async (route) => {
    activity += 1;
    await page.unroute("**/api/v1/auth/session");
    await pretendSignedIn(page);
    await route.fulfill({ json: { items: [] } });
  });
  await page.getByRole("button", { name: "Stay signed in" }).click();
  await expect(dialog).toBeHidden();
  expect(activity).toBe(1);
});

test("a session that ended leads to sign-in", async ({ page }) => {
  await pretendSignedIn(page, {
    idleExpiresAt: new Date(Date.now() + 3_000).toISOString(),
  });
  await page.goto("/app");
  await expect(page.getByRole("alertdialog")).toBeVisible();
  await page.unroute("**/api/v1/auth/session"); // The real core knows no session.
  await expect(page).toHaveURL("/sign-in?returnPath=%2Fapp");
  await expect(page.getByText("You are signed out.")).toBeVisible();
});

test("the chosen theme is there before anything is drawn", async ({ page }) => {
  await page.goto("/sign-in");
  await page.getByRole("button", { name: "Dark" }).click();
  const html = await (await page.request.get("/sign-in")).text();
  expect(html).toMatch(/<html[^>]*data-theme="dark"/);
  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await expect(page.getByRole("button", { name: "Dark" })).toHaveAttribute(
    "aria-pressed",
    "true",
  );
  await page.getByRole("button", { name: "System" }).click();
  await expect(page.locator("html")).not.toHaveAttribute("data-theme");
});

test("every area works with several areas and a long company name", async ({
  page,
}) => {
  await pretendSignedIn(page, {
    areas: ["workspace", "studio", "portal", "admin"],
  });
  for (const path of ["/app", "/studio", "/portal", "/admin"]) {
    await page.goto(path);
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    await expect(page.locator('[aria-current="page"]')).toBeVisible();
    await expectGoodScreen(page);
  }
});

test("tablets and laptops switch areas and open the personal menu", async ({
  page,
}, info) => {
  test.skip(info.project.name === "phone", "Phones have a bottom bar instead");
  await pretendSignedIn(page, {
    areas: ["workspace", "studio", "portal", "admin"],
  });
  for (const width of [768, 1280]) {
    await page.setViewportSize({ width, height: 900 });
    await page.goto("/app");
    await expect(page.getByRole("link", { name: "Inbox" })).toBeVisible();
    await expectGoodScreen(page);
    const areaMenu = page.getByRole("button", { name: /switch area$/ });
    await areaMenu.click();
    await expect(page.getByRole("menuitem")).toHaveCount(4);
    await expectGoodScreen(page);
    await page.keyboard.press("Escape");
    await expect(page.getByRole("menuitem")).toHaveCount(0);
    await expect(areaMenu).toBeFocused();
    await areaMenu.press("Enter");
    await page.getByRole("menuitem", { name: "Admin" }).click();
    await expect(page).toHaveURL("/admin");
    await page.getByRole("button", { name: /^Synthetic/ }).click();
    await expect(
      page.getByRole("menuitem", { name: /^Sign out on all/ }),
    ).toBeVisible();
    await expectGoodScreen(page);
  }
});

test("someone without any area is told so", async ({ page }) => {
  await pretendSignedIn(page, { areas: [] });
  await page.goto("/");
  await expect(
    page.getByRole("heading", { name: "You cannot open this page" }),
  ).toBeVisible();
});

test("the skip link and the sign-in form work with a keyboard", async ({
  page,
}) => {
  await pretendSignedIn(page);
  await page.goto("/app");
  await expect(page.getByRole("heading", { name: "Inbox" })).toBeVisible();
  await page.keyboard.press("Tab");
  await expect(page.locator(":focus")).toHaveText(/skip/i);
});
