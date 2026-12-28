import type { components, paths } from "@/generated/contracts/api";
import { messages } from "./messages";

export type Schemas = components["schemas"];

type Method = "get" | "post" | "put" | "patch" | "delete";
type PathWith<M extends Method> = {
  [P in keyof paths]: paths[P] extends Record<M, { responses: unknown }>
    ? P
    : never;
}[keyof paths];
type Operation<
  P extends keyof paths,
  M extends Method,
> = M extends keyof paths[P] ? NonNullable<paths[P][M]> : never;
type Json<T> = T extends { content: { "application/json": infer Body } }
  ? Body
  : undefined;
type Success<R> = {
  [Status in keyof R]: Status extends 200 | 201 | 202 | 204
    ? Json<R[Status]>
    : never;
}[keyof R];
type Reply<O> = O extends { responses: infer R } ? Success<R> : never;
type Body<O> = O extends { requestBody: infer B } ? Json<B> : undefined;
type PathValues<O> = O extends { parameters: { path: infer V } }
  ? V
  : undefined;

type Query<O> = O extends { parameters: { query?: infer V } }
  ? NonNullable<V>
  : never;

type Options<O> = {
  signal?: AbortSignal;
  /** Give the same key only when repeating the same request. */
  idempotencyKey?: string;
  /** Empty values are left out. */
  query?: Query<O>;
} & (Body<O> extends undefined ? { body?: undefined } : { body: Body<O> }) &
  (PathValues<O> extends undefined
    ? { path?: undefined }
    : { path: PathValues<O> });

/** Every failed request. `message` is safe to show. */
export class ApiError extends Error {
  constructor(
    /** 0 when no answer arrived. */
    readonly status: number,
    readonly code: string,
    message: string,
    readonly details: Schemas["ErrorDetail"][] = [],
    readonly reference?: string,
    readonly retryAfterSeconds?: number,
  ) {
    super(message);
    this.name = "ApiError";
  }

  get isSignedOut(): boolean {
    return this.code === "not_signed_in" || this.code === "session_expired";
  }
}

const TIMEOUT = 20_000;
const SESSION_PATHS = new Set(["/auth/session", "/auth/sign-out"]);
/** How far the clock of this device is behind the server. Phones are often minutes off. */
let clockDifference = 0;

export function serverNow(): number {
  return Date.now() + clockDifference;
}

async function send(url: string, init: RequestInit): Promise<Response> {
  const timeout = AbortSignal.timeout(TIMEOUT);
  try {
    return await fetch(`/api/v1${url}`, {
      ...init,
      credentials: "same-origin",
      redirect: "error",
      signal: init.signal ? AbortSignal.any([init.signal, timeout]) : timeout,
    });
  } catch (error) {
    if (init.signal?.aborted) throw error;
    throw new ApiError(0, "network", messages.errors.network);
  }
}

async function toError(response: Response): Promise<ApiError> {
  const retryAfter = Number(response.headers.get("Retry-After"));
  const wait = retryAfter > 0 ? retryAfter : undefined;
  const reference = response.headers.get("X-Request-Id") ?? undefined;
  try {
    const body = (await response.json()) as Schemas["Error"];
    if (typeof body.code === "string" && typeof body.message === "string")
      return new ApiError(
        response.status,
        body.code,
        body.message,
        body.details,
        body.requestId,
        wait,
      );
  } catch {
    // Something between us and the core answered, so there is no JSON.
  }
  return new ApiError(
    response.status,
    "internal_error",
    messages.errors.unexpected,
    [],
    reference,
    wait,
  );
}

/**
 * Renews the session. Using an old refresh token ends the session, so only one tab may do this at a
 * time. The one that waited finds that the session works again.
 */
async function renewSession(): Promise<void> {
  await navigator.locks.request("swift-lab-refresh", async () => {
    const check = await send("/auth/session", { method: "GET" });
    if (check.ok) return;
    const renewed = await send("/auth/refresh", { method: "POST" });
    if (!renewed.ok) throw await toError(renewed);
  });
}

/** Calls the core. A session that needs renewing is renewed once, without the caller noticing. */
export async function call<M extends Method, P extends PathWith<M>>(
  method: M,
  path: P,
  ...[options]: Record<string, never> extends Options<Operation<P, M>>
    ? [Options<Operation<P, M>>?]
    : [Options<Operation<P, M>>]
): Promise<Reply<Operation<P, M>>> {
  const given = options as
    | {
        body?: unknown;
        path?: Record<string, string>;
        query?: Record<string, string | number | string[] | undefined>;
        signal?: AbortSignal;
        idempotencyKey?: string;
      }
    | undefined;
  const query = new URLSearchParams();
  for (const [name, value] of Object.entries(given?.query ?? {}))
    for (const one of [value ?? []].flat())
      if (one !== "") query.append(name, String(one));
  const url =
    String(path).replace(/\{(\w+)\}/g, (_, name: string) =>
      encodeURIComponent(given?.path?.[name] ?? ""),
    ) + (query.size > 0 ? `?${query.toString()}` : "");
  const headers = new Headers();
  if (given?.body !== undefined)
    headers.set("Content-Type", "application/json");
  if (method !== "get")
    headers.set(
      "Idempotency-Key",
      given?.idempotencyKey ?? crypto.randomUUID(),
    );
  const init: RequestInit = {
    method: method.toUpperCase(),
    headers,
    body: given?.body === undefined ? undefined : JSON.stringify(given.body),
    signal: given?.signal,
  };

  let response = await send(url, init);
  if (!response.ok) {
    const error = await toError(response);
    // Someone who is only signing in has no session to renew.
    const hasSession = !url.startsWith("/auth/") || SESSION_PATHS.has(url);
    if (!error.isSignedOut || !hasSession) throw error;
    await renewSession();
    response = await send(url, init);
    if (!response.ok) throw await toError(response);
  }
  const date = Date.parse(response.headers.get("Date") ?? "");
  if (!Number.isNaN(date)) clockDifference = date - Date.now();
  const text = await response.text();
  return (text ? JSON.parse(text) : undefined) as Reply<Operation<P, M>>;
}
