import { connect, type NatsConnection, type Status } from "nats";
import { errorText, log } from "./logs";
import type { Settings } from "./settings";

export type MessageBus = {
  isConnected: () => boolean;
  close: () => Promise<void>;
};

/** Signs in as this service's own NATS user. Later connection losses are retried without end. */
export async function connectNats(settings: Settings): Promise<MessageBus> {
  const connection = await connect({
    servers: settings.natsUrl,
    user: settings.natsUser,
    pass: settings.natsPassword,
    name: "realtime",
    timeout: 5000,
    maxReconnectAttempts: -1,
  });
  return watchConnection(connection);
}

/** The client has no "connected" flag, and `isClosed()` stays false during an outage. */
export function watchConnection(
  connection: Pick<NatsConnection, "status" | "closed" | "close">,
): MessageBus {
  let connected = true;

  const follow = async (events: AsyncIterable<Status>): Promise<void> => {
    for await (const event of events) {
      if (event.type === "disconnect") {
        connected = false;
        log("WARN", "NATS disconnected");
      } else if (event.type === "reconnect") {
        connected = true;
        log("INFO", "NATS reconnected");
      } else if (event.type === "error") {
        log("ERROR", "NATS error", { error: String(event.data) });
      }
    }
  };
  follow(connection.status()).catch((error: unknown) => {
    connected = false;
    log("ERROR", "NATS status stopped", { error: errorText(error) });
  });
  void connection.closed().then((error) => {
    connected = false;
    if (error) log("ERROR", "NATS closed", { error: errorText(error) });
  });

  return { isConnected: () => connected, close: () => connection.close() };
}
