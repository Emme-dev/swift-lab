import { mkdirSync, readdirSync } from "node:fs";
import { basename, dirname, extname, join } from "node:path";
import { spawnSync } from "node:child_process";
import { outputPath } from "./paths.mjs";

const run = (args) => {
  const result = spawnSync(
    "python",
    ["-m", "datamodel_code_generator", ...args],
    {
      stdio: "inherit",
      shell: process.platform === "win32",
    },
  );
  if (result.error) throw result.error;
  if (result.status !== 0) process.exit(result.status ?? 1);
};
const names = (dir) =>
  readdirSync(dir).filter((name) => /\.(json|ya?ml)$/i.test(name));

for (const file of names("contracts/openapi")) {
  const output = outputPath(
    join(
      "services/intelligence/src/swift_lab_intelligence/generated",
      `${basename(file, extname(file))}.py`,
    ),
  );
  mkdirSync(dirname(output), { recursive: true });
  run([
    "--input",
    join("contracts/openapi", file),
    "--input-file-type",
    "openapi",
    "--output",
    output,
  ]);
}
for (const file of names("contracts/json-schema")) {
  const output = outputPath(
    join(
      "services/intelligence/src/swift_lab_intelligence/generated",
      `${basename(file, extname(file))}.py`,
    ),
  );
  mkdirSync(dirname(output), { recursive: true });
  run([
    "--input",
    join("contracts/json-schema", file),
    "--input-file-type",
    "jsonschema",
    "--output",
    output,
  ]);
}
