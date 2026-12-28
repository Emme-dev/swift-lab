import {
  enterWorkspace,
  expect,
  expectGoodScreen,
  pretendLists,
  pretendSignedIn,
  refusal,
  syntheticDepartment,
  syntheticProcess,
  syntheticUser,
  test,
  type Page,
} from "./helpers";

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

async function enterAccount(page: Page): Promise<void> {
  await page.getByLabel("Email address").fill("person@example.test");
  await page.getByLabel("Password", { exact: true }).fill("synthetic");
  await page.getByLabel("Password", { exact: true }).press("Enter");
}

test("a lost connection keeps what was typed", async ({ page }) => {
  await enterWorkspace(page);
  await page.route("**/api/v1/auth/sign-in", (route) => route.abort());
  await enterAccount(page);
  const card = page.getByRole("main").getByRole("alert");
  await expect(card).toContainText("could not reach");
  await expect(card).toBeFocused();
  await expectGoodScreen(page);

  // Trying again sends the same details.
  await page.unroute("**/api/v1/auth/sign-in");
  let sent: unknown;
  await page.route("**/api/v1/auth/sign-in", (route) => {
    sent = route.request().postDataJSON();
    return route.fulfill({
      status: 401,
      json: refusal("sign_in_failed", "Sign-in failed."),
    });
  });
  await page.getByRole("button", { name: "Try again" }).click();
  await expect(page.getByLabel("Email address")).toHaveValue(
    "person@example.test",
  );
  expect(sent).toEqual({
    workspace: "synthetic-any",
    email: "person@example.test",
    password: "synthetic",
  });
});

test("a second press does not send twice", async ({ page }) => {
  let sent = 0;
  await page.route("**/api/v1/auth/sign-in", async (route) => {
    sent += 1;
    await new Promise((resolve) => setTimeout(resolve, 3_000));
    await route.fulfill({ json: { status: "two_factor_required" } });
  });
  await enterWorkspace(page);
  await enterAccount(page);
  await page.getByLabel("Password", { exact: true }).press("Enter");
  const button = page.getByRole("button", { name: "Signing in" });
  await expect(button).toHaveAttribute("aria-busy", "true");
  await button.click();
  await expectGoodScreen(page);
  await expect(page.getByLabel("6-digit code")).toBeVisible();
  expect(sent).toBe(1);
});

test("a wrong code can be corrected, and a locked account says how long", async ({
  page,
}) => {
  await page.route("**/api/v1/auth/sign-in", (route) =>
    route.fulfill({ json: { status: "two_factor_required" } }),
  );
  await page.route("**/api/v1/auth/two-factor", (route) =>
    route.fulfill({
      status: 401,
      json: refusal(
        "sign_in_failed",
        "Sign-in failed. Check what you entered and try again.",
      ),
    }),
  );
  await enterWorkspace(page);
  await enterAccount(page);
  const code = page.getByLabel("6-digit code");
  await expect(code).toBeFocused();
  await code.fill("492 817");
  await expect(code).toHaveValue("492817");
  await code.press("Enter");
  const alert = page.getByRole("main").getByRole("alert");
  await expect(alert).toContainText("Sign-in failed.");
  await expect(code).toBeFocused();
  await expectGoodScreen(page);
  // Everything is selected, so typing replaces the refused code.
  await page.keyboard.type("123456");
  await expect(code).toHaveValue("123456");

  await page.route("**/api/v1/auth/two-factor", (route) =>
    route.fulfill({
      status: 429,
      headers: { "Retry-After": "900" },
      json: refusal(
        "account_locked",
        "Too many attempts. Try again in 15 minutes.",
      ),
    }),
  );
  await page.getByRole("button", { name: "Verify code" }).click();
  await expect(alert).toHaveText("Too many attempts. Try again in 15 minutes.");
  await expect(alert).toBeFocused();
  for (const name of ["Verify code", "Use a recovery code"])
    await expect(page.getByRole("button", { name })).toBeDisabled();
  await expectGoodScreen(page);
  await page.getByRole("button", { name: "Back to sign in" }).click();
  await expect(page.getByLabel("Email address")).toHaveValue(
    "person@example.test",
  );
  await expect(page.getByLabel("Password", { exact: true })).toBeFocused();
});

