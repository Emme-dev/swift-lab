import { join } from "node:path";

export function outputPath(relativePath) {
  return join(process.env.CONTRACTS_OUTPUT_ROOT ?? ".", relativePath);
}
