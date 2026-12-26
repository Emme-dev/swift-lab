// Makes two deliberate mistakes in a temporary copy, and expects the checks to catch both.
import { spawnSync } from "node:child_process";
import { randomBytes } from "node:crypto";
import {
  appendFileSync,
  cpSync,
  existsSync,
  mkdtempSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

// The same version as in scan-staged.mjs.
const GITLEAKS =
  "zricethezav/gitleaks@sha256:c00b6bd0aeb3071cbcb79009cb16a60dd9e0a7c60e2be9ab65d25e6bc8abbb7f";
const LEAKS_FOUND = 3;

const root = fileURLToPath(new URL("..", import.meta.url));
const copy = mkdtempSync(join(tmpdir(), "swift-lab-guards-"));

function run(command, args, options = {}) {
  const result = spawnSync(command, args, { encoding: "utf8", ...options });
  if (result.error) throw result.error;
  return { status: result.status, text: result.stdout + result.stderr };
}

function expect(ok, name, text) {
  if (!ok) throw new Error(`${name}\n${text}`);
  console.log(`ok: ${name}`);
}

function checkGeneratedTypes() {
  const check = () =>
    run(process.execPath, ["contracts/scripts/check.mjs"], { cwd: copy });
  const clean = check();
  expect(clean.status === 0, "unchanged types pass", clean.text);

  const file = "services/core/internal/generated/schema/schema.gen.go";
  appendFileSync(join(copy, file), "\n// Edited by hand.\n");
  const edited = check();
  expect(
    edited.status !== 0 && edited.text.includes(`out of date: ${file}`),
    "a hand-edited generated file is refused",
    edited.text,
  );
}

function checkSecretScan() {
  const folder = join(copy, "scan");
  cpSync(join(copy, "scripts"), folder, { recursive: true });
  const scan = () =>
    run("docker", [
      "run",
      "--rm",
      "--network",
      "none",
      "--mount",
      `type=bind,source=${folder},target=/scan,readonly`,
      GITLEAKS,
      "dir",
      "/scan",
      "--redact",
      "--no-banner",
      "--exit-code",
      String(LEAKS_FOUND),
    ]);
  const clean = scan();
  expect(clean.status === 0, "files without a secret pass", clean.text);

  // Built here, so that this file does not hold anything that looks like a secret.
  const fake = ["ghp", randomBytes(18).toString("hex")].join("_");
  writeFileSync(join(folder, "planted.txt"), `token = "${fake}"\n`);
  const planted = scan();
  expect(
    planted.status === LEAKS_FOUND,
    "a planted secret is refused",
    planted.text,
  );
}

try {
  const listed = run(
    "git",
    ["ls-files", "--cached", "--others", "--exclude-standard", "-z"],
    { cwd: root },
  );
  if (listed.status !== 0) throw new Error(listed.text);
  for (const file of new Set(listed.text.split("\0").filter(Boolean)))
    if (existsSync(join(root, file)))
      cpSync(join(root, file), join(copy, file));
  checkGeneratedTypes();
  checkSecretScan();
} catch (error) {
  console.error(error.message);
  process.exitCode = 1;
} finally {
  rmSync(copy, { recursive: true, force: true });
}
