import { NextResponse, type NextRequest } from "next/server";

// Development needs "unsafe-eval": React uses it there to rebuild error traces.
const isDevelopment = process.env.NODE_ENV === "development";

/**
 * Astryx adds one fixed style sheet for the positions of menus when the page runs. This is its hash, so
 * nothing else gets in. If a new version of Astryx changes it, the browser tests print the new hash.
 */
const ASTRYX_MENU_POSITIONS =
  "'sha256-MnwGIBrRXVQHgpLhAt8k0XQB8sY3iNsE7GsoIbc1iaw='";

/** Allows only our own files, plus the inline scripts that Next.js marks with this request's nonce. */
function contentSecurityPolicy(nonce: string): string {
  return [
    "default-src 'none'",
    `script-src 'self' 'nonce-${nonce}' 'strict-dynamic'${isDevelopment ? " 'unsafe-eval'" : ""}`,
    `style-src 'self' 'nonce-${nonce}' ${ASTRYX_MENU_POSITIONS}`,
    // Astryx sets widths and positions in style attributes. They cannot run code.
    "style-src-attr 'unsafe-inline'",
    "img-src 'self' data:",
    "font-src 'self'",
    "connect-src 'self'",
    "manifest-src 'self'",
    "base-uri 'none'",
    "form-action 'self'",
    "frame-ancestors 'none'",
  ].join("; ");
}

/**
 * Forwards the API to the core, so that the browser sees one address (AD-12), and adds a content
 * security policy to every page. In the cloud, the load balancer forwards the API instead.
 */
export function proxy(request: NextRequest): NextResponse {
  const { pathname, search } = request.nextUrl;
  if (pathname.startsWith("/api/v1/")) {
    const core = process.env.CORE_API_URL;
    if (!core) throw new Error("CORE_API_URL is not set.");
    return NextResponse.rewrite(new URL(pathname + search, core));
  }

  const nonce = Buffer.from(
    crypto.getRandomValues(new Uint8Array(16)),
  ).toString("base64");
  const policy = contentSecurityPolicy(nonce);
  const headers = new Headers(request.headers);
  headers.set("Content-Security-Policy", policy); // Next.js reads the nonce from here.
  const response = NextResponse.next({ request: { headers } });
  response.headers.set("Content-Security-Policy", policy);
  return response;
}

export const config = { matcher: ["/((?!_next/static/).*)"] };
