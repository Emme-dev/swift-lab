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
  await page.getByLabel("Email address").fill(email);
  await page.getByLabel("Password", { exact: true }).fill(password);
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
}

/** The row of a table, or of a list on phones. */
const recordOf = (page: Page, name: string) =>
  page
    .getByRole("main")
    .locator("tr, li")
    .filter({ has: page.getByRole("link", { name, exact: true }) });

const said = (page: Page, text: string) => page.getByText(text).first();

async function signIn(
  page: Page,
  workspace: string,
  email: string,
  secret?: string,
): Promise<void> {
  await page.goto("/sign-in");
  await page.getByLabel("Workspace address").fill(workspace);
  await page.getByRole("button", { name: "Continue" }).click();
  await enterAccount(page, email);
  if (!secret) return;
  await page.getByLabel("6-digit code").fill(await oneTimeCode(secret));
  await page.getByRole("button", { name: "Verify code" }).click();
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
  // The only field of a form says itself what is wrong.
  await expect(
    page.locator("main").getByText("Enter the 6 digits").first(),
  ).toBeVisible();
  await expect(page.getByLabel("6-digit code")).toBeFocused();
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
  const { workspace, company, admin, colleague } = people(info);
  const isPhone = info.project.name === "phone";
  await page.goto("/admin");
  await expect(page).toHaveURL("/sign-in?returnPath=%2Fadmin");
  await expectGoodScreen(page);
  await page.getByLabel("Workspace address").fill(workspace);
  await page.getByRole("button", { name: "Continue" }).click();
  await expect(page.getByText(company)).toBeVisible();
  await expect(page.getByLabel("Email address")).toBeFocused();
  await expectGoodScreen(page);

  await enterAccount(page, admin);
  await expect(
    page.getByRole("heading", { name: "Enter your 6-digit code" }),
  ).toBeVisible();
  await expect(page.getByLabel("6-digit code")).toBeFocused();
  await expectGoodScreen(page);
  await page.getByRole("button", { name: "Use a recovery code" }).click();
  await expect(page.getByLabel("Recovery code")).toBeFocused();
  await expectGoodScreen(page);
  await page.getByLabel("Recovery code").fill(recoveryCode);
  await page.getByRole("button", { name: "Verify code" }).click();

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

  // A new workspace has one user, who is led to inviting others.
  await expect(
    page.getByRole("heading", { name: "You are the only user" }),
  ).toBeVisible();
  await expectGoodScreen(page);
  const open = page.getByRole("button", { name: "Invite user" }).last();
  await open.click();
  const dialog = page.getByRole("dialog", { name: "Invite user" });
  await expect(dialog).toBeVisible();
  await expectGoodScreen(page);
  await page.keyboard.press("Escape");
  await expect(dialog).toBeHidden();
  await expect(open).toBeFocused();

  await open.click();
  await dialog.getByLabel("Email address").fill(admin);
  await dialog.getByRole("button", { name: "Send invitation" }).click();
  const summary = dialog.getByRole("alert").filter({ hasText: "Check these" });
  await expect(summary).toBeFocused();
  await expectGoodScreen(page);
  await summary
    .getByRole("link", { name: "Choose at least one role." })
    .click();
  await dialog.getByRole("checkbox", { name: /^Staff/ }).check();
  await dialog.getByLabel("Name", { exact: true }).fill("Synthetic Colleague");
  await dialog.getByRole("button", { name: "Send invitation" }).click();
  await expect(
    dialog.getByText("This person is already a user.").first(),
  ).toBeVisible();
  await dialog.getByLabel("Email address").fill(colleague);
  await dialog.getByRole("button", { name: "Send invitation" }).click();
  await expect(dialog).toBeHidden();
  await expect(
    page.getByText(`Invitation sent to ${colleague}.`).first(),
  ).toBeVisible();
  await expect(recordOf(page, "Synthetic Colleague")).toContainText("Invited");
  await expectGoodScreen(page);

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

test("the admin manages departments, roles and access", async ({
  page,
}, info) => {
  test.slow(); // Many screens, each checked in both colour modes.
  const { workspace, admin } = people(info);
  const main = page.getByRole("main");
  await signIn(page, workspace, admin, adminSecret);
  await expect(page).toHaveURL("/app");
  await page.goto("/admin");
  await main.getByRole("link", { name: "Departments" }).click();
  await expect(page).toHaveURL("/admin/departments");
  await expect(
    page.getByRole("heading", { name: "No departments yet" }),
  ).toBeVisible();
  await expectGoodScreen(page);

  const add = page.getByRole("dialog", { name: "Add department" });
  for (const name of ["Logistics", "Finance"]) {
    await page.getByRole("button", { name: "Add department" }).first().click();
    await add.getByLabel("Department name").fill(name);
    if (name === "Finance")
      await add
        .getByLabel("Owner")
        .selectOption({ label: `Synthetic Admin (${admin})` });
    await expectGoodScreen(page);
    await add.getByRole("button", { name: "Add department" }).click();
    await expect(add).toBeHidden();
    await expect(said(page, `${name} is added.`)).toBeVisible();
  }
  await expect(recordOf(page, "Finance")).toContainText("Synthetic Admin");
  await expect(recordOf(page, "Logistics")).toContainText("No owner yet");
  await expectGoodScreen(page);

  // Two departments cannot have the same name.
  await recordOf(page, "Finance").getByRole("link").click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Finance");
  await expect(
    main.getByText("This department has no processes yet."),
  ).toBeVisible();
  await main.getByLabel("Department name").fill("Logistics");
  await main.getByRole("button", { name: "Save changes" }).click();
  await expect(
    main.getByText("A department with this name already exists.").first(),
  ).toBeVisible();
  await expectGoodScreen(page);
  await main.getByLabel("Department name").fill("Accounts");
  await main.getByRole("button", { name: "Save changes" }).click();
  await expect(said(page, "Changes saved.")).toBeVisible();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Accounts");

  // A manager sees one department or all of them, and the admin says which.
  await page.goto("/admin?q=colleague");
  await recordOf(page, "Synthetic Colleague").getByRole("link").click();
  await main.getByRole("checkbox", { name: /^Manager/ }).check();
  await main.getByRole("checkbox", { name: /^Process owner/ }).check();
  await main.getByRole("button", { name: "Save changes" }).click();
  await expect(
    main.getByText(/^Choose the person's department above/).first(),
  ).toBeVisible();
  await expectGoodScreen(page);
  await main.getByLabel(/^Department/).selectOption({ label: "Logistics" });
  await expect(
    main.getByRole("radio", { name: "Only Logistics" }),
  ).toBeChecked();
  await main.getByRole("button", { name: "Save changes" }).click();
  await expect(said(page, "Changes saved.")).toBeVisible();
  await page.reload();
  await expect(main.getByLabel(/^Department/)).toHaveValue(/./);
  await expect(
    main.getByRole("radio", { name: "Only Logistics" }),
  ).toBeChecked();
  await expect(
    main.getByRole("checkbox", { name: /^Process owner/ }),
  ).toBeChecked();
  await expectGoodScreen(page);

  await main.getByRole("button", { name: "Deactivate user" }).click();
  const question = page.getByRole("alertdialog");
  await expect(question).toContainText("Deactivate Synthetic Colleague?");
  await expectGoodScreen(page);
  await question.getByRole("button", { name: "Deactivate user" }).click();
  await expect(main.getByText("Deactivated", { exact: true })).toBeVisible();
  await expect(question).toBeHidden();
  await main.getByRole("button", { name: "Reactivate user" }).click();
  await expect(main.getByText("Active", { exact: true })).toBeVisible();

  // A workspace never loses its last admin.
  await page.goto("/admin?role=tenant_admin");
  await recordOf(page, "Synthetic Admin").getByRole("link").click();
  await main.getByRole("button", { name: "Deactivate user" }).click();
  const refusal = page.getByRole("dialog", {
    name: "You cannot deactivate the only tenant admin",
  });
  await expect(refusal).toBeVisible();
  await expectGoodScreen(page);
  await refusal.getByRole("button", { name: "Cancel" }).click();
  await main.getByRole("checkbox", { name: /^Process owner/ }).check();
  await main.getByRole("checkbox", { name: /^Tenant admin/ }).uncheck();
  await main.getByRole("button", { name: "Save changes" }).click();
  await expect(main.getByRole("alert").first()).toContainText(
    "You are the only tenant admin.",
  );
  await expectGoodScreen(page);
  await main.getByRole("checkbox", { name: /^Tenant admin/ }).check();
  await main.getByRole("button", { name: "Save changes" }).click();
  await expect(said(page, "Changes saved.")).toBeVisible();
});

test("a process owner creates a process, and an admin gives it a new owner", async ({
  page,
  browser,
}, info) => {
  test.slow(); // Many screens, each checked in both colour modes.
  const { workspace, admin, colleague } = people(info);
  const main = page.getByRole("main");
  await signIn(page, workspace, colleague);
  await expect(page).toHaveURL("/app");
  await page.goto("/studio");
  await expect(
    page.getByRole("heading", { name: "No processes yet" }),
  ).toBeVisible();
  await expectGoodScreen(page);
  await page.getByRole("button", { name: "Create process" }).first().click();
  const dialog = page.getByRole("dialog", { name: "Create process" });
  await expect(dialog.getByLabel("Owner")).toHaveValue(/./); // The person who creates it.
  await dialog.getByLabel("Record prefix").fill("o1");
  await dialog.getByRole("button", { name: "Create process" }).click();
  await expect(dialog.getByRole("alert").first()).toBeFocused();
  await expectGoodScreen(page);
  await dialog.getByLabel("Process name").fill("Goods receiving");
  await dialog
    .getByLabel("Department", { exact: true })
    .selectOption({ label: "Logistics" });
  await dialog.getByLabel("Record prefix").fill("grn");
  await expect(dialog.getByLabel("Record prefix")).toHaveValue("GRN");
  await dialog.getByRole("button", { name: "Create process" }).click();
  await expect(dialog).toBeHidden();
  await expect(said(page, "Goods receiving is created.")).toBeVisible();
  await expect(page.getByRole("heading", { name: "Logistics" })).toBeVisible();
  await expect(recordOf(page, "Goods receiving")).toContainText("Draft");
  await expectGoodScreen(page);

  // Pressing anywhere on a row opens it, because its link lies over the row. That is why the click is forced.
  await recordOf(page, "Goods receiving")
    .getByText("Draft")
    .click({ force: true });
  await main.getByLabel("Process name").fill("Receiving goods");
  await main.getByRole("button", { name: "Save changes" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(
    "Receiving goods",
  );
  await expectGoodScreen(page);

  // An admin is not allowed into every Studio page, but can still replace an owner who leaves.
  const context = await browser.newContext(info.project.use);
  const other = await context.newPage();
  await signIn(other, workspace, admin, adminSecret);
  await expect(other).toHaveURL("/app");
  await other.goto("/admin/departments");
  await recordOf(other, "Logistics").getByRole("link").click();
  await other
    .getByRole("button", { name: "Change owner of Receiving goods" })
    .click();
  const change = other.getByRole("dialog");
  await change
    .getByLabel("Owner", { exact: true })
    .selectOption({ label: "Synthetic Admin" });
  await expectGoodScreen(other);
  await change.getByRole("button", { name: "Change owner" }).click();
  await expect(
    said(other, "Synthetic Admin now owns Receiving goods."),
  ).toBeVisible();
  await expectGoodScreen(other);
  await context.close();
});

test("an unknown workspace is refused, and a known one is remembered", async ({
  page,
}, info) => {
  const { workspace, company } = people(info);
  await page.goto("/sign-in");
  const address = page.getByLabel("Workspace address");
  await address.fill("synthetic-unknown");
  await address.press("Enter");
  await expect(
    page.locator("main").getByText("Check the workspace address").first(),
  ).toBeVisible();
  await expect(address).toBeFocused();
  await expectGoodScreen(page);

  await address.fill(` ${workspace.toUpperCase()} `);
  await address.press("Enter");
  await expect(page.getByText(company)).toBeVisible();
  await page.reload();
  await expect(page.getByText(company)).toBeVisible();
  await page.getByRole("button", { name: "Change workspace" }).click();
  await expect(address).toBeFocused();
});

test("a wrong password and an unknown email look the same", async ({
  page,
}, info) => {
  const { workspace, colleague } = people(info);
  await page.goto("/sign-in");
  await page.getByLabel("Workspace address").fill(workspace);
  await page.getByRole("button", { name: "Continue" }).click();
  const seen = new Set<string>();
  const password = page.getByLabel("Password", { exact: true });
  for (const email of [colleague, "nobody@example.test"]) {
    await page.getByLabel("Email address").fill(email);
    await password.fill("wrong password 1");
    await password.press("Enter");
    // The email stays, and only the password has to be typed again.
    await expect(password).toHaveValue("");
    await expect(password).toBeFocused();
    await expect(page.getByLabel("Email address")).toHaveValue(email);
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
  await page.getByLabel("Email address").fill(colleague);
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
