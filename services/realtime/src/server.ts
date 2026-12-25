import { connect } from "nats";
import { healthResponse } from "./health";

const nats = await connect({
  servers: process.env.NATS_URL ?? "nats://nats:4222",
});
const port = Number(process.env.HTTP_ADDR?.split(":").at(-1) ?? "8082");

const server = Bun.serve({
  hostname: "0.0.0.0",
  port,
  fetch(request) {
    return healthResponse(new URL(request.url).pathname, !nats.isClosed());
  },
});

console.info(
  JSON.stringify({ message: "realtime service listening", port: server.port }),
);

for (const signal of ["SIGINT", "SIGTERM"] as const) {
  process.on(signal, () => {
    void nats.close().finally(() => server.stop());
  });
}
