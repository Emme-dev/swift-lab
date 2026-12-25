import { spawnSync } from "node:child_process";

const generators = [
  "generate-go.mjs",
  "generate-python.mjs",
  "generate-typescript.mjs",
];
for (const generator of generators) {
  const result = spawnSync("node", [`contracts/scripts/${generator}`], {
    stdio: "inherit",
  });
  if (result.error) throw result.error;
  if (result.status !== 0) process.exit(result.status ?? 1);
}
