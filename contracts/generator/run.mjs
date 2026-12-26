// Runs inside the generator container: reads /contracts and writes every service's types to /out.
import { mkdirSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { spawnSync } from "node:child_process";
import { basename, dirname, join, relative } from "node:path";
import { loadTargets } from "/contracts/scripts/targets.mjs";

const HEADER =
  "Code generated from contracts/ by contracts/generator. DO NOT EDIT.";
const bin = (name) => `/generator/node_modules/.bin/${name}`;
const work = mkdtempSync("/tmp/contracts-");

function run(command, args) {
  const result = spawnSync(command, args, { encoding: "utf8" });
  if (result.error) throw result.error;
  if (result.status !== 0) {
    throw new Error(
      `${basename(command)} failed:\n${result.stdout}${result.stderr}`,
    );
  }
  return result.stdout;
}

function write(path, content) {
  mkdirSync(dirname(path), { recursive: true });
  writeFileSync(path, content.replaceAll("\r\n", "\n").trimEnd() + "\n");
}

const words = (file) => basename(file, ".json").split(/[^a-zA-Z0-9]+/);
const pascal = (file) =>
  words(file)
    .map((word) => word[0].toUpperCase() + word.slice(1))
    .join("");

// The tools name types after file names and cannot follow our web-style IDs, so they get a
// copy with plain names and local references.
function prepareSchema(file, simplify = (value) => value) {
  const schema = JSON.parse(
    readFileSync(join("/contracts", file), "utf8"),
    (key, value) =>
      key === "$ref" && typeof value === "string"
        ? value.replace(
            /^([^#]+\.json)/,
            (match) => `${pascal(match)}.schema.json`,
          )
        : simplify(value),
  );
  delete schema.$id;
  const path = join(work, `${pascal(file)}.schema.json`);
  writeFileSync(path, JSON.stringify(schema));
  return path;
}

// quicktype handles only text constants, and types cannot express conditions. Both are still
// checked at run time against the contract itself.
function simplifyForQuicktype(value) {
  if (typeof value !== "object" || value === null || Array.isArray(value))
    return value;
  const { if: _if, then: _then, else: _else, ...rest } = value;
  if (typeof rest.const === "number" || typeof rest.const === "boolean") {
    const type = typeof rest.const === "number" ? "integer" : "boolean";
    delete rest.const;
    return { ...rest, type };
  }
  return rest;
}

const allowsNull = (file) =>
  readFileSync(join("/contracts", file), "utf8").includes('"null"');

// JSON carries dates as text, so TypeScript must not claim to receive Date objects.
function simplifyForTypeScript(value) {
  const simple = simplifyForQuicktype(value);
  if (/^date/.test(simple?.format)) delete simple.format;
  return simple;
}

function quicktype(files, language, simplify, options) {
  const sources = files.map((file) => prepareSchema(file, simplify));
  // With one source quicktype ignores the title, so name the type here.
  const topLevel =
    sources.length === 1
      ? [
          "--top-level",
          pascal(JSON.parse(readFileSync(sources[0], "utf8")).title),
        ]
      : [];
  return run(bin("quicktype"), [
    ...topLevel,
    "--src-lang",
    "schema",
    "--lang",
    language,
    ...options,
    ...sources.flatMap((source) => ["--src", source]),
  ]);
}

const generate = {
  go(output, openapi, schemas) {
    const goPackage = (name) =>
      `github.com/swift-lab/swift-lab/${relative("/out", output)}/${name}`;
    // Lets one contract use the shared types of another, such as the error shape.
    const imports = openapi
      .map(({ file, name }) => `  ./${basename(file)}: ${goPackage(name)}\n`)
      .join("");
    const unions = JSON.stringify(
      readFileSync("/generator/templates/union.tmpl", "utf8"),
    );
    for (const { file, name } of openapi) {
      const path = join(output, name, `${name}.gen.go`);
      mkdirSync(dirname(path), { recursive: true });
      const config = join(work, `${name}.yaml`);
      writeFileSync(
        config,
        `package: ${name}\ngenerate:\n  models: true\noutput: ${path}\noutput-options:\n  skip-prune: true\n  user-templates:\n    union.tmpl: ${unions}\nimport-mapping:\n${imports}`,
      );
      run("oapi-codegen", ["-config", config, join("/contracts", file)]);
      if (readFileSync(path, "utf8").includes("Nullable[")) {
        const template = readFileSync(
          "/generator/templates/nullable.go",
          "utf8",
        ).replace("package api", `package ${name}`);
        write(join(output, name, "nullable.gen.go"), template);
      }
    }
    if (schemas.length > 0) {
      const code = quicktype(schemas, "go", simplifyForQuicktype, [
        "--package",
        "schema",
      ]);
      // quicktype writes an unset choice of types as null, which no schema allows.
      if (schemas.some(allowsNull))
        throw new Error("The Go types cannot tell null from not sent.");
      const omitEmpty = code.replace(
        /(\*\S+\s+`json:"[^",]+)"`/g,
        '$1,omitempty"`',
      );
      write(
        join(output, "schema", "schema.gen.go"),
        `// ${HEADER}\n\n${omitEmpty.replace(/^[\s\S]*?(?=^package )/m, "")}`,
      );
    }
    run("gofmt", ["-w", output]);
  },

  typescript(output, openapi, schemas) {
    for (const { file, name } of openapi) {
      const path = join(work, `${name}.ts`);
      run(bin("openapi-typescript"), [join("/contracts", file), "-o", path]);
      write(
        join(output, `${name}.ts`),
        `// ${HEADER}\n\n${readFileSync(path, "utf8")}`,
      );
    }
    if (schemas.length > 0) {
      const code = quicktype(schemas, "typescript", simplifyForTypeScript, [
        "--just-types",
        "--prefer-unions",
      ]);
      const safe = code.replaceAll(
        "{ [key: string]: any }",
        "{ [key: string]: unknown }",
      );
      write(join(output, "schema.ts"), `// ${HEADER}\n\n${safe}`);
    }
  },

  python(output, openapi, schemas) {
    if (openapi.length > 0)
      throw new Error("No Python service uses an OpenAPI contract.");
    schemas.forEach((file) => prepareSchema(file));
    for (const file of schemas) {
      const path = join(output, `${words(file).join("_").toLowerCase()}.py`);
      mkdirSync(dirname(path), { recursive: true });
      run("datamodel-codegen", [
        "--input",
        prepareSchema(file),
        "--input-file-type",
        "jsonschema",
        "--output",
        path,
        "--output-model-type",
        "pydantic_v2.BaseModel",
        "--target-python-version",
        "3.12",
        "--class-name",
        pascal(file),
        "--use-annotated",
        "--enum-field-as-literal",
        "all",
        "--use-standard-collections",
        "--use-union-operator",
        "--use-title-as-name",
        "--keep-model-order",
        "--disable-timestamp",
        "--custom-file-header",
        `# ${HEADER}`,
        "--formatters",
        "ruff-format",
        "ruff-check",
      ]);
    }
    write(join(output, "__init__.py"), `# ${HEADER}`);
    run("ruff", ["check", "--no-cache", "--select", "I", "--fix", output]);
    run("ruff", ["format", "--no-cache", "--line-length", "100", output]);
  },
};

const targets = loadTargets("/contracts");
for (const [service, { language, output }] of Object.entries(
  targets.services,
)) {
  const files = Object.keys(targets.contracts)
    .filter((file) => targets.contracts[file].for.includes(service))
    .sort();
  generate[language](
    join("/out", output),
    files
      .filter((file) => file.startsWith("openapi/"))
      .map((file) => ({ file, name: targets.contracts[file].name })),
    files.filter((file) => file.startsWith("json-schema/")),
  );
}
