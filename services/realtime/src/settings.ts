export type Settings = {
  hostname: string;
  port: number;
  natsUrl: string;
  natsUser: string;
  natsPassword: string;
};

/** Reads the start-up settings. Errors name the settings and never show a value. */
export function loadSettings(
  environment: Record<string, string | undefined>,
): Settings {
  const missing: string[] = [];
  const read = (name: string): string => {
    const value = environment[name]?.trim() ?? "";
    if (value === "") missing.push(name);
    return value;
  };
  const address = read("HTTP_ADDR");
  const natsUrl = read("NATS_URL");
  const natsUser = read("NATS_USER");
  const natsPassword = read("NATS_PASSWORD");
  if (missing.length > 0) {
    throw new Error(`missing settings: ${missing.join(", ")}`);
  }

  const match = /^(.*):(\d+)$/.exec(address);
  const port = Number(match?.[2]);
  if (!match || port < 1 || port > 65535) {
    throw new Error("HTTP_ADDR must look like host:port or :port");
  }
  return {
    hostname: match[1] || "0.0.0.0",
    port,
    natsUrl,
    natsUser,
    natsPassword,
  };
}
