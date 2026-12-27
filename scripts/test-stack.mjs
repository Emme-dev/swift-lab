// Starts a separate copy of the system, tests it, and removes it.
import { randomUUID } from "node:crypto";
import { step, testProject } from "./test-project.mjs";

const { settings, docker, compose, output, run } =
  testProject("swift-lab-test");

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

// The link must reach the person by email, and appear nowhere else.
function testFirstInvitation() {
  const inCore = (...command) => output(["exec", "-T", "core", ...command]);
  const create = (operator) =>
    inCore(
      "operator",
      "create-workspace",
      ...["-operator", operator],
      ...["-name", "SYNTHETIC Foods", "-address", "synthetic-foods"],
      ...["-industry", "Food", "-country", "NG", "-data-region", "local"],
      ...["-monthly-tokens", "1000", "-admin-name", "Synthetic Admin"],
      ...["-admin-email", "admin@example.test"],
    );
  let refused = false;
  try {
    create(randomUUID());
  } catch (error) {
    refused = error.message.includes("OPERATOR_IDS");
  }
  if (!refused) throw new Error("An unknown operator was not refused.");

  const printed = create(settings.OPERATOR_IDS);
  const mailpit = "http://mailpit:8025/api/v1";
  const inbox = JSON.parse(inCore("wget", "-qO-", `${mailpit}/messages`));
  if (inbox.total !== 1) throw new Error(`${inbox.total} emails arrived.`);
  const email = JSON.parse(
    inCore("wget", "-qO-", `${mailpit}/message/${inbox.messages[0].ID}`),
  );
  const [, secret] =
    /http:\/\/localhost:3000\/invitation#[0-9a-f-]{36}\.([\w-]{43})\s/.exec(
      email.Text,
    ) ?? [];
  if (!secret) throw new Error("The email has no invitation link.");
  if ((printed + output(["logs"])).includes(secret))
    throw new Error("The invitation link was printed or logged.");
  console.log("Only a listed operator can invite, and only by email.");
}

// ClamAV needs more than 1 GB of memory, so only CI, which starts from nothing, includes it.
const services = [
  "web",
  "intelligence",
  "mailpit",
  "payments",
  "redis",
  "seaweedfs",
  ...(process.env.CI ? ["clamav"] : []),
];

await run(async () => {
  step("Start every service and wait until it is healthy");
  compose(["up", "--build", "--detach", "--wait", ...services]);
  compose(["run", "--rm", "seaweedfs-buckets"]);
  step("Payment network");
  testPaymentNetwork();
  step("Operator command and email");
  testFirstInvitation();
  step("Messages and NATS rights");
  await testMessages();
});
