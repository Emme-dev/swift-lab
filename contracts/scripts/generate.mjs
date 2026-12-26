// Generates every service's types in one container, so the output does not depend on this machine.
import { spawnSync } from "node:child_process";
import { cpSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { loadTargets } from "./targets.mjs";

const IMAGE = "swift-lab-contract-generator";
export const repoRoot = resolve(
  fileURLToPath(new URL("../..", import.meta.url)),
);

function docker(args) {
  const result = spawnSync("docker", args, {
    stdio: ["ignore", "ignore", "inherit"],
  });
  if (result.error) throw result.error;
  if (result.status !== 0)
    throw new Error(`docker ${args[0]} exited with status ${result.status}.`);
}

// Calls use(targets, directory) with fresh output, then removes the directory.
export function withGenerated(use) {
  const contracts = join(repoRoot, "contracts");
  const targets = loadTargets(contracts);
  const directory = mkdtempSync(join(tmpdir(), "swift-lab-contracts-"));
  try {
    docker(["build", "--quiet", "-t", IMAGE, join(contracts, "generator")]);
    // On Linux the files must belong to the person who runs the script.
    const user = process.getuid
      ? ["--user", `${process.getuid()}:${process.getgid()}`]
      : [];
    docker([
      "run",
      "--rm",
      "--network",
      "none",
      ...user,
      "--mount",
      `type=bind,source=${contracts},target=/contracts,readonly`,
      "--mount",
      `type=bind,source=${directory},target=/out`,
      IMAGE,
    ]);
    return use(targets, directory);
  } finally {
    rmSync(directory, { recursive: true, force: true });
  }
}

if (resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  withGenerated((targets, directory) => {
    for (const { output } of Object.values(targets.services)) {
      rmSync(join(repoRoot, output), { recursive: true, force: true });
      cpSync(join(directory, output), join(repoRoot, output), {
        recursive: true,
      });
    }
  });
  console.log("Generated types for every service.");
}