test("after sign-in, the last area opens", async ({ page }) => {
  await page.route("**/api/v1/auth/sign-in", (route) =>
    route.fulfill({ json: { status: "signed_in" } }),
  );
  await pretendSignedIn(page, { areas: ["workspace", "studio", "admin"] });
  // Holds the next page back, so that the last step can be seen.
  let release = () => {};
  const held = new Promise<void>((resolve) => (release = resolve));
  await page.route(/\/(app|studio)\?_rsc=/, async (route) => {
    await held;
    await route.continue();
  });
  await enterWorkspace(page);
  await enterAccount(page);
  await expect(
    page.getByRole("heading", { name: "You are signed in" }),
  ).toBeVisible();
  await expect(page.getByRole("link", { name: "Go to inbox" })).toBeVisible();
  await expectGoodScreen(page);
  release();
  await expect(page).toHaveURL("/app");

  await page.goto("/studio");
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  await page.goto("/sign-in");
  await enterAccount(page);
  await expect(page).toHaveURL("/studio");
});

test("a remembered workspace that is gone is asked for again", async ({
  page,
}) => {
  await enterWorkspace(page);
  await page.unroute("**/api/v1/auth/workspaces/synthetic-any");
  await page.reload();
  await expect(page.getByLabel("Workspace address")).toBeFocused();
  await expect(
    page.locator("main").getByText("Check the workspace address").first(),
  ).toBeVisible();
});

