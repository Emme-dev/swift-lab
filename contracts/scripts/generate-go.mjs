import { mkdirSync, readdirSync } from "node:fs";
import { basename, dirname, extname, join } from "node:path";
import { spawnSync } from "node:child_process";
import { outputPath } from "./paths.mjs";

const run = (command, args) => {
  const result = spawnSync(command, args, {
    stdio: "inherit",
    shell: process.platform === "win32",
  });
  if (result.error) throw result.error;
  if (result.status !== 0) process.exit(result.status ?? 1);
};
const names = (dir) =>
  readdirSync(dir).filter((name) => /\.(json|ya?ml)$/i.test(name));

for (const file of names("contracts/openapi")) {
  const source = join("contracts/openapi", file);
  const output = outputPath(
    join(
      "services/core/internal/generated",
      `${basename(file, extname(file))}.go`,
    ),
  );
  mkdirSync(dirname(output), { recursive: true });
  run("go", [
    "run",
    "github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.4.1",
    "-generate",
    "types",
    "-package",
    "contract",
    "-o",
    output,
    source,
  ]);
}
for (const file of names("contracts/json-schema")) {
  const output = outputPath(
    join(
      "services/core/internal/generated",
      `${basename(file, extname(file))}.go`,
    ),
  );
  mkdirSync(dirname(output), { recursive: true });
  run("npx", [
    "--yes",
    "quicktype@23.2.6",
    "--src",
    join("contracts/json-schema", file),
    "--lang",
    "go",
    "--package",
    "contract",
    "--out",
    output,
  ]);
}
