import { spawnSync } from "node:child_process";

const composeFile = "deploy/docker-compose.yml";
const scriptFiles = [
  "scripts/check.mjs",
  "scripts/dev-settings.mjs",
  "scripts/scan-staged.mjs",
  "scripts/stack-up.mjs",
  "scripts/test-database.mjs",
  "scripts/test-guards.mjs",
  "scripts/test-project.mjs",
  "scripts/test-stack.mjs",
  "scripts/test-web.mjs",
  "contracts/scripts/check.mjs",
  "contracts/scripts/fixtures.test.mjs",
  "contracts/scripts/generate.mjs",
  "contracts/scripts/isolation.mjs",
  "contracts/scripts/isolation.test.mjs",
  "contracts/scripts/targets.mjs",
  "contracts/generator/run.mjs",
];
for (const file of scriptFiles) {
  const result = spawnSync(process.execPath, ["--check", file], {
    stdio: "inherit",
  });
  if (result.error) throw result.error;
  if (result.status !== 0) process.exit(result.status ?? 1);
}

const tests = spawnSync(
  process.execPath,
  ["--test", "scripts/dev-settings.test.mjs"],
  { stdio: "inherit" },
);
if (tests.error) throw tests.error;
if (tests.status !== 0) process.exit(tests.status ?? 1);

const checks = [
  [
    "core-check",
    "sh",
    "-c",
    'test -z "$(gofmt -l .)" && sqlc diff && migrate -version && go vet -tags integration ./... && go test ./...',
  ],
  [
    "payments-check",
    "sh",
    "-c",
    'test -z "$(gofmt -l .)" && go vet -tags integration ./... && go test ./...',
  ],
  [
    "intelligence-check",
    "sh",
    "-c",
    "ruff check . && ruff format --check . && mypy src && pytest",
  ],
  [
    "realtime-check",
    "sh",
    "-c",
    "bun run lint && bun run format:check && bun run typecheck && bun test",
  ],
  [
    "web-check",
    "sh",
    "-c",
    "npm run lint && npm run format:check && npm run typecheck && npm test -- --run",
  ],
];

for (const [service, shell, flag, command] of checks) {
  console.log(`\n==> ${service}`);
  const result = spawnSync(
    "docker",
    [
      "compose",
      "-f",
      composeFile,
      "run",
      "--build",
      "--rm",
      "--no-deps",
      service,
      shell,
      flag,
      command,
    ],
    { stdio: "inherit" },
  );
  if (result.error) throw result.error;
  if (result.status !== 0) process.exit(result.status ?? 1);
}

console.log("\n==> contracts");
const contracts = spawnSync("node", ["contracts/scripts/check.mjs"], {
  stdio: "inherit",
});
if (contracts.error) throw contracts.error;
process.exit(contracts.status ?? 1);