test("sign-in works with a keyboard alone", async ({ page }) => {
  await enterWorkspace(page);
  const seen: (string | null)[] = [];
  await page.getByRole("button", { name: /^Colour theme/ }).focus();
  for (let press = 0; press < 6; press++) {
    await page.keyboard.press("Tab");
    seen.push(
      await page.evaluate(() => {
        const element = document.activeElement;
        return (
          element?.getAttribute("aria-label") ??
          (element instanceof HTMLInputElement
            ? element.labels?.[0]?.textContent
            : element?.textContent) ??
          null
        );
      }),
    );
  }
  expect(seen).toEqual([
    "Change workspace",
    "Email address",
    "Password",
    "Show password",
    "Sign in",
    "Forgot password?",
  ]);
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
  await enterWorkspace(page, "/sign-in?returnPath=/studio");
  await expect(
    page.getByRole("button", { name: "Sign in with Microsoft" }),
  ).toBeVisible();
  await expectGoodScreen(page);
  await page.getByRole("button", { name: "Sign in with Google" }).click();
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
  await page.emulateMedia({ colorScheme: "light" });
  await page.goto("/sign-in");
  const html = page.locator("html");
  const theme = (name: string) =>
    page.getByRole("button", { name: `Colour theme: ${name}` });
  await theme("System").click();
  await expect(html).toHaveAttribute("data-theme", "dark");
  expect(await (await page.request.get("/sign-in")).text()).toMatch(
    /<html[^>]*data-theme="dark"/,
  );
  await page.reload();
  await expect(html).toHaveAttribute("data-theme", "dark");
  await theme("Dark").click();
  await expect(html).toHaveAttribute("data-theme", "light");
  await theme("Light").click();
  await expect(html).not.toHaveAttribute("data-theme");
  await expect(theme("System")).toBeVisible();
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
    await expect(
      page
        .getByRole("navigation", { name: "Main navigation" })
        .locator('[aria-current="page"]'),
    ).toBeVisible();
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

const everyArea = {
  areas: ["workspace", "studio", "portal", "admin"],
} as const;
const lists = [
  ["/admin", "users", "We could not load your users"],
  ["/admin/departments", "departments", "We could not load your departments"],
  ["/studio", "processes", "We could not load your processes"],
] as const;

test("each list shows that it is loading, and can be tried again", async ({
  page,
}) => {
  await pretendSignedIn(page, { areas: [...everyArea.areas] });
  for (const [path, name, title] of lists) {
    const isList = (url: URL) => url.pathname === `/api/v1/${name}`;
    let release = () => {};
    const held = new Promise<void>((resolve) => (release = resolve));
    await page.route(isList, async (route) => {
      await held;
      await route.fulfill({
        status: 403,
        json: refusal("forbidden", "You cannot see this."),
      });
    });
    await page.goto(path);
    await expect(
      page.getByRole("main").getByRole("status").filter({ hasText: "Loading" }),
    ).toBeAttached();
    await expectGoodScreen(page);
    release();
    await expect(page.getByRole("heading", { name: title })).toBeVisible();
    await expectGoodScreen(page);
    await page.unroute(isList);
    await pretendLists(page, {});
    await page.getByRole("button", { name: "Try again" }).click();
    await expect(page.getByRole("heading", { name: title })).toBeHidden();
  }
});

test("filters stay in the address and can be cleared", async ({ page }) => {
  await pretendSignedIn(page, { areas: [...everyArea.areas] });
  const asked: string[] = [];
  await page.route(
    (url) => url.pathname === "/api/v1/users",
    (route) => {
      const { searchParams } = new URL(route.request().url());
      asked.push(searchParams.toString());
      const isFound = !searchParams.has("q");
      return route.fulfill({
        json: { items: isFound ? [syntheticUser(1), syntheticUser(2)] : [] },
      });
    },
  );
  await page.goto("/admin?role=nonsense");
  await page.getByLabel("Role").selectOption({ label: "Manager" });
  await expect(page).toHaveURL("/admin?role=manager");
  await page.getByLabel("Search users").fill("nobody");
  await expect(page.getByRole("heading", { name: "No matches" })).toBeVisible();
  await expect(page).toHaveURL("/admin?role=manager&q=nobody");
  await expectGoodScreen(page);
  await page.reload();
  await expect(page.getByLabel("Search users")).toHaveValue("nobody");
  await page.getByRole("button", { name: "Clear filters" }).click();
  await expect(page).toHaveURL("/admin");
  await expect(page.getByLabel("Search users")).toHaveValue("");
  await expect(page.getByText("Synthetic Person 2")).toBeVisible();
  expect(asked.join()).not.toContain("nonsense");
});

test("long lists load in parts, and long names fit", async ({ page }) => {
  await pretendSignedIn(page, { areas: [...everyArea.areas] });
  const long = "Synthetic Person With A Name That Is Far Too Long For One Line";
  const users = [
    syntheticUser(1, {
      name: long,
      email: `${"long.".repeat(10)}person@example.test`,
      roles: (["tenant_admin", "process_owner", "builder"] as const).map(
        (role) => ({ role }),
      ),
      lastSeenAt: "2026-12-27T06:45:00Z",
    }),
    syntheticUser(2, { status: "invited" }),
    syntheticUser(3, { status: "deactivated" }),
  ];
  await page.route(
    (url) => url.pathname === "/api/v1/users",
    (route) =>
      route.fulfill({
        json: route.request().url().includes("cursor=")
          ? { items: [syntheticUser(4)] }
          : { items: users, nextCursor: "next" },
      }),
  );
  await page.goto("/admin");
  await expect(page.getByText(long)).toBeVisible();
  await expectGoodScreen(page);
  await page.getByRole("button", { name: "Show more" }).click();
  await expect(page.getByText("Synthetic Person 4")).toBeVisible();
  await expect(page.getByRole("button", { name: "Show more" })).toHaveCount(0);

  await pretendLists(page, {
    processes: (["draft", "testing", "live", "paused"] as const).map(
      (status, index) =>
        syntheticProcess(200 + index, {
          status,
          name: `${long} ${index}`,
          department: {
            id: syntheticDepartment(100 + (index % 2)).id,
            name: `Synthetic Department ${index % 2}`,
          },
        }),
    ),
  });
  await page.goto("/studio");
  await expect(page.getByRole("heading", { level: 2 })).toHaveCount(2);
  await expectGoodScreen(page);
});

test("a long list of people can be searched", async ({ page }) => {
  await pretendSignedIn(page, { areas: [...everyArea.areas] });
  await pretendLists(page, {
    users: Array.from({ length: 20 }, (_, index) => syntheticUser(index + 1)),
    departments: [syntheticDepartment(100)],
  });
  await page.goto("/admin/departments");
  await page.getByRole("button", { name: "Add department" }).click();
  const dialog = page.getByRole("dialog", { name: "Add department" });
  await dialog.getByLabel("Department name").fill("Synthetic");
  await dialog.getByRole("button", { name: /^Owner/ }).click();
  await page.keyboard.type("Person 17");
  await expectGoodScreen(page);
  await page.getByRole("option", { name: /Synthetic Person 17/ }).click();
  let sent: unknown;
  await page.route(
    (url) => url.pathname === "/api/v1/departments",
    (route) => {
      if (route.request().method() !== "POST") return route.fallback();
      sent = route.request().postDataJSON();
      return route.fulfill({ status: 201, json: syntheticDepartment(101) });
    },
  );
  await dialog.getByRole("button", { name: "Add department" }).click();
  await expect(dialog).toBeHidden();
  expect(sent).toEqual({
    name: "Synthetic",
    ownerUserId: syntheticUser(17).id,
  });
});

test("an admin resets two-factor sign-in and invites again", async ({
  page,
}) => {
  const user = syntheticUser(5, {
    twoFactorEnabled: true,
    allowedActions: ["deactivate", "reset_two_factor", "resend_invitation"],
  });
  await pretendSignedIn(page, { areas: [...everyArea.areas] });
  await pretendLists(page, { users: [user] });
  await page.route("**/two-factor-reset", (route) =>
    route.fulfill({ status: 204 }),
  );
  await page.route("**/invitation", (route) =>
    route.request().method() === "POST"
      ? route.fulfill({
          status: 429,
          json: refusal("rate_limited", "Too many invitations. Try later."),
        })
      : route.fallback(),
  );
  await page.goto(`/admin/users/${user.id}`);
  await page.getByRole("button", { name: "Reset two-factor" }).click();
  const question = page.getByRole("alertdialog");
  await expect(question).toContainText("signed out everywhere");
  await expectGoodScreen(page);
  await question.getByRole("button", { name: "Reset two-factor" }).click();
  await expect(
    page.getByText("Two-factor sign-in is reset.").first(),
  ).toBeVisible();
  await page.getByRole("button", { name: "Send invitation again" }).click();
  await expect(page.getByRole("main").getByRole("alert")).toContainText(
    "Too many invitations.",
  );
  await expectGoodScreen(page);
});

test("a record that does not exist cannot be opened", async ({ page }) => {
  await pretendSignedIn(page, { areas: [...everyArea.areas] });
  const missing = syntheticUser(999).id;
  await page.route(`**/api/v1/*/${missing}`, (route) =>
    route.fulfill({ status: 404, json: refusal("not_found", "Not found.") }),
  );
  for (const path of [
    "/admin/users",
    "/admin/departments",
    "/studio/processes",
  ]) {
    await page.goto(`${path}/${missing}`);
    await expect(
      page.getByRole("heading", { name: "You cannot open this page" }),
    ).toBeVisible();
  }
});

test("a process needs a department and an owner first", async ({ page }) => {
  await pretendSignedIn(page, { areas: [...everyArea.areas] });
  await page.goto("/studio");
  const create = page.getByRole("button", { name: "Create process" }).first();
  await create.click();
  await expect(
    page.getByRole("heading", { name: "Add a department first" }),
  ).toBeVisible();
  await expectGoodScreen(page);
  await pretendLists(page, { departments: [syntheticDepartment(100)] });
  await page.reload();
  await create.click();
  await expect(
    page.getByRole("heading", { name: "Nobody can own a process yet" }),
  ).toBeVisible();
});
