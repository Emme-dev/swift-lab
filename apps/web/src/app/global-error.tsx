"use client";

import { ErrorPage } from "@/lib/error-page";
import { AppTheme } from "@/lib/theme";
import "./globals.css";

/** Replaces the whole page when even the frame fails. */
export default function GlobalError({
  error,
  retry,
}: Readonly<{ error: unknown; retry: () => void }>) {
  return (
    <html lang="en" data-astryx-theme="swift-lab">
      <body>
        <AppTheme initialMode="system">
          <ErrorPage error={error} retry={retry} />
        </AppTheme>
      </body>
    </html>
  );
}
