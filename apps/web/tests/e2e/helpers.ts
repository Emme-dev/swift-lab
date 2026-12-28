import { createHmac } from "node:crypto";
import AxeBuilder from "@axe-core/playwright";
import {
  test as base,
  expect,
  type Page,
  type TestInfo,
} from "@playwright/test";
import type { components } from "../../src/generated/contracts/api";

export { expect, type Page };

/** Every test also fails when our own page breaks its content security policy. */
export const test = base.extend({
  page: async ({ page }, runTest) => {
    const broken: string[] = [];
    page.on("console", (message) => {
      if (message.text().includes("Content Security Policy"))
        broken.push(message.text());
    });
    await runTest(page);
    expect(broken).toEqual([]);
  },
});

export const password = "synthetic password 1";

/** Everything here is made up. Each screen size has its own workspace. */
export function people(info: TestInfo) {
  const size = info.project.name;
  return {
    workspace: `synthetic-${size}`,
    company: `SYNTHETIC Foods ${size}`,
    admin: `admin@${size}.example.test`,
    colleague: `colleague@${size}.example.test`,
  };
}

/** The newest link of one kind that was emailed to a person. */
export async function emailedLink(
  email: string,
  page: "invitation" | "reset-password",
): Promise<string> {
  const mailbox = `${process.env.MAILPIT_URL}/api/v1`;
  const link = new RegExp(`http://localhost:3000(/${page}#[\\w.-]+)`);
  let found: string | undefined;
  await expect
    .poll(async () => {
      const query = encodeURIComponent(`to:${email}`);
      const list = (await (
        await fetch(`${mailbox}/search?query=${query}`)
      ).json()) as { messages: { ID: string }[] };
      for (const { ID } of list.messages) {
        const message = (await (
          await fetch(`${mailbox}/message/${ID}`)
        ).json()) as { Text: string };
        found = link.exec(message.Text)?.[1];
        if (found) return true;
      }
      return false;
    })
    .toBe(true);
  return found ?? "";
}

const STEP = 30_000;
const usedSteps = new Map<string, number>();

/** Makes a one-time code as an authenticator app does. Each code works once, so it waits for a new one. */
export async function oneTimeCode(secret: string): Promise<string> {
  while (usedSteps.get(secret) === Math.floor(Date.now() / STEP))
    await new Promise((resolve) => setTimeout(resolve, 500));
  const step = Math.floor(Date.now() / STEP);
  usedSteps.set(secret, step);

  const bits = Array.from(secret)
    .map((letter) =>
      "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"
        .indexOf(letter)
        .toString(2)
        .padStart(5, "0"),
    )
    .join("");
  const key = Buffer.from(
    (bits.match(/.{8}/g) ?? []).map((byte) => parseInt(byte, 2)),
  );
  const counter = Buffer.alloc(8);
  counter.writeBigUInt64BE(BigInt(step));
  const mac = createHmac("sha1", key).update(counter).digest();
  const value = mac.readUInt32BE(mac[19] & 15) & 0x7fffffff;
  return String(value % 1_000_000).padStart(6, "0");
}

/** Checks a finished screen in both colour modes, and that it does not scroll sideways. */
export async function expectGoodScreen(page: Page): Promise<void> {
  for (const [mode, background] of [
    ["light", "rgb(245, 245, 238)"],
    ["dark", "rgb(10, 31, 24)"],
  ] as const) {
    // The device decides, because the theme is "System" unless a test changes it.
    await page.emulateMedia({ colorScheme: mode });
    await expect(page.locator("body")).toHaveCSS(
      "background-color",
      background,
    );
    // Colours may still be changing, and axe would measure one in between.
    await page.evaluate(() =>
      Promise.all(
        document
          .getAnimations()
          .filter((one) => one.effect?.getTiming().iterations !== Infinity)
          .map((one) => one.finished.catch(() => undefined)),
      ),
    );
    const { violations } = await new AxeBuilder({ page })
      .withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "best-practice"])
      .analyze();
    expect(
      violations.map(({ id, nodes }) => ({
        id,
        mode,
        where: nodes.map(({ html, failureSummary }) => [html, failureSummary]),
      })),
    ).toEqual([]);
  }
  await page.emulateMedia({ colorScheme: null });

  const hidden = await page.evaluate(
    () =>
      document.documentElement.scrollWidth -
      document.documentElement.clientWidth,
  );
  expect(hidden, "the page scrolls sideways").toBeLessThanOrEqual(0);
}

