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
  experimental: {
    // Many small files compress worse than a few larger ones. This keeps each first view about 9 KB smaller.
    turbopackChunking: { minChunkSize: 100_000 },
  },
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
