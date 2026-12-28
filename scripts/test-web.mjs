// Starts a separate copy of the system, tests the web app in a real browser, and removes it.
import { step, testProject } from "./test-project.mjs";

const { settings, compose, output, run } = testProject("swift-lab-web-test");

await run(async () => {
  step("Start the web app, the core and the mailbox");
  compose(["--profile", "test", "build", "test-web"], { quiet: true });
  compose(["up", "--build", "--detach", "--wait", "web", "mailpit", "redis"]);

  step("Create one workspace for each screen size");
  for (const size of ["phone", "laptop"])
    output([
      ...["exec", "-T", "core", "operator", "create-workspace"],
      ...["-operator", settings.OPERATOR_IDS],
      ...["-name", `SYNTHETIC Foods ${size}`],
      ...["-address", `synthetic-${size}`],
      ...["-industry", "Food", "-country", "NG", "-data-region", "local"],
      ...["-monthly-tokens", "1000", "-admin-name", "Synthetic Admin"],
      ...["-admin-email", `admin@${size}.example.test`],
    ]);

  step("Browser tests");
  compose(["run", "--rm", "--no-deps", "test-web"]);
});
