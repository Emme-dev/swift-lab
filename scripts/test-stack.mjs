// Starts a separate copy of the system with throwaway settings, tests it, and removes it.
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import { newSettings } from "./dev-settings.mjs";

const root = fileURLToPath(new URL("..", import.meta.url));
const environment = { ...process.env, ...newSettings() };
const PROJECT = [
  "compose",
  "--project-name",
  "swift-lab-test",
  "-f",
  "deploy/docker-compose.yml",
  "-f",
  "deploy/docker-compose.test.yml",
];

function docker(args, { allowFailure = false, quiet = false } = {}) {
  const result = spawnSync("docker", args, {
    cwd: root,
    env: environment,
    encoding: "utf8",
    stdio: quiet ? "pipe" : "inherit",
  });
  if (result.error) throw result.error;
  if (result.status !== 0 && !allowFailure)
    throw new Error(
      `docker ${args.join(" ")} failed.\n${result.stderr ?? ""}`.trim(),
    );
  return result;
}
const compose = (args, options) => docker([...PROJECT, ...args], options);
const output = (args) => compose(args, { quiet: true }).stdout.trim();
const remove = () =>
  compose(
    [
      "--profile",
      "test",
      "down",
      "--volumes",
      "--remove-orphans",
      "--rmi",
      "local",
    ],
    { allowFailure: true, quiet: true },
  );

function step(name) {
  console.log(`\n==> ${name}`);
}

// The tests compile when they start, which can take a while.
async function waitForLine(service, line) {
  for (let second = 0; second < 180; second++) {
    if (output(["logs", "--no-log-prefix", service]).includes(line)) return;
    await new Promise((resolve) => setTimeout(resolve, 1000));
  }
  throw new Error(`${service} did not print "${line}".`);
}

// Each prints "connected" or "blocked". Any other result means that the probe itself broke.
const PROBES = {
  intelligence: (host) => [
    "python",
    "-c",
    `import socket
try:
    socket.create_connection(("${host}", 8081), 3)
    print("connected")
except OSError:
    print("blocked")`,
  ],
  realtime: (host) => ["bun", "-e", nodeProbe(host)],
  web: (host) => ["node", "-e", nodeProbe(host)],
};
const nodeProbe = (host) => `
const socket = require("node:net").connect({ host: "${host}", port: 8081 });
const done = (text) => { console.log(text); process.exit(0); };
socket.on("connect", () => done("connected"));
socket.on("error", () => done("blocked"));
setTimeout(() => done("blocked"), 3000);`;

function testPaymentNetwork() {
  const container = output(["ps", "--quiet", "payments"]);
  const address = docker(
    [
      "inspect",
      "--format",
      "{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}",
      container,
    ],
    { quiet: true },
  ).stdout.trim();
  if (!/^[\d.]+$/.test(address))
    throw new Error("Payments must have exactly one network address.");

  for (const host of ["payments", address]) {
    // Proves that the address answers, so that "blocked" below means something.
    output([
      "exec",
      "-T",
      "core",
      "wget",
      "-qO-",
      `http://${host}:8081/healthz`,
    ]);
    for (const [service, probe] of Object.entries(PROBES)) {
      const result = output(["exec", "-T", service, ...probe(host)]);
      if (result !== "blocked")
        throw new Error(
          `${service} to payments: expected "blocked", got "${result}".`,
        );
    }
  }
  console.log("Only the core reaches payments, by name and by address.");
}

async function testMessages() {
  // Building first keeps the listeners from waiting for a slow build.
  compose(["--profile", "test", "build"], { quiet: true });
  compose(["up", "--detach", "test-intelligence", "test-realtime"], {
    quiet: true,
  });
  await waitForLine("test-intelligence", "listening");
  await waitForLine("test-realtime", "listening");
  compose(["up", "--detach", "test-payments"], { quiet: true });
  await waitForLine("test-payments", "sending");
  compose(["run", "--rm", "--no-deps", "test-core"]);
  compose(["run", "--rm", "--no-deps", "test-intelligence-database"]);
  for (const service of ["test-intelligence", "test-realtime"]) {
    const container = output(["ps", "--all", "--quiet", service]);
    const status = docker(["wait", container], { quiet: true }).stdout.trim();
    if (status !== "0") {
      compose(["logs", service], { allowFailure: true });
      throw new Error(`${service} refused its message.`);
    }
  }
  console.log("Go, Python and TypeScript exchanged valid messages.");
}

// ClamAV needs more than 1 GB of memory, so only CI, which starts from nothing, includes it.
const services = [
  "web",
  "intelligence",
  "payments",
  "redis",
  "seaweedfs",
  ...(process.env.CI ? ["clamav"] : []),
];

let failed = false;
remove();
try {
  step("Start every service and wait until it is healthy");
  compose(["up", "--build", "--detach", "--wait", ...services]);
  compose(["run", "--rm", "seaweedfs-buckets"]);
  step("Payment network");
  testPaymentNetwork();
  step("Messages, NATS rights, database users and tenant isolation");
  await testMessages();
} catch (error) {
  failed = true;
  compose(["--profile", "test", "ps", "--all"], { allowFailure: true });
  compose(["--profile", "test", "logs", "--tail", "20"], {
    allowFailure: true,
  });
  console.error(`\n${error.message}`);
} finally {
  remove();
}
process.exit(failed ? 1 : 0);
