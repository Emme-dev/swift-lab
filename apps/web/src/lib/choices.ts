// Small choices kept on this device, in cookies so that the server can already use them for the first
// page. Never put a token, a password or tenant data here.
export const THEME_MODES = ["system", "light", "dark"] as const;
export type ThemeMode = (typeof THEME_MODES)[number];

const YEAR = 365 * 24 * 60 * 60;

export const choiceCookies = {
  theme: "swift-lab-theme",
  workspace: "swift-lab-workspace",
  area: "swift-lab-area",
} as const;

export function remember(
  choice: keyof typeof choiceCookies,
  value: string,
): void {
  const secure = window.location.protocol === "https:" ? "; Secure" : "";
  document.cookie = `${choiceCookies[choice]}=${encodeURIComponent(value)}; Path=/; Max-Age=${YEAR}; SameSite=Lax${secure}`;
}

export function toThemeMode(value: string | undefined): ThemeMode {
  return THEME_MODES.find((mode) => mode === value) ?? "system";
}

/** The rules for a workspace address are in docs/API.md section 5. */
export function toWorkspace(value: string | undefined): string {
  return value && /^[a-z0-9-]{3,40}$/.test(value) ? value : "";
}
