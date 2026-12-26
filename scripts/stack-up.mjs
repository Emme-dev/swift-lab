// Starts the whole system. The first start creates the development settings.
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import { completeSettingsFile } from "./dev-settings.mjs";

const root = fileURLToPath(new URL("..", import.meta.url));

const added = completeSettingsFile(
  fileURLToPath(new URL("../deploy/.env", import.meta.url)),
);
if (added.length > 0)
  console.log(`Created in deploy/.env: ${added.join(", ")}`);

const result = spawnSync(
  "docker",
  ["compose", "-f", "deploy/docker-compose.yml", "up", "--build"],
  { cwd: root, stdio: "inherit" },
);
if (result.error) throw result.error;
process.exit(result.status ?? 1);
