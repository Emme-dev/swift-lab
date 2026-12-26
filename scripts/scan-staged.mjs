// Runs before every commit. Refuses .env files, office documents and secrets.
// The hook is switched on by "npm install" in the repository root.
import { spawnSync } from "node:child_process";
import { basename } from "node:path";

// gitleaks 8.30.1
const image =
  "zricethezav/gitleaks@sha256:c00b6bd0aeb3071cbcb79009cb16a60dd9e0a7c60e2be9ab65d25e6bc8abbb7f";

const leaksFound = 3;

function git(...args) {
  const result = spawnSync("git", args, { encoding: "utf8" });
  if (result.error) throw result.error;
  if (result.status !== 0) throw new Error(result.stderr);
  return result.stdout;
}

function refuse(message) {
  console.error(`Commit refused. ${message}`);
  process.exit(1);
}

const staged = git("diff", "--cached", "--name-only", "--diff-filter=d", "-z")
  .split("\0")
  .filter(Boolean);

const envFiles = staged.filter((path) => {
  const name = basename(path).toLowerCase();
  return /^\.env(\..+)?$|\.env$/.test(name) && name !== ".env.example";
});
if (envFiles.length > 0)
  refuse(`Environment files stay on this computer: ${envFiles.join(", ")}`);

const documents = staged.filter(
  (path) =>
    /\.(pdf|docx?|xlsx?|pptx?|odt|ods)$/i.test(path) &&
    !path.startsWith("tests/fixtures/"),
);
if (documents.length > 0)
  refuse(
    `Only synthetic documents in tests/fixtures/ may be committed: ${documents.join(", ")}`,
  );

if (staged.length > 0) {
  const root = git("rev-parse", "--show-toplevel").trim();
  const scan = spawnSync(
    "docker",
    [
      "run",
      "--rm",
      "--network",
      "none",
      "--volume",
      `${root}:/repo:ro`,
      image,
      "git",
      "/repo",
      "--staged",
      "--pre-commit",
      "--redact",
      "--no-banner",
      "--verbose",
      "--exit-code",
      String(leaksFound),
    ],
    { stdio: "inherit" },
  );
  if (scan.status === leaksFound)
    refuse("The secret scan found a possible secret.");
  if (scan.error || scan.status !== 0)
    refuse("The secret scan could not run. Start Docker and try again.");
}
