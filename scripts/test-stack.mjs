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
  return email.Text.split("#")[1].split(/\s/)[0];
}

// Accepts the invitation as a browser would, and signs in with the running system.
function testSignIn(invitation) {
  // Runs where nothing but the network of the core is reachable. Prints one line of JSON.
  const script = `
const { createHash, createHmac } = require("node:crypto");
const cookies = {};
async function send(path, body, method = "POST", key = crypto.randomUUID()) {
  const response = await fetch("http://core:8080/api/v1" + path, {
    method,
    headers: {
      Origin: "http://localhost:3000",
      "Content-Type": "application/json",
      "Idempotency-Key": key,
      Cookie: Object.entries(cookies).map(([k, v]) => k + "=" + v).join("; "),
    },
    body: body && JSON.stringify(body),
  });
  for (const line of response.headers.getSetCookie()) {
    const [name, value] = line.split(";")[0].split("=");
    if (value) cookies[name] = value;
    else delete cookies[name];
  }
  const text = await response.text();
  return { status: response.status, ...(text && JSON.parse(text)) };
}
function code(secret) {
  const bits = [...secret].map((c) =>
    "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567".indexOf(c).toString(2).padStart(5, "0")).join("");
  const key = Buffer.from(bits.match(/.{8}/g).map((byte) => parseInt(byte, 2)));
  const step = Buffer.alloc(8);
  step.writeBigUInt64BE(BigInt(Math.floor(Date.now() / 30000)));
  const mac = createHmac("sha1", key).update(step).digest();
  const value = (mac.readUInt32BE(mac[19] & 15) & 0x7fffffff) % 1000000;
  return String(value).padStart(6, "0");
}
(async () => {
  const password = "synthetic password 1";
  const seen = [];
  const accepted = await send("/auth/invitations/" + process.argv[1] + "/accept",
    { name: "Synthetic Admin", password });
  seen.push(accepted.status);
  const { secret } = await send("/auth/two-factor/setup");
  const { recoveryCodes } = await send("/auth/two-factor/confirm", { code: code(secret) });
  seen.push((await send("/auth/session", undefined, "GET")).areas?.join());
  await send("/auth/sign-out", { everywhere: true });
  const details = { workspace: "synthetic-foods", email: "admin@example.test", password };
  seen.push((await send("/auth/sign-in", details)).status);
  seen.push((await send("/auth/two-factor/recovery", { recoveryCode: recoveryCodes[0] })).status);
  seen.push((await send("/auth/session", undefined, "GET")).user?.email);
  const colleague = { name: "Synthetic Colleague", email: "colleague@example.test", kind: "staff",
    roles: [{ role: "process_owner" }] };
  const key = crypto.randomUUID();
  const invited = [await send("/users", colleague, "POST", key), await send("/users", colleague, "POST", key)];
  seen.push(invited[0].status, invited[0].id === invited[1].id);
  seen.push((await send("/users?status=invited", undefined, "GET")).items?.length);

  // The admin becomes a process owner, and uploads files straight to storage as a browser does.
  const me = (await send("/auth/session", undefined, "GET")).user.id;
  await send("/users/" + me + "/roles", { roles: [{ role: "tenant_admin" }, { role: "process_owner" }] }, "PUT");
  const department = await send("/departments", { name: "SYNTHETIC" });
  const processId = (await send("/processes", { departmentId: department.id, name: "SYNTHETIC",
    ownerUserId: me, recordPrefix: "SYN" })).id;
  // The harmless standard test virus, in two halves so that scanners leave this file alone.
  const virus = "X5O!P%@AP[4\\\\PZX54(P^)7CC)7}$" + "EICAR-STANDARD-ANTIVIRUS-TEST-FILE!$H+H*";
  const infected = require("node:zlib").deflateSync(virus);
  const files = [
    Buffer.concat([Buffer.from("%PDF-1.7 "), Buffer.alloc(6 << 20, "SYNTHETIC ")]),
    Buffer.concat([Buffer.from("%PDF-1.7\\n1 0 obj\\n<</Length " + infected.length + "/Filter/FlateDecode>>\\nstream\\n"),
      infected, Buffer.from("\\nendstream\\nendobj\\n%%EOF")]),
  ];
  for (const file of files) {
    const document = await send("/sop-documents", { processId, name: "SYNTHETIC.pdf", contentType: "application/pdf",
      sizeBytes: file.length, sha256: createHash("sha256").update(file).digest("hex") });
    const links = await send("/sop-documents/" + document.id + "/upload-links");
    for (const { partNumber, url } of links.parts) {
      const from = (partNumber - 1) * links.partSizeBytes;
      const asks = (origin) => fetch(url, { method: "OPTIONS",
        headers: { Origin: origin, "Access-Control-Request-Method": "PUT" } })
        .then((answer) => answer.headers.get("Access-Control-Allow-Origin"));
      if (await asks("http://localhost:3000") !== "http://localhost:3000") seen.push("our page may not send files");
      if (["*", "http://evil.example"].includes(await asks("http://evil.example"))) seen.push("any page may send files");
      const sent = await fetch(url, { method: "PUT", body: file.subarray(from, from + links.partSizeBytes) });
      if (!sent.ok) seen.push("storage refused a part: " + sent.status);
    }
    const result = await send("/sop-documents/" + document.id + "/complete");
    seen.push(result.scanStatus ?? result.code);
    const job = await send("/intake-jobs", { sopDocumentId: document.id });
    seen.push(job.state ?? job.code);
  }
  seen.push((await send("/sop-documents", { processId, name: "SYNTHETIC", text: virus })).code);
  console.log(JSON.stringify(seen));
})();`;
  const seen = output([
    ...["run", "--rm", "--no-deps", "-T", "--entrypoint", "node", "web"],
    ...["-e", script, invitation],
  ]);
  const want = JSON.stringify([
    "two_factor_setup_required",
    "workspace,admin",
    "two_factor_required",
    "signed_in",
    "admin@example.test",
    "invited",
    true,
    1,
    // Without a scanner, no file may be accepted.
    ...(withScanner
      ? ["clean", "queued", "file_infected", "file_infected", "file_infected"]
      : [
          ...["dependency_unavailable", "invalid_state"],
          ...["dependency_unavailable", "invalid_state"],
          "dependency_unavailable",
        ]),
  ]);
  if (seen !== want) throw new Error(`Sign-in gave ${seen}, not ${want}.`);

  // Limits must really be in Redis, not in the memory of one copy.
  const keys = output(["exec", "-T", "redis", "redis-cli", "keys", "limit:*"]);
  if (!keys.includes("limit:")) throw new Error("Redis holds no limits.");
  if (output(["logs"]).includes(invitation.split(".")[1]))
    throw new Error("The invitation link was logged.");

  output([
    ...["exec", "-T", "core", "operator", "reset-two-factor"],
    ...["-operator", settings.OPERATOR_IDS, "-identity-checked"],
    ...["-workspace", invitation.split(".")[0]],
    ...["-admin-email", "admin@example.test"],
  ]);
  console.log(
    "The admin accepted, signed in, invited a colleague, and could be helped by an operator.",
  );
}

