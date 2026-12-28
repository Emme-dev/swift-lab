import type { Schemas } from "@/lib/api-client";
import { problemWith } from "@/lib/form-parts";
import { fill } from "@/lib/messages";
import { work } from "../../../messages/en-work";

type User = Schemas["User"];
type RoleAssignment = Schemas["RoleAssignment"];

/** The roles that staff can have, in the order in which they are shown. */
export const staffRoles = [
  "tenant_admin",
  "process_owner",
  "builder",
  "manager",
  "staff",
] as const;

/** What a form holds about roles. Forms hold text only, so `roles` is a list with commas. */
export type RoleValues = {
  departmentId: string;
  roles: string;
  /** Which processes a manager sees: their department's, all, or what was set before. */
  managerScope: string;
};

export const splitRoles = (roles: string): string[] =>
  roles.split(",").filter(Boolean);

const isManager = ({ role }: RoleAssignment) => role === "manager";

export function toRoleValues(
  user: Pick<User, "roles" | "departmentId">,
): RoleValues {
  const managed = user.roles.filter(isManager);
  let managerScope = "own";
  if (managed.some(({ departmentId }) => !departmentId)) managerScope = "all";
  // The core allows a manager of several departments, which must not be lost here.
  else if (
    managed.some(({ departmentId }) => departmentId !== user.departmentId)
  )
    managerScope = "held";
  return {
    departmentId: user.departmentId ?? "",
    roles: staffRoles
      .filter((name) => user.roles.some(({ role }) => role === name))
      .join(","),
    managerScope,
  };
}

/** The roles to send. `held` is what the person has now. */
export function toAssignments(
  { roles, departmentId, managerScope }: RoleValues,
  held: readonly RoleAssignment[] = [],
): RoleAssignment[] {
  const chosen = splitRoles(roles);
  return staffRoles.flatMap((role): RoleAssignment[] => {
    if (!chosen.includes(role)) return [];
    if (role !== "manager" || managerScope === "all") return [{ role }];
    if (managerScope === "held") return held.filter(isManager);
    if (!departmentId)
      throw problemWith("managerScope", work.roles.scopeProblem);
    return [{ role, departmentId }];
  });
}

const inOneText = (roles: readonly RoleAssignment[]) =>
  roles
    .map(({ role, departmentId = "" }) => `${role} ${departmentId}`)
    .sort()
    .join();

export const sameRoles = (
  one: readonly RoleAssignment[],
  other: readonly RoleAssignment[],
): boolean => inOneText(one) === inOneText(other);

/** For example "Tenant admin, Manager". */
export const nameRoles = (roles: readonly RoleAssignment[]): string =>
  [...new Set(roles.map(({ role }) => work.roles[role]))].join(", ") ||
  work.roles.none;

export const nameScope = (department: string | undefined): string =>
  department
    ? fill(work.roles.scopeOwn, { department })
    : work.roles.scopeOwnUnknown;
