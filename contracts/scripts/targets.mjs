// Reads contracts/targets.json and refuses any set-up that breaks payment isolation.
import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";

export const PAYMENT_SERVICES = ["core", "payments"];

// Words that only appear in contracts about payment data. Status labels such as
// "payment_confirmation" and the "isPayment" marker are not payment data.
export const PAYMENT_WORDS =
  /paystack|opay|checkout[-_]?(?:url|link|session)|payment[-_]?(?:request|proof|status|mismatch|provider|transaction|link|method)|payment\.status|events\.domain\.payment|manual[-_]?(?:payment|transaction)|amount[-_]?paid|paid[-_]?kobo|payer[-_]?email/i;

export function listContracts(root) {
  const walk = (directory) =>
    readdirSync(join(root, directory), { withFileTypes: true }).flatMap(
      (entry) => {
        const path = `${directory}/${entry.name}`;
        if (entry.isDirectory()) return walk(path);
        return /\.(json|ya?ml)$/i.test(entry.name) ? [path] : [];
      },
    );
  return [...walk("openapi"), ...walk("json-schema")].sort();
}

export function validateTargets(targets, files, read) {
  const problems = [];
  const listed = Object.keys(targets.contracts);
  for (const file of files) {
    if (!listed.includes(file))
      problems.push(`${file} has no entry in contracts/targets.json.`);
  }
  for (const file of listed) {
    const contract = targets.contracts[file];
    if (!files.includes(file)) {
      problems.push(`${file} is in contracts/targets.json but does not exist.`);
      continue;
    }
    for (const service of contract.for) {
      if (!targets.services[service])
        problems.push(`${file} names an unknown service: ${service}.`);
    }
    const outside = contract.for.filter(
      (service) => !PAYMENT_SERVICES.includes(service),
    );
    const word = read(file).match(PAYMENT_WORDS)?.[0];
    if (contract.payment && outside.length > 0)
      problems.push(
        `Payment isolation: ${file} is a payment contract and cannot be generated for ${outside.join(", ")}.`,
      );
    if (!contract.payment && word)
      problems.push(
        `Payment isolation: ${file} contains "${word}". Move it to a payment contract.`,
      );
  }
  return problems;
}

export function loadTargets(root) {
  const targets = JSON.parse(readFileSync(join(root, "targets.json"), "utf8"));
  const problems = validateTargets(targets, listContracts(root), (file) =>
    readFileSync(join(root, file), "utf8"),
  );
  if (problems.length > 0) throw new Error(problems.join("\n"));
  return targets;
}
