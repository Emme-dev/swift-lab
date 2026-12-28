import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { ApiError, call, serverNow } from "./api-client";

interface Sent {
  method: string;
  url: string;
  headers: Headers;
  body?: BodyInit | null;
}
let sent: Sent[];
let answers: Record<string, (() => Response)[]>;

const session = { user: { name: "Synthetic Person" } };
const signedOut = () =>
  Response.json(
    { code: "session_expired", message: "Ended.", details: [], requestId: "r" },
    { status: 401 },
  );
const ok = () => Response.json(session);
const nothing = () => new Response(null, { status: 204 });

beforeEach(() => {
  sent = [];
  answers = {};
  vi.stubGlobal("fetch", (url: string, init: RequestInit) => {
    const name = `${init.method} ${url.replace("/api/v1", "")}`;
    sent.push({
      method: init.method ?? "",
      url,
      headers: new Headers(init.headers),
      body: init.body,
    });
    const next = answers[name]?.shift();
    if (!next) return Promise.reject(new TypeError(`no answer for ${name}`));
    return Promise.resolve(next());
  });
  // Runs one holder at a time, as the browser does.
  let last: Promise<unknown> = Promise.resolve();
  vi.stubGlobal("navigator", {
    locks: {
      request: (_: string, work: () => Promise<void>) => {
        const mine = last.then(work, work);
        last = mine.catch(() => undefined);
        return mine;
      },
    },
  });
});
afterEach(() => vi.unstubAllGlobals());

const names = () =>
  sent.map(({ method, url }) => `${method} ${url.replace("/api/v1", "")}`);

test("a change carries JSON and its own idempotency key", async () => {
  answers["POST /auth/sign-out"] = [nothing, nothing];
  const body = { everywhere: false };
  await expect(call("post", "/auth/sign-out", { body })).resolves.toBe(
    undefined,
  );
  await call("post", "/auth/sign-out", { body });
  expect(sent[0].body).toBe('{"everywhere":false}');
  expect(sent[0].headers.get("Content-Type")).toBe("application/json");
  const keys = sent.map(({ headers }) => headers.get("Idempotency-Key"));
  expect(keys[0]).toMatch(/^[0-9a-f-]{36}$/);
  expect(keys[0]).not.toBe(keys[1]);
});

test("values in a path cannot leave their place", async () => {
  answers["GET /auth/invitations/a%2F..%2Fb%3Fc"] = [ok];
  await call("get", "/auth/invitations/{token}", {
    path: { token: "a/../b?c" },
  });
  expect(sent).toHaveLength(1);
  expect(sent[0].headers.has("Idempotency-Key")).toBe(false);
});

test("an ended access token is renewed once, and the request repeated", async () => {
  answers["GET /departments"] = [signedOut, ok];
  answers["GET /auth/session"] = [signedOut];
  answers["POST /auth/refresh"] = [ok];
  await expect(call("get", "/departments")).resolves.toEqual(session);
  expect(names()).toEqual([
    "GET /departments",
    "GET /auth/session",
    "POST /auth/refresh",
    "GET /departments",
  ]);
});

test("a repeated change keeps its idempotency key", async () => {
  answers["PATCH /me"] = [signedOut, ok];
  answers["GET /auth/session"] = [signedOut];
  answers["POST /auth/refresh"] = [ok];
  await call("patch", "/me", { body: { name: "Synthetic" } });
  const [first, , , second] = sent;
  expect(second.headers.get("Idempotency-Key")).toBe(
    first.headers.get("Idempotency-Key"),
  );
});

test("requests that wait for each other renew only once", async () => {
  answers["GET /departments"] = [signedOut, signedOut, ok, ok];
  answers["GET /auth/session"] = [signedOut, ok];
  answers["POST /auth/refresh"] = [ok];
  await Promise.all([call("get", "/departments"), call("get", "/departments")]);
  expect(names().filter((name) => name.includes("refresh"))).toHaveLength(1);
});

test("a session that cannot be renewed is over", async () => {
  answers["GET /auth/session"] = [signedOut, signedOut];
  answers["POST /auth/refresh"] = [signedOut];
  const error = await call("get", "/auth/session").catch((one) => one);
  expect(error).toBeInstanceOf(ApiError);
  expect(error.isSignedOut).toBe(true);
});

test("signing in never tries to renew a session", async () => {
  answers["POST /auth/two-factor"] = [signedOut];
  await expect(
    call("post", "/auth/two-factor", { body: { code: "123456" } }),
  ).rejects.toMatchObject({ code: "session_expired" });
  expect(sent).toHaveLength(1);
});

test("a failure keeps its reference, details and waiting time", async () => {
  answers["GET /departments"] = [
    () =>
      Response.json(
        {
          code: "rate_limited",
          message: "Wait.",
          details: [],
          requestId: "reference",
        },
        { status: 429, headers: { "Retry-After": "30" } },
      ),
    () => new Response("<h1>Bad gateway</h1>", { status: 502 }),
  ];
  await expect(call("get", "/departments")).rejects.toMatchObject({
    ...{ status: 429, code: "rate_limited", reference: "reference" },
    retryAfterSeconds: 30,
  });
  await expect(call("get", "/departments")).rejects.toMatchObject({
    ...{ status: 502, code: "internal_error" },
    message: "Something went wrong. Try again.",
  });
  await expect(call("get", "/departments")).rejects.toMatchObject({
    ...{ status: 0, code: "network" },
  });
});

test("the server's clock counts, not the one of the device", async () => {
  const later = Date.now() + 10 * 60_000;
  answers["GET /departments"] = [
    () =>
      Response.json({}, { headers: { Date: new Date(later).toUTCString() } }),
  ];
  await call("get", "/departments");
  expect(Math.abs(serverNow() - later)).toBeLessThan(2_000);
});
