// Fails the build when payment types reach a service that must never see payment data.
import { readdirSync, readFileSync } from "node:fs";
import { extname, join } from "node:path";
import { findPaymentWord } from "./targets.mjs";

export const CHECKED_DIRECTORIES = {
  "services/intelligence": "intelligence",
  "services/realtime": "realtime",
  "apps/web": "web",
};
const SKIPPED = new Set(["node_modules", ".next", ".venv", "__pycache__"]);
const CODE = new Set([
  ".py",
  ".ts",
  ".tsx",
  ".js",
  ".jsx",
  ".mjs",
  ".cjs",
  ".json",
  ".yaml",
  ".yml",
  ".toml",
]);

function typeNames(file, text) {
  if (file.endsWith(".json")) {
    const schema = JSON.parse(text);
    const title = (schema.title ?? "").replace(/[^a-zA-Z0-9]/g, "");
    return [title, ...Object.keys(schema.$defs ?? {})].filter(Boolean);
  }
  const schemas = text.split(/^ {2}schemas:\s*$/m)[1] ?? "";
  const section = schemas.split(/^ {0,2}\S/m)[0];
  return [...section.matchAll(/^ {4}(\w+):/gm)].map((match) => match[1]);
}

// Names from payment contracts that this service does not get. Names it also gets from another
// contract, such as an error shape, are left out.
export function paymentTypeNames(contracts, read, service) {
  const collect = (keep) =>
    Object.values(contracts).flatMap((contract, index) =>
      keep(contract) ? texts[index] : [],
    );
  const texts = Object.keys(contracts).map((file) =>
    typeNames(file, read(file)),
  );
  const isHidden = ({ payment, for: services }) =>
    Boolean(payment) && !services.includes(service);
  const known = new Set(collect((contract) => !isHidden(contract)));
  return [...new Set(collect(isHidden))]
    .filter((name) => !known.has(name))
    .sort();
}

export function findPaymentTypes(files, names) {
  const declared = names.length
    ? new RegExp(`\\b(?:${names.join("|")})\\b`)
    : undefined;
  return files.flatMap(({ path, text, service }) =>
    text.split("\n").flatMap((line, index) => {
      const word =
        findPaymentWord(service, line) ??
        (declared && line.match(declared)?.[0]);
      return word ? [`${path}:${index + 1} contains "${word}"`] : [];
    }),
  );
}

function codeFiles(root, directory) {
  return readdirSync(join(root, directory), { withFileTypes: true }).flatMap(
    (entry) => {
      const path = `${directory}/${entry.name}`;
      if (entry.isDirectory())
        return SKIPPED.has(entry.name) ? [] : codeFiles(root, path);
      const isLock = /lock/.test(entry.name);
      return CODE.has(extname(entry.name)) && !isLock
        ? [{ path, text: readFileSync(join(root, path), "utf8") }]
        : [];
    },
  );
}

export function checkIsolation(root, targets) {
  const read = (file) => readFileSync(join(root, "contracts", file), "utf8");
  const results = Object.entries(CHECKED_DIRECTORIES).map(
    ([directory, service]) => {
      const names = paymentTypeNames(targets.contracts, read, service);
      const files = codeFiles(root, directory).map((file) => ({
        ...file,
        service,
      }));
      return {
        summary: `${service} (${files.length} files, ${names.length} type names)`,
        problems: findPaymentTypes(files, names),
      };
    },
  );
  const problems = results.flatMap((result) => result.problems);
  if (problems.length > 0)
    throw new Error(
      `Payment isolation: these words or types must not appear here. See docs/ARCHITECTURE.md section 12.\n${problems.join("\n")}`,
    );
  return results.map((result) => result.summary);
}
