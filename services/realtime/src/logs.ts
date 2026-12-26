type Level = "INFO" | "WARN" | "ERROR";

/** Writes one JSON object per line. Never pass message contents, cookies or secrets. */
export function log(
  level: Level,
  msg: string,
  fields: Record<string, unknown> = {},
): void {
  const time = new Date().toISOString();
  console.log(
    JSON.stringify({ time, level, msg, service: "realtime", ...fields }),
  );
}

export function errorText(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}
