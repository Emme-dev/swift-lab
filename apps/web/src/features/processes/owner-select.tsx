"use client";

import { useQuery } from "@tanstack/react-query";
import type { ComponentProps } from "react";
import { FailureNotice } from "@/lib/form";
import { toOptions, withCurrent } from "@/lib/lists";
import { fill } from "@/lib/messages";
import { Select } from "@/lib/select";
import { work } from "../../../messages/en-work";
import { ownersQuery, type Process } from "./queries";

/** Chooses a new owner. The present one stays in the list, even after leaving. */
export function OwnerSelect({
  current,
  ...field
}: Readonly<
  Omit<ComponentProps<typeof Select>, "label" | "options" | "emptyText"> & {
    current: Process["owner"];
  }
>) {
  const { data: owners, error } = useQuery(ownersQuery);
  const isGone = owners && !owners.some(({ id }) => id === current.id);
  return (
    <>
      <Select
        {...field}
        label={work.processes.owner}
        emptyText={work.processes.chooseOwner}
        options={withCurrent(toOptions(owners ?? []), {
          value: current.id,
          label: isGone
            ? fill(work.processes.ownerGone, { name: current.name })
            : current.name,
        })}
      />
      {!!error && <FailureNotice error={error} />}
    </>
  );
}
