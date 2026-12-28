"use client";

import { Button } from "@astryxdesign/core/Button";
import { LinkProvider } from "@astryxdesign/core/Link";
import { HStack } from "@astryxdesign/core/Stack";
import { Theme } from "@astryxdesign/core/theme";
import NextLink from "next/link";
import { createContext, use, useState, type ReactNode } from "react";
import { swiftLabTheme } from "@/themes/swift-lab/swift-lab";
import { ThemeIcon } from "./icons";
import { remember, THEME_MODES, type ThemeMode } from "./choices";
import { fill, messages } from "./messages";

const ThemeModeContext = createContext<
  [ThemeMode, (mode: ThemeMode) => void] | undefined
>(undefined);

export function AppTheme({
  initialMode,
  children,
}: Readonly<{ initialMode: ThemeMode; children: ReactNode }>) {
  const [mode, setMode] = useState(initialMode);
  const choose = (next: ThemeMode) => {
    remember("theme", next);
    setMode(next);
  };
  return (
    <ThemeModeContext value={[mode, choose]}>
      <Theme theme={swiftLabTheme} mode={mode}>
        <LinkProvider component={NextLink}>{children}</LinkProvider>
      </Theme>
    </ThemeModeContext>
  );
}

export function useThemeMode(): [ThemeMode, (mode: ThemeMode) => void] {
  const value = use(ThemeModeContext);
  if (!value) throw new Error("useThemeMode needs AppTheme around it.");
  return value;
}

/**
 * The same choice in one small button, for pages without a menu. From "System", the first press changes
 * what is on screen, whatever the device uses.
 */
export function ThemeButton() {
  const [mode, choose] = useThemeMode();
  function next(): ThemeMode {
    const isDeviceDark = window.matchMedia(
      "(prefers-color-scheme: dark)",
    ).matches;
    const [first, second] = isDeviceDark
      ? (["light", "dark"] as const)
      : (["dark", "light"] as const);
    return mode === "system" ? first : mode === first ? second : "system";
  }
  const label = fill(messages.theme.current, { theme: messages.theme[mode] });
  return (
    <Button
      variant="ghost"
      size="lg"
      isIconOnly
      icon={<ThemeIcon />}
      label={label}
      tooltip={label}
      onClick={() => choose(next())}
    />
  );
}

/** Three buttons that Astryx styles as a choice. Its own control for this adds 40 KB to every page. */
export function ThemeSwitch() {
  const [mode, choose] = useThemeMode();
  return (
    <HStack role="group" aria-label={messages.theme.label} gap={2}>
      {THEME_MODES.map((one) => (
        <Button
          key={one}
          label={messages.theme[one]}
          aria-pressed={one === mode}
          onClick={() => choose(one)}
        />
      ))}
    </HStack>
  );
}
