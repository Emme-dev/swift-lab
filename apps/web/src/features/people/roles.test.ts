import { expect, test } from "vitest";
import { nameRoles, sameRoles, toAssignments, toRoleValues } from "./roles";

const sales = "00000000-0000-4000-8000-00000000000a";
const finance = "00000000-0000-4000-8000-00000000000b";

test("roles survive a form that nobody changed", () => {
  for (const [managed, scope] of [
    [[{ role: "manager", departmentId: sales }], "own"],
    [[{ role: "manager" }], "all"],
    [[{ role: "manager", departmentId: finance }], "held"],
    [
      [
        { role: "manager", departmentId: sales },
        { role: "manager", departmentId: finance },
      ],
      "held",
    ],
  ] as const) {
    const roles = [{ role: "staff" as const }, ...managed];
    const values = toRoleValues({ roles, departmentId: sales });
    expect(values.managerScope).toBe(scope);
    expect(sameRoles(toAssignments(values, roles), roles)).toBe(true);
  }
});

test("a manager sees all departments only when that is chosen", () => {
  const values = { roles: "staff,manager", managerScope: "own" };
  expect(toAssignments({ ...values, departmentId: sales })).toEqual([
    { role: "manager", departmentId: sales },
    { role: "staff" },
  ]);
  expect(() => toAssignments({ ...values, departmentId: "" })).toThrow(
    /all departments/,
  );
  expect(
    toAssignments({ ...values, departmentId: "", managerScope: "all" }),
  ).toContainEqual({ role: "manager" });
  // The department matters to nobody else.
  expect(
    toAssignments({ ...values, roles: "staff", departmentId: "" }),
  ).toEqual([{ role: "staff" }]);
});

test("each role is named once", () => {
  expect(
    nameRoles([
      { role: "manager", departmentId: sales },
      { role: "manager", departmentId: finance },
      { role: "staff" },
    ]),
  ).toBe("Manager, Staff");
  expect(nameRoles([])).toBe("No role");
});
