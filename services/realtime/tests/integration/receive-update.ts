// Receives one synthetic update over NATS and checks it. Started by "npm run test:stack".
import { connect } from "nats";
import type { BrowserUpdate } from "../../src/generated/schema";
import { loadSettings } from "../../src/settings";
import { loadSample, loadSchema } from "../contracts";

const settings = loadSettings(process.env);
const validate = await loadSchema("messages/notify.user");
const expected = await loadSample("message-notify-user");

const connection = await connect({
  servers: settings.natsUrl,
  user: settings.natsUser,
  pass: settings.natsPassword,
});
const subscription = connection.subscribe("notify.user", { max: 1 });
await connection.flush();
console.log("listening");

const timer = setTimeout(() => {
  console.error("no message arrived");
  process.exit(1);
}, 300_000);
for await (const message of subscription) {
  const update = message.json<BrowserUpdate>();
  if (!validate(update) || update.id !== expected.id) {
    console.error("the message breaks its contract", validate.errors);
    process.exit(1);
  }
}
clearTimeout(timer);
await connection.close();
