import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { completeSettings, newSettings } from "./dev-settings.mjs";

test("only missing and empty settings are filled in", () => {
  const { text, added } = completeSettings("PORT=\nA=kept\r\nB=\r\nC= ", {
    A: "new",
    B: "new",
    C: "new",
    D: "new",
  });
  assert.equal(text, "PORT=\nA=kept\r\nB=new\r\nC=new\nD=new\n");
  assert.deepEqual(added, ["B", "C", "D"]);
});

test("the template names every generated setting", () => {
  const template = readFileSync(
    new URL("../deploy/.env.example", import.meta.url),
    "utf8",
  );
  for (const name of Object.keys(newSettings()))
    assert.match(template, new RegExp(`^${name}=$`, "m"));
});
