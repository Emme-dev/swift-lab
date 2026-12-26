// Checks payment isolation, then that the committed types match the contracts.
import { spawnSync } from "node:child_process";
import { readdirSync, readFileSync } from "node:fs";
import { join, relative } from "node:path";
import { repoRoot, withGenerated } from "./generate.mjs";
import { checkIsolation } from "./isolation.mjs";
import { loadTargets } from "./targets.mjs";

function readTree(root, base = root) {
  try {
    return readdirSync(root, { withFileTypes: true }).flatMap((entry) => {
      const path = join(root, entry.name);
      return entry.isDirectory()
        ? readTree(path, base)
        : [[relative(base, path), readFileSync(path)]];
    });
  } catch (error) {
    if (error.code === "ENOENT") return [];
    throw error;
  }
}

function check() {
  const checked = checkIsolation(
    repoRoot,
    loadTargets(join(repoRoot, "contracts")),
  );
  console.log(`Payment isolation checked: ${checked.join(", ")}.`);

  const stale = withGenerated((targets, directory) =>
    Object.values(targets.services).flatMap(({ output }) => {
      const committed = new Map(readTree(join(repoRoot, output)));
      const expected = new Map(readTree(join(directory, output)));
      return [...new Set([...committed.keys(), ...expected.keys()])]
        .filter(
          (path) =>
            !committed.has(path) ||
            !expected.has(path) ||
            !committed.get(path).equals(expected.get(path)),
        )
        .map((path) => `${output}/${path.replaceAll("\\", "/")}`);
    }),
  );
  if (stale.length > 0)
    throw new Error(
      `Generated types are out of date: ${stale.join(", ")}. Run npm run contracts:generate.`,
    );
  console.log("Generated types match the contracts.");
}

const tests = spawnSync(
  process.execPath,
  [
    "--test",
    "contracts/scripts/isolation.test.mjs",
    "contracts/scripts/fixtures.test.mjs",
  ],
  { cwd: repoRoot, stdio: "inherit" },
);
if (tests.error) throw tests.error;
if (tests.status !== 0) process.exit(tests.status ?? 1);

try {
  check();
} catch (error) {
  console.error(error.message);
  process.exit(1);
}