function testFiles() {
  // A bucket that belongs to no service, to prove that the core cannot use it.
  compose([
    ...["run", "--rm", "-e", "SOP_BUCKET=not-for-the-core"],
    "seaweedfs-buckets",
  ]);
  compose(["run", "--rm", "--no-deps", "test-files"]);
  if (!withScanner) {
    console.log("The virus scan was NOT tested. Set CI=1 to include it.");
    return;
  }
  compose([
    ...["run", "--rm", "--no-deps", "test-files"],
    ...["go", "test", "-count=1", "-v", "-tags", "integration"],
    "./internal/adapters/clamav",
  ]);
}

// ClamAV needs more than 1 GB of memory, so only CI, which starts from nothing, includes it.
const withScanner = Boolean(process.env.CI);
const services = [
  "web",
  "intelligence",
  "mailpit",
  "payments",
  "redis",
  "seaweedfs",
  ...(withScanner ? ["clamav"] : []),
];

await run(async () => {
  step("Start every service and wait until it is healthy");
  compose(["up", "--build", "--detach", "--wait", ...services]);
  compose(["run", "--rm", "seaweedfs-buckets"]);
  step("Files and virus scan");
  testFiles();
  step("Payment network");
  testPaymentNetwork();
  step("Operator command and email");
  const invitation = testFirstInvitation();
  step("Sign-in");
  testSignIn(invitation);
  step("Messages and NATS rights");
  await testMessages();
});
