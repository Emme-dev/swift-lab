import { readFileSync } from "node:fs";
import Ajv2020 from "ajv/dist/2020";
import addFormats from "ajv-formats";
import { expect, test } from "vitest";

const read = (path: string): Record<string, unknown> =>
  JSON.parse(readFileSync(`/workspace/contracts/${path}`, "utf8"));

test("the sample Blueprint matches the contract", () => {
  const ajv = new Ajv2020({ strict: true, strictRequired: false });
  addFormats(ajv);
  const validate = ajv.compile(read("json-schema/blueprint.json"));
  const blueprint = read("samples/blueprint-order-to-cash.json");
  expect(validate(blueprint), JSON.stringify(validate.errors)).toBe(true);
  expect(validate({ ...blueprint, unexpected: true })).toBe(false);
  expect(validate({ ...blueprint, schemaVersion: "9.0" })).toBe(false);
});
