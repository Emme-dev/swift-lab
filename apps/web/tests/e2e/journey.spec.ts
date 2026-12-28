import {
  expect,
  test,
  type Page,
  emailedLink,
  expectGoodScreen,
  oneTimeCode,
  password,
  people,
} from "./helpers";

test.describe.configure({ mode: "serial" });

let adminSecret = "";
let recoveryCode = "";

async function enterAccount(page: Page, email: string): Promise<void> {
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Password", { exact: true }).fill(password);
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
}

async function openMenu(page: Page, isPhone: boolean): Promise<void> {
  await page
    .getByRole("button", { name: isPhone ? "More" : /^Synthetic/ })
    .last()
    .click();
}

test("the first admin accepts the invitation and sets up two-factor sign-in", async ({
  page,
}, info) => {
  const { company, admin } = people(info);
  await page.goto(await emailedLink(admin, "invitation"));
  await expect(
    page.getByRole("heading", { name: `Join ${company}` }),
  ).toBeVisible();
  await expectGoodScreen(page);

  // Mistakes are listed at the top, and each leads to its field.
  await page.getByLabel("Password", { exact: true }).fill("too short");
  await page.getByRole("button", { name: "Join" }).click();
  const summary = page
    .getByRole("main")
    .getByRole("alert")
    .filter({ hasText: "Check these" });
  await expect(summary).toBeFocused();
  await expectGoodScreen(page);
  await summary.getByRole("link", { name: "Enter your name." }).click();
  await expect(page.getByLabel("Your name")).toBeFocused();

  await page.getByLabel("Your name").fill("Synthetic Admin");
  await page.getByLabel("Password", { exact: true }).fill(password);
  await page.getByRole("button", { name: "Join" }).click();

  await expect(
    page.getByRole("heading", { name: "Set up two-factor sign-in" }),
  ).toBeVisible();
  await expect(
    page.getByRole("img", { name: /QR code/ }).locator("path"),
  ).toHaveAttribute("d", /^M4 4h1/);
  await expectGoodScreen(page);
  adminSecret = (
    (await page.locator("code, .astryx-text").allInnerTexts()).find((text) =>
      /^([A-Z2-7]{4} ?)+$/.test(text),
    ) ?? ""
  ).replaceAll(" ", "");
  expect(adminSecret).toHaveLength(32);

  await page.getByLabel("6-digit code").fill("12");
  await page.getByRole("button", { name: "Turn on" }).click();
  await expect(page.getByRole("main").getByRole("alert")).toContainText(
    "Enter the 6 digits",
  );
  await page.getByLabel("6-digit code").fill(await oneTimeCode(adminSecret));
  await page.getByRole("button", { name: "Turn on" }).click();

  const codes = page.getByRole("list", { name: "Recovery codes" });
  await expect(codes.locator("> *")).toHaveCount(10);
  recoveryCode = await codes.locator("> *").first().innerText();
  await expectGoodScreen(page);
  await page.getByRole("button", { name: "Continue" }).click();
  await expect(
    page.locator("main").getByText("Save the codes first").first(),
  ).toBeVisible();
  await page.getByLabel("I have saved these codes").check();
  await page.getByRole("button", { name: "Continue" }).click();

  await expect(page).toHaveURL("/app");
  await expect(page.getByRole("heading", { name: "Inbox" })).toBeVisible();
  await expectGoodScreen(page);
});

test("a used invitation is refused", async ({ page }, info) => {
  await page.goto(await emailedLink(people(info).admin, "invitation"));
  await expect(
    page.getByRole("heading", { name: "This invitation cannot be used" }),
  ).toBeVisible();
  await expectGoodScreen(page);
});

