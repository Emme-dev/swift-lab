"use client";

import { Selector } from "@astryxdesign/core/Selector";
import { work } from "../../messages/en-work";
import type { SelectProps } from "./select";

/** A long list with a search field. Use `Select`, which loads this when it is needed. */
export function SearchSelect({
  label,
  options,
  value,
  onChange,
  emptyText,
  id,
  status,
  isOptional = false,
  isMarkedOptional = isOptional,
  width = "100%",
}: Readonly<SelectProps>) {
  return (
    <Selector
      id={id}
      label={label}
      size="lg"
      options={
        isOptional
          ? [{ value: "", label: emptyText }, ...options]
          : [...options]
      }
      value={value || (isOptional ? "" : undefined)}
      onChange={(chosen: string | null) => onChange(chosen ?? "")}
      placeholder={emptyText}
      hasSearch
      searchPlaceholder={work.lists.search}
      emptySearchText={work.lists.noMatchesTitle}
      isOptional={isMarkedOptional}
      status={status}
      statusVariant="detached"
      width={width}
    />
  );
}
