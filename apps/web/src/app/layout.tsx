import type { Metadata, Viewport } from "next";
import { cookies } from "next/headers";
import type { ReactNode } from "react";
import { choiceCookies, toThemeMode } from "@/lib/choices";
import { messages } from "@/lib/messages";
import { AppTheme } from "@/lib/theme";
import "./globals.css";

export const metadata: Metadata = {
  title: { default: messages.appName, template: `%s - ${messages.appName}` },
  description: messages.description,
  robots: { index: false },
};
export const viewport: Viewport = { viewportFit: "cover" };

export default async function RootLayout({
  children,
}: Readonly<{ children: ReactNode }>) {
  // Reading the choice here applies the right theme before anything is drawn.
  const mode = toThemeMode((await cookies()).get(choiceCookies.theme)?.value);
  return (
    <html
      lang="en"
      data-theme={mode === "system" ? undefined : mode}
      data-astryx-theme="swift-lab"
      suppressHydrationWarning
    >
      <body>
        <AppTheme initialMode={mode}>{children}</AppTheme>
      </body>
    </html>
  );
}
