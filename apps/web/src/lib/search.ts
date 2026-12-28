export type Search = Promise<Record<string, string | string[] | undefined>>;

/** One value of the address. A repeated name counts as missing. */
export const one = (
  value: string | string[] | undefined,
): string | undefined => (typeof value === "string" ? value : undefined);
