"use client";

import {
  CheckboxList,
  CheckboxListItem,
} from "@astryxdesign/core/CheckboxList";
import { RadioList, RadioListItem } from "@astryxdesign/core/RadioList";
import { Text } from "@astryxdesign/core/Text";
import type { Schemas } from "@/lib/api-client";
import { fill } from "@/lib/messages";
import { Select } from "@/lib/select";
import { toOptions } from "@/lib/lists";
import { work } from "../../../messages/en-work";
import type { Department } from "./queries";
import { nameScope, splitRoles, staffRoles, type RoleValues } from "./roles";
import styles from "./role-fields.module.css";

interface FieldValues {
  id: string;
  value: string;
  onChange: (value: string) => void;
  onBlur: () => void;
  status?: { type: "error"; message: string };
}
const { roles: text } = work;

/** The department and the roles of a person, for inviting and for changing them. */
export function RoleFields({
  field,
  departments,
  held = [],
}: Readonly<{
  field: (name: keyof RoleValues) => FieldValues;
  departments: Department[];
  /** The roles that the person has now. */
  held?: Schemas["User"]["roles"];
}>) {
  const department = field("departmentId");
  const roles = field("roles");
  const scope = field("managerScope");
  const nameOf = (id: string | undefined) =>
    departments.find((one) => one.id === id)?.name;
  const managed = held.flatMap(({ role, departmentId }) =>
    role === "manager" && departmentId ? [nameOf(departmentId) ?? ""] : [],
  );
  const canKeep = held.some(
    ({ role, departmentId }) =>
      role === "manager" && departmentId && departmentId !== department.value,
  );
  return (
    <>
      <Select
        {...department}
        label={work.users.department}
        emptyText={work.users.noDepartment}
        isOptional
        options={toOptions(departments)}
      />
      {/* The list of problems above a form leads here. */}
      <div id={roles.id} tabIndex={-1} className={styles.group}>
        <CheckboxList
          label={text.label}
          value={splitRoles(roles.value)}
          onChange={(chosen) => roles.onChange(chosen.join(","))}
          status={roles.status}
          width="100%"
        >
          {staffRoles.map((role) => (
            <CheckboxListItem
              key={role}
              value={role}
              label={text[role]}
              description={
                <Text type="supporting" color="secondary">
                  {text.about[role]}
                </Text>
              }
            />
          ))}
        </CheckboxList>
      </div>
      {splitRoles(roles.value).includes("manager") && (
        <div id={scope.id} tabIndex={-1} className={styles.group}>
          <RadioList
            label={text.scope}
            value={scope.value}
            onChange={(value: string) => scope.onChange(value)}
            status={scope.status}
            width="100%"
          >
            <RadioListItem
              value="own"
              label={nameScope(nameOf(department.value))}
            />
            <RadioListItem value="all" label={text.scopeAll} />
            {(canKeep || scope.value === "held") && (
              <RadioListItem
                value="held"
                label={fill(text.scopeHeld, {
                  departments: managed.join(", "),
                })}
              />
            )}
          </RadioList>
        </div>
      )}
    </>
  );
}
