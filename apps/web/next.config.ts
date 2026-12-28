import type { NextConfig } from "next";
import { version } from "./package.json";

// The content security policy is in src/proxy.ts, because it changes with every request.
const securityHeaders = {
  "Cross-Origin-Opener-Policy": "same-origin",
  "Cross-Origin-Resource-Policy": "same-origin",
  "Permissions-Policy": "camera=(), geolocation=(), microphone=(), payment=()",
  "Referrer-Policy": "same-origin",
  "Strict-Transport-Security": "max-age=63072000",
  "X-Content-Type-Options": "nosniff",
  "X-Frame-Options": "DENY",
};

const nextConfig: NextConfig = {
  output: "standalone",
  poweredByHeader: false,
  env: { APP_RELEASE: version },
  turbopack: {
    root: process.cwd(),
  },
  headers: () =>
    Promise.resolve([
      {
        source: "/:path*",
        headers: Object.entries(securityHeaders).map(([key, value]) => ({
          key,
          value,
        })),
      },
    ]),
};

export default nextConfig;
