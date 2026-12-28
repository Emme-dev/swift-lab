import { tokenDefaults } from "@astryxdesign/core/theme";
import { expect, test } from "vitest";
import { swiftLabTheme as built } from "./swift-lab";
import { swiftLabTheme as source } from "./swiftLabTheme";

test("the built theme matches its source", () => {
  // If this fails, run "npm run theme:build" and hand over the result with the change.
  expect(built.tokens).toEqual(source.tokens);
  expect(built.components).toEqual(source.components);
});

test("no default colour of Astryx is left", () => {
  const colours = Object.keys(tokenDefaults).filter((name) =>
    /^--(color|shadow)-/.test(name),
  );
  expect(colours.length).toBeGreaterThan(100);
  expect(colours.filter((name) => !(name in source.tokens))).toEqual([]);
});
