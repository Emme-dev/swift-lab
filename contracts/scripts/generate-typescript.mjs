import { mkdirSync, readdirSync } from "node:fs";
import { basename, dirname, extname, join } from "node:path";
import { spawnSync } from "node:child_process";
import { outputPath } from "./paths.mjs";

const run = (args) => {
  const result = spawnSync("npx", args, {
    stdio: "inherit",
    shell: process.platform === "win32",
  });
  if (result.error) throw result.error;
  if (result.status !== 0) process.exit(result.status ?? 1);
};
const names = (dir) =>
  readdirSync(dir).filter((name) => /\.(json|ya?ml)$/i.test(name));

for (const file of names("contracts/openapi")) {
  const output = outputPath(
    join(
      "apps/web/src/generated/contracts",
      `${basename(file, extname(file))}.ts`,
    ),
  );
  mkdirSync(dirname(output), { recursive: true });
  run([
    "--yes",
    "openapi-typescript@7.9.1",
    join("contracts/openapi", file),
    "-o",
    output,
  ]);
}
for (const file of names("contracts/json-schema")) {
  const output = outputPath(
    join(
      "apps/web/src/generated/contracts",
      `${basename(file, extname(file))}.ts`,
    ),
  );
  mkdirSync(dirname(output), { recursive: true });
  run([
    "--yes",
    "quicktype@23.2.6",
    "--src",
    join("contracts/json-schema", file),
    "--lang",
    "typescript",
    "--out",
    output,
  ]);
}
