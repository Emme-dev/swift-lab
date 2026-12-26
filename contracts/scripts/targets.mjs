// Reads contracts/targets.json and refuses any set-up that breaks payment isolation.
import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";

// Who may get each kind of payment contract. "finance" is the part of the public API that only
// Finance and admins use. "internal" is everything between the core and the payment service.
const ALLOWED_SERVICES = {
  internal: ["core", "payments"],
  finance: ["core", "web"],
};

// Words of the payment service's own data. They may appear only in internal payment contracts. Status labels
// such as "payment_confirmation" and the "isPayment" marker are not payment data.
export const INTERNAL_PAYMENT_WORDS =
  /payment[-_]?(?:request|transaction|link|method)|payment\.status|events\.domain\.payment|manual[-_]?transaction|provider[-_]?(?:reference|transaction|account|secret|amount)|checkout[-_]?(?:link|session)|paid[-_]?kobo|payer[-_]?email/i;

// Finance's screens and business amounts are for people. Services listed here must not see them.
export const NO_AMOUNT_SERVICES = ["intelligence", "realtime"];
const PEOPLE_ONLY_WORDS =
  /payment[-_]?(?:proof|mismatch|provider)|manual[-_]?(?:payment|reference)|paystack|opay|checkout[-_]?url|payment[-_]?status|quote[-_]?total|invoice[-_]?amount|amount[-_]?(?:due|paid)|business[-_]?amount/i;

export function findPaymentWord(service, text) {
  const word = text.match(INTERNAL_PAYMENT_WORDS)?.[0];
  if (word || !NO_AMOUNT_SERVICES.includes(service)) return word;
  return text.match(PEOPLE_ONLY_WORDS)?.[0];
}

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
    const allowed = ALLOWED_SERVICES[contract.payment];
    if (contract.payment && !allowed) {
      problems.push(
        `${file} has an unknown payment kind: ${contract.payment}.`,
      );
      continue;
    }
    const outside = allowed
      ? contract.for.filter((service) => !allowed.includes(service))
      : [];
    if (outside.length > 0)
      problems.push(
        `Payment isolation: ${file} is a payment contract and cannot be generated for ${outside.join(", ")}.`,
      );
    if (contract.payment === "internal") continue;
    const text = read(file);
    const hits = new Map();
    for (const service of contract.for) {
      const word = findPaymentWord(service, text);
      if (word) hits.set(word, [...(hits.get(word) ?? []), service]);
    }
    for (const [word, found] of hits)
      problems.push(
        `Payment isolation: ${file} contains "${word}", which must not reach ${found.join(", ")}.`,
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
