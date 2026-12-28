"use client";

import { Field } from "@astryxdesign/core/Field";
import { Icon } from "@astryxdesign/core/Icon";
import { useId } from "react";
import styles from "./select.module.css";
import { useLoaded } from "./use-loaded";

export interface Option {
  value: string;
  label: string;
}

export interface SelectProps {
  label: string;
  options: readonly Option[];
  value: string;
  onChange: (value: string) => void;
  /** Shown while nothing is chosen. In an optional field it is a choice too. */
  emptyText: string;
  id?: string;
  onBlur?: () => void;
  status?: { type: "error"; message: string };
  isOptional?: boolean;
  /** Says "(optional)" after the label, which a filter does not need. */
  isMarkedOptional?: boolean;
  width?: string;
}

const MOST_WITHOUT_SEARCH = 15;
const loadSearch = () => import("./search-select");

/**
 * Chooses one of a list. The device draws the list, which needs no script and suits phones. A long
 * list gets a search field (docs/DESIGN.md section 10), which is loaded only then.
 */
export function Select(props: Readonly<SelectProps>) {
  const { part } = useLoaded(
    loadSearch,
    props.options.length > MOST_WITHOUT_SEARCH,
  );
  // Until the search field is there, the plain list works too.
  return part ? <part.SearchSelect {...props} /> : <PlainSelect {...props} />;
}

function PlainSelect({
  label,
  options,
  value,
  onChange,
  emptyText,
  id,
  onBlur,
  status,
  isOptional = false,
  isMarkedOptional = isOptional,
  width = "100%",
}: Readonly<SelectProps>) {
  const ownId = useId();
  const inputId = id ?? ownId;
  const problemId = `${inputId}-status`;
  return (
    <Field
      label={label}
      inputID={inputId}
      isOptional={isMarkedOptional}
      status={status && { ...status, messageID: problemId }}
      statusVariant="detached"
      width={width}
    >
      <div className={styles.box}>
        <select
          id={inputId}
          value={value}
          onChange={(event) => onChange(event.target.value)}
          onBlur={onBlur}
          aria-invalid={!!status}
          aria-describedby={status ? problemId : undefined}
        >
          <option value="" disabled={!isOptional}>
            {emptyText}
          </option>
          {options.map((one) => (
            <option key={one.value} value={one.value}>
              {one.label}
            </option>
          ))}
        </select>
        <Icon icon="chevronDown" />
      </div>
    </Field>
  );
}
