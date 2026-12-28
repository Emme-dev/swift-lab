import { expect, test } from "vitest";
import { readProblem } from "@/features/sign-in/problems";
import { areaOf, startArea } from "@/features/session/session";
import { currentDestination } from "@/features/shell/destinations";
import { toThemeMode, toWorkspace } from "./choices";
import { fill, messages } from "./messages";
import { ownPath } from "./return-path";

test("only paths on our own site are followed", () => {
  for (const path of ["/", "/admin", "/app/a?b=c&d=%2F#e"])
    expect(ownPath(path)).toBe(path);
  for (const address of [
    ...[undefined, null, "", "admin", "https://other.example.test"],
    ...["//other.example.test", "/\\other.example.test", "\\\\other"],
    ...["/\t/other.example.test", "/\n//other.example.test"],
    ...["/.//other.example.test", "/a/..//other.example.test"],
    ...["javascript:alert(1)", " /admin"],
  ])
    expect(ownPath(address), String(address)).toBeUndefined();
});

test("remembered choices are checked before use", () => {
  expect(toThemeMode("dark")).toBe("dark");
  expect(toThemeMode('dark" onload="x')).toBe("system");
  expect(toWorkspace("acme-foods")).toBe("acme-foods");
  for (const value of [undefined, "", "ab", "Acme", "a b c", "<b>acme</b>"])
    expect(toWorkspace(value)).toBe("");
});

test("messages are filled in, and unknown places stay visible", () => {
  expect(fill("Join {company}", { company: "{email}" })).toBe("Join {email}");
  expect(fill("{a} and {b}", { a: 1 })).toBe("1 and {b}");
});

test("only known problems and real references reach the page", () => {
  const reference = "0f8b1c1e-6f0e-4b0e-9d55-2f6f0c0d9a11";
  expect(readProblem(undefined, reference)).toBeUndefined();
  expect(readProblem("link_not_valid", reference)).toEqual({
    message: messages.errors.linkNotValid,
    reference: undefined,
  });
  expect(readProblem("internal_error", reference)?.reference).toBe(reference);
  for (const problem of ["toString", "__proto__", "Call us"])
    expect(readProblem(problem, "Call us")).toEqual({
      message: messages.errors.unexpected,
      reference: undefined,
    });
});

test("the start page opens the last area that is still allowed", () => {
  expect(startArea(["workspace", "admin"], "admin")).toBe("admin");
  expect(startArea(["workspace"], "admin")).toBe("workspace");
  expect(startArea(["portal"], undefined)).toBe("portal");
  expect(startArea([], "admin")).toBeUndefined();
});

test("an address belongs to one area and one destination", () => {
  expect(areaOf("/admin/departments")).toBe("admin");
  expect(areaOf("/administrator")).toBeUndefined();
  expect(areaOf("/")).toBeUndefined();
  expect(currentDestination("admin", "/admin/x")?.path).toBe("/admin");
  expect(currentDestination("admin", "/administrator")).toBeUndefined();
});
