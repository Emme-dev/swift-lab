import Ajv2020, { type ValidateFunction } from "ajv/dist/2020";
import addFormats from "ajv-formats";

const contracts = "/workspace/contracts";

export async function loadSchema(name: string): Promise<ValidateFunction> {
  const ajv = new Ajv2020({ strict: true, strictRequired: false });
  addFormats(ajv);
  return ajv.compile(
    await Bun.file(`${contracts}/json-schema/${name}.json`).json(),
  );
}

export async function loadSample(
  name: string,
): Promise<Record<string, unknown>> {
  return Bun.file(`${contracts}/samples/${name}.json`).json();
}
