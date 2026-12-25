import { mkdtempSync, readdirSync, readFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, relative } from "node:path";
import { spawnSync } from "node:child_process";

const sourceDirectories = ["contracts/openapi", "contracts/json-schema"];
const hasSources = sourceDirectories.some((directory) =>
  readdirSync(directory).some((file) => /\.(json|ya?ml)$/i.test(file)),
);
if (!hasSources) {
  console.log(
    "No API or JSON Schema contracts yet; generation check is clean.",
  );
  process.exit(0);
}

const generatedDirectories = [
  "services/core/internal/generated",
  "services/intelligence/src/swift_lab_intelligence/generated",
  "apps/web/src/generated/contracts",
];
const repoRoot = process.cwd();
const tempRoot = mkdtempSync(join(tmpdir(), "swift-lab-contracts-"));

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

function toMap(entries) {
  return new Map(entries.map(([path, content]) => [path, content]));
}

try {
  const result = spawnSync("node", ["contracts/scripts/generate.mjs"], {
    env: { ...process.env, CONTRACTS_OUTPUT_ROOT: tempRoot },
    stdio: "inherit",
  });
  if (result.error) throw result.error;
  if (result.status !== 0)
    throw new Error(`Contract generator exited with status ${result.status}.`);

  for (const directory of generatedDirectories) {
    const expected = toMap(readTree(join(repoRoot, directory)));
    const generated = toMap(readTree(join(tempRoot, directory)));
    const paths = new Set([...expected.keys(), ...generated.keys()]);
    const mismatches = [...paths].filter(
      (path) =>
        !expected.has(path) ||
        !generated.has(path) ||
        !expected.get(path).equals(generated.get(path)),
    );
    if (mismatches.length > 0) {
      throw new Error(
        `Generated contract output is stale: ${mismatches.join(", ")}. Run npm run contracts:generate.`,
      );
    }
  }
} finally {
  rmSync(tempRoot, { recursive: true, force: true });
}
