/** Returns a path only if it stays on our own site, because it can come from a link that anyone made. */
export function ownPath(value: string | null | undefined): string | undefined {
  if (!value?.startsWith("/")) return undefined;
  const base = "https://own.invalid";
  try {
    const url = new URL(value, base);
    // Browsers read "/\example.com" and "/<tab>/example.com" as another site.
    if (url.origin !== base || url.pathname.startsWith("//")) return undefined;
    return url.pathname + url.search + url.hash;
  } catch {
    return undefined;
  }
}
