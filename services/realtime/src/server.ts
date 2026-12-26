import { healthResponse } from "./health";
import { errorText, log } from "./logs";
import { connectNats, type MessageBus } from "./nats";
import { withRequestLogs } from "./requests";
import { loadSettings, type Settings } from "./settings";

let settings: Settings;
try {
  settings = loadSettings(process.env);
} catch (error) {
  log("ERROR", "read settings", { error: errorText(error) });
  process.exit(1);
}

let nats: MessageBus;
try {
  nats = await connectNats(settings);
} catch (error) {
  log("ERROR", "connect to NATS", { error: errorText(error) });
  process.exit(1);
}

const server = Bun.serve({
  hostname: settings.hostname,
  port: settings.port,
  fetch: withRequestLogs((path) => healthResponse(path, nats.isConnected())),
});

log("INFO", "realtime service listening", { port: server.port });

for (const signal of ["SIGINT", "SIGTERM"] as const) {
  process.on(signal, () => {
    void nats.close().finally(() => server.stop());
  });
}
