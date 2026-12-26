import { expect, test } from "bun:test";
import { loadSample, loadSchema } from "./contracts";

test.each([
  ["message-agent-task-requested", "envelope"],
  ["message-notify-user", "envelope"],
  ["message-notify-user", "messages/notify.user"],
])("%s matches %s", async (sample, schema) => {
  const validate = await loadSchema(schema);
  const message = await loadSample(sample);
  expect(validate(message)).toBe(true);
  expect(validate({ ...message, unexpected: true })).toBe(false);
  expect(validate({ ...message, tenantId: "not-an-id" })).toBe(false);
});