test("the admin signs in, invites a colleague, and signs out", async ({
  page,
}, info) => {
  const { workspace, admin, colleague } = people(info);
  const isPhone = info.project.name === "phone";
  await page.goto("/admin");
  await expect(page).toHaveURL("/sign-in?returnPath=%2Fadmin");
  await expectGoodScreen(page);
  await page.getByLabel("Workspace address").fill(workspace);
  await page.getByRole("button", { name: "Continue" }).click();
  await expectGoodScreen(page);

  await enterAccount(page, admin);
  await expect(
    page.getByRole("heading", { name: "Enter your code" }),
  ).toBeVisible();
  await expectGoodScreen(page);
  await page.getByRole("button", { name: "I do not have my phone" }).click();
  await expectGoodScreen(page);
  await page.getByLabel("Recovery code").fill(recoveryCode);
  await page.getByRole("button", { name: "Use recovery code" }).click();

  await expect(page).toHaveURL("/admin");
  await expect(
    page.getByRole("heading", { name: "Users and roles" }),
  ).toBeVisible();

  // No token may be readable by scripts.
  const readable = await page.evaluate(() => ({
    cookies: document.cookie.split("; ").map((one) => one.split("=")[0]),
    stored: [...Object.keys(localStorage), ...Object.keys(sessionStorage)],
  }));
  expect(readable.stored).toEqual([]);
  expect(readable.cookies.sort()).toEqual([
    "swift-lab-area",
    "swift-lab-workspace",
  ]);

  const invited = await page.evaluate(
    async (email) =>
      (
        await fetch("/api/v1/users", {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
            "Idempotency-Key": crypto.randomUUID(),
          },
          body: JSON.stringify({
            name: "Synthetic Colleague",
            email,
            kind: "staff",
            roles: [{ role: "staff" }],
          }),
        })
      ).status,
    colleague,
  );
  expect(invited).toBe(201);

  // An access token lasts 10 minutes. The app renews it without the person noticing.
  const access = (await page.context().cookies()).find(({ name }) =>
    name.endsWith("sl_access"),
  );
  expect(access).toMatchObject({ httpOnly: true, secure: true });
  await page.context().clearCookies({ name: access?.name });
  await page.goto("/");
  await expect(page).toHaveURL("/admin"); // The last area on this device.

  if (!isPhone) {
    await page.getByRole("button", { name: /switch area$/ }).click();
    await page.getByRole("menuitem", { name: "Workspace" }).click();
  } else {
    await openMenu(page, true);
    await expectGoodScreen(page);
    await page.getByRole("button", { name: "Workspace" }).click();
  }
  await expect(page).toHaveURL("/app");

  await openMenu(page, isPhone);
  await page
    .getByRole(isPhone ? "button" : "menuitem", { name: /^Sign out(?! on)/ })
    .click();
  await expect(page).toHaveURL("/sign-in");
  await page.goBack();
  await expect(page).toHaveURL(/sign-in/);
});

test("a colleague without the role cannot open the admin area", async ({
  page,
}, info) => {
  await page.goto(await emailedLink(people(info).colleague, "invitation"));
  await page.getByLabel("Your name").fill("Synthetic Colleague");
  await page.getByLabel("Password", { exact: true }).fill(password);
  await page.getByRole("button", { name: "Join" }).click();
  await expect(page).toHaveURL("/app"); // No two-factor sign-in for staff.
  await expect(page.getByRole("link", { name: /^Users/ })).toHaveCount(0);

  await page.goto("/admin");
  await expect(
    page.getByRole("heading", { name: "You cannot open this page" }),
  ).toBeVisible();
  await expectGoodScreen(page);
  const status = await page.evaluate(
    async () => (await fetch("/api/v1/users")).status,
  );
  expect(status).toBe(403);
});

test("sign-in never says which part was wrong", async ({ page }, info) => {
  const { workspace, colleague } = people(info);
  const seen = new Set<string>();
  for (const [address, email] of [
    [workspace, colleague],
    [workspace, "nobody@example.test"],
    ["synthetic-unknown", colleague],
  ]) {
    await page.context().clearCookies();
    await page.goto("/sign-in");
    await page.getByLabel("Workspace address").fill(address);
    await page.getByRole("button", { name: "Continue" }).click();
    await page.getByLabel("Email").fill(email);
    await page.getByLabel("Password", { exact: true }).fill("wrong password 1");
    await page.getByRole("button", { name: "Sign in", exact: true }).click();
    seen.add(await page.getByRole("main").getByRole("alert").innerText());
  }
  expect([...seen]).toHaveLength(1);
  expect([...seen][0]).toContain("Sign-in failed.");
  await expectGoodScreen(page);
});

test("a forgotten password can be replaced", async ({ page }, info) => {
  const { workspace, colleague } = people(info);
  await page.goto("/forgot-password");
  await expectGoodScreen(page);
  await page.getByLabel("Workspace address").fill(workspace);
  await page.getByLabel("Email").fill(colleague);
  await page.getByRole("button", { name: "Send link" }).click();
  await expect(
    page.getByRole("heading", { name: "Check your email" }),
  ).toBeVisible();
  await expectGoodScreen(page);

  const link = await emailedLink(colleague, "reset-password");
  await page.goto(link);
  await expectGoodScreen(page);
  await page.getByLabel("New password").fill(`${password} new`);
  await page.getByRole("button", { name: "Change password" }).click();
  await expect(page).toHaveURL("/sign-in?changed=password");
  await expect(page.getByText("Your password is changed.")).toBeVisible();

  await page.goto(link);
  await page.getByLabel("New password").fill(`${password} again`);
  await page.getByRole("button", { name: "Change password" }).click();
  await expect(page.getByRole("main").getByRole("alert")).toContainText(
    "already used",
  );
});
