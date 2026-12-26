import { expect, spyOn, test } from "bun:test";
import type { Status } from "nats";
import { watchConnection } from "../src/nats";

test("readiness follows the connection", async () => {
  const output = spyOn(console, "log").mockImplementation(() => {});
  const seen: boolean[] = [];
  let finish = (): void => {};
  const finished = new Promise<void>((resolve) => (finish = resolve));

  async function* status(): AsyncGenerator<Status> {
    await Promise.resolve();
    seen.push(bus.isConnected());
    yield { type: "disconnect", data: "nats" } as Status;
    seen.push(bus.isConnected());
    yield { type: "reconnect", data: "nats" } as Status;
    seen.push(bus.isConnected());
    finish();
  }
  const bus = watchConnection({
    status,
    closed: () => finished,
    close: () => Promise.resolve(),
  });

  await finished;
  await Bun.sleep(0);
  expect(seen).toEqual([true, false, true]);
  expect(bus.isConnected()).toBe(false); // Closed for good.
  output.mockRestore();
});
