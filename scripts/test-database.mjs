// Runs every migration up and down on a new database, and tests who can reach what in it.
import { readdirSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { step, testProject } from "./test-project.mjs";

const { compose, output, run } = testProject("swift-lab-test-database");

const files = (folder, ending) =>
  readdirSync(
    fileURLToPath(new URL(`../services/${folder}`, import.meta.url)),
  ).filter((name) => name.endsWith(ending)).length;
const golang = (direction) => [
  "sh",
  "-c",
  `migrate -path /migrations -database "$MIGRATION_DATABASE_URL" ${direction} 1`,
];

// In the order in which a release runs them.
const services = [
  {
    name: "migrate-core",
    count: files("core/migrations", ".up.sql"),
    up: golang("up"),
    down: golang("down"),
  },
  {
    name: "migrate-intelligence",
    count: files("intelligence/migrations/versions", ".py"),
    up: ["alembic", "upgrade", "+1"],
    down: ["alembic", "downgrade", "-1"],
  },
  {
    name: "migrate-payments",
    count: files("payments/migrations", ".up.sql"),
    up: golang("up"),
    down: golang("down"),
  },
];

const migrate = (service, direction) =>
  output(["run", "--rm", "--no-deps", service.name, ...service[direction]]);
const inDatabase = (command) =>
  output([
    "exec",
    "-T",
    "postgres",
    "sh",
    "-c",
    `PGPASSWORD="$POSTGRES_PASSWORD" ${command}`,
  ]);
const query = (sql) => inDatabase(`psql -U postgres -d swiftlab -Atc "${sql}"`);

// Everything that defines the database: tables, functions, policies and rights. The migration
// tools keep their own version tables. Newer versions of pg_dump add a line with a random word.
const definition = () =>
  inDatabase(
    "pg_dump -U postgres --schema-only -T '*.schema_migrations' -T '*.alembic_version' swiftlab",
  ).replace(/^\\(un)?restrict .*$/gm, "");

function expectDefinition(want, when) {
  const got = definition();
  if (got === want) return;
  const lines = (text) => text.split("\n").filter((line) => line.trim());
  const missing = lines(want).filter((line) => !lines(got).includes(line));
  const extra = lines(got).filter((line) => !lines(want).includes(line));
  throw new Error(
    [
      `${when}, the database differs from before.`,
      ...missing.map((line) => `- ${line}`),
      ...extra.map((line) => `+ ${line}`),
    ].join("\n"),
  );
}

await run(async () => {
  step("Start an empty database");
  compose(["--profile", "test", "build", ...services.map((s) => s.name)], {
    quiet: true,
  });
  compose(["--profile", "test", "build", "test-database"], { quiet: true });
  compose(["--profile", "test", "build", "test-intelligence-database"], {
    quiet: true,
  });
  compose(["up", "--detach", "--wait", "postgres", "redis"], { quiet: true });

  step("Run every migration, one at a time");
  const before = new Map();
  for (const service of services) {
    before.set(service, []);
    for (let version = 0; version < service.count; version++) {
      before.get(service).push(definition());
      migrate(service, "up");
    }
    console.log(`${service.name}: ${service.count}`);
  }
  const latest = definition();

  step("Tenant isolation and rights");
  compose(["run", "--rm", "--no-deps", "test-database"]);
  compose(["run", "--rm", "--no-deps", "test-intelligence-database"]);
  expectDefinition(latest, "After the tests");

  // The tests leave two tenants behind, so each migration below meets a database that is in use.
  step("Undo and repeat every migration on a database with rows");
  if (Number(query("SELECT count(*) FROM core.tenants")) < 2)
    throw new Error("The tests left no tenants, so there are no rows to meet.");
  for (const service of services.toReversed()) {
    for (const previous of before.get(service).toReversed()) {
      const current = definition();
      migrate(service, "down");
      expectDefinition(previous, `${service.name}: after undoing a migration`);
      migrate(service, "up");
      expectDefinition(current, `${service.name}: after repeating a migration`);
      migrate(service, "down");
    }
    console.log(`${service.name}: ${service.count}`);
  }
});