type Schemas = components["schemas"];
type Session = Schemas["Session"];

/** Answers for a person who does not exist, to show states that are hard to reach. */
export async function pretendSignedIn(
  page: Page,
  change: Partial<Session> = {},
): Promise<void> {
  const inAnHour = new Date(Date.now() + 60 * 60_000).toISOString();
  const session: Session = {
    user: {
      id: "00000000-0000-4000-8000-000000000001",
      name: "Synthetic Person",
      email: "person@example.test",
      kind: "staff",
      timeZone: "Africa/Lagos",
    },
    tenant: {
      id: "00000000-0000-4000-8000-000000000002",
      name: "SYNTHETIC Company With A Very Long Name For A Narrow Screen Ltd",
    },
    roles: [],
    areas: ["workspace"],
    idleExpiresAt: inAnHour,
    expiresAt: new Date(Date.now() + 2 * 60 * 60_000).toISOString(),
    ...change,
  };
  await page.route("**/api/v1/auth/session", (route) =>
    route.fulfill({ json: session }),
  );
  // The lists are empty unless a test fills them.
  await pretendLists(page, {});
}

const id = (number: number) =>
  `00000000-0000-4000-8000-${String(number).padStart(12, "0")}`;

export const syntheticUser = (
  number: number,
  change: Partial<Schemas["User"]> = {},
): Schemas["User"] => ({
  id: id(number),
  name: `Synthetic Person ${number}`,
  email: `person${number}@example.test`,
  kind: "staff",
  status: "active",
  twoFactorEnabled: false,
  roles: [{ role: "staff" }],
  allowedActions: ["deactivate"],
  ...change,
});

export const syntheticDepartment = (
  number: number,
  change: Partial<Schemas["Department"]> = {},
): Schemas["Department"] => ({
  id: id(number),
  name: `Synthetic Department ${number}`,
  ...change,
});

export const syntheticProcess = (
  number: number,
  change: Partial<Schemas["Process"]> = {},
): Schemas["Process"] => ({
  id: id(number),
  name: `Synthetic process ${number}`,
  status: "draft",
  department: { id: id(100), name: "Synthetic Department 100" },
  owner: { id: id(1), name: "Synthetic Person 1" },
  allowedActions: ["rename", "change_owner"],
  ...change,
});

/** Answers for lists that the core has not been asked to fill, and for each record in them. */
export async function pretendLists(
  page: Page,
  {
    users = [syntheticUser(1)],
    departments = [],
    processes = [],
    owners = [],
  }: {
    users?: Schemas["User"][];
    departments?: Schemas["Department"][];
    processes?: Schemas["Process"][];
    owners?: Schemas["Ref"][];
  },
): Promise<void> {
  const lists = { users, departments, processes, "processes/owners": owners };
  for (const [name, items] of Object.entries(lists)) {
    await page.route(
      (url) => url.pathname === `/api/v1/${name}`,
      (route) => route.fulfill({ json: { items } }),
    );
    for (const one of items)
      await page.route(`**/api/v1/${name}/${one.id}`, (route) =>
        route.fulfill({ json: one }),
      );
  }
}

/** Passes the first step without a workspace. */
export async function enterWorkspace(page: Page, path = "/sign-in") {
  await page.route("**/api/v1/auth/workspaces/synthetic-any", (route) =>
    route.fulfill({ json: { companyName: "SYNTHETIC Harmattan Foods" } }),
  );
  await page.goto(path);
  await page.getByLabel("Workspace address").fill("synthetic-any");
  await page.getByRole("button", { name: "Continue" }).click();
  await expect(page.getByText("SYNTHETIC Harmattan Foods")).toBeVisible();
}

/** The answer of the core to a request that it refuses. */
export const refusal = (code: string, message: string) => ({
  code,
  message,
  details: [],
  requestId: "0f8b1c1e-6f0e-4b0e-9d55-2f6f0c0d9a11",
});
