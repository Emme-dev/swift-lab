"use client";

import { TextInput } from "@astryxdesign/core/TextInput";
import { useQuery } from "@tanstack/react-query";
import type { ComponentProps } from "react";
import { FailureNotice } from "@/lib/form";
import { withCurrent } from "@/lib/lists";
import { Select, type Option } from "@/lib/select";
import { work } from "../../../messages/en-work";
import { currentStaffQuery } from "./queries";

const { departments: text } = work;
type FieldValues = Pick<
  ComponentProps<typeof Select>,
  "id" | "value" | "onChange" | "onBlur" | "status"
>;

export function DepartmentFields({
  name,
  owner,
  currentOwner,
}: Readonly<{
  name: FieldValues;
  owner: FieldValues;
  currentOwner?: Option;
}>) {
  const { data: people = [], error } = useQuery(currentStaffQuery);
  return (
    <>
      <TextInput
        {...name}
        size="lg"
        label={text.name}
        placeholder={text.nameExample}
        statusVariant="detached"
        autoComplete="off"
        width="100%"
      />
      <Select
        {...owner}
        label={text.owner}
        emptyText={text.choosePerson}
        isOptional
        options={withCurrent(
          // Two people can have the same name.
          people.map(({ id, name, email }) => ({
            value: id,
            label: `${name} (${email})`,
          })),
          currentOwner,
        )}
      />
      {!!error && <FailureNotice error={error} />}
    </>
  );
}
