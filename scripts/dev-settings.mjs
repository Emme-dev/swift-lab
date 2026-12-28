// Development settings for deploy/.env. They are random and work only on this computer.
import { randomBytes, randomUUID } from "node:crypto";
import { existsSync, readFileSync, writeFileSync } from "node:fs";

// The rules are in deploy/require-passwords.sh.
const secret = () => `d${randomBytes(20).toString("hex")}`;

export function newSettings() {
  return {
    S3_ADMIN_ACCESS_KEY_ID: secret(),
    S3_ADMIN_SECRET_ACCESS_KEY: secret(),
    S3_CORE_ACCESS_KEY_ID: secret(),
    S3_CORE_SECRET_ACCESS_KEY: secret(),
    S3_BUCKET_SOP_UPLOADS: "sop-uploads",
    S3_BUCKET_ATTACHMENTS: "attachments",
    NATS_CORE_PASSWORD: secret(),
    NATS_INTELLIGENCE_PASSWORD: secret(),
    NATS_PAYMENTS_PASSWORD: secret(),
    NATS_REALTIME_PASSWORD: secret(),
    OPERATOR_IDS: randomUUID(),
    TOTP_ENCRYPTION_KEY: randomBytes(32).toString("hex"),
    POSTGRES_PASSWORD: secret(),
    DB_CORE_OWNER_PASSWORD: secret(),
    DB_CORE_PASSWORD: secret(),
    DB_INTELLIGENCE_OWNER_PASSWORD: secret(),
    DB_INTELLIGENCE_PASSWORD: secret(),
    DB_PAYMENTS_OWNER_PASSWORD: secret(),
    DB_PAYMENTS_PASSWORD: secret(),
  };
}

// Fills in what is missing or empty, and never changes a value that is there.
export function completeSettings(text, settings) {
  const added = [];
  let result = text;
  for (const [name, value] of Object.entries(settings)) {
    if (new RegExp(`^${name}=[^\\S\\r\\n]*\\S`, "m").test(result)) continue;
    const empty = new RegExp(`^${name}=[^\\S\\r\\n]*$`, "m");
    if (empty.test(result)) result = result.replace(empty, `${name}=${value}`);
    else {
      if (result && !result.endsWith("\n")) result += "\n";
      result += `${name}=${value}\n`;
    }
    added.push(name);
  }
  return { text: result, added };
}

export function completeSettingsFile(path) {
  const current = existsSync(path)
    ? readFileSync(path, "utf8")
    : readFileSync(`${path}.example`, "utf8");
  const { text, added } = completeSettings(current, newSettings());
  if (added.length > 0) writeFileSync(path, text, { mode: 0o600 });
  return added;
}
