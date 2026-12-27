// A separate copy of the system with throwaway settings, for the tests that need one.
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import { newSettings } from "./dev-settings.mjs";

const root = fileURLToPath(new URL("..", import.meta.url));

export function step(name) {
  console.log(`\n==> ${name}`);
}

export function testProject(name) {
  const settings = newSettings();
  const environment = { ...process.env, ...settings };
  const project = [
    "compose",
    "--project-name",
    name,
    "-f",
    "deploy/docker-compose.yml",
    "-f",
    "deploy/docker-compose.test.yml",
  ];

  function docker(args, { allowFailure = false, quiet = false } = {}) {
    const result = spawnSync("docker", args, {
      cwd: root,
      env: environment,
      encoding: "utf8",
      maxBuffer: 64 * 1024 * 1024,
      stdio: quiet ? "pipe" : "inherit",
    });
    if (result.error) throw result.error;
    if (result.status !== 0 && !allowFailure)
      throw new Error(
        `docker ${args.join(" ")} failed.\n${result.stderr ?? ""}`.trim(),
      );
    return result;
  }
  const compose = (args, options) => docker([...project, ...args], options);
  const output = (args) => compose(args, { quiet: true }).stdout.trim();
  const remove = () =>
    compose(
      [
        "--profile",
        "test",
        "down",
        "--volumes",
        "--remove-orphans",
        "--rmi",
        "local",
      ],
      { allowFailure: true, quiet: true },
    );

  // Runs the test, always removes the copy, and ends this script with the result.
  async function run(test) {
    let failed = false;
    remove();
    try {
      await test();
    } catch (error) {
      failed = true;
      compose(["--profile", "test", "ps", "--all"], { allowFailure: true });
      compose(["--profile", "test", "logs", "--tail", "20"], {
        allowFailure: true,
      });
      console.error(`\n${error.message}`);
    } finally {
      remove();
    }
    process.exit(failed ? 1 : 0);
  }

  return { settings, docker, compose, output, run };
}
