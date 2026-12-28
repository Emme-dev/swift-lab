"use client";

import { Stack } from "@astryxdesign/core/Stack";
import { useRef } from "react";
import { work } from "../../messages/en-work";
import { ApiError } from "./api-client";
import { OutlinedButton, SubmitButton } from "./buttons";
import { useMediaQuery } from "./use-media-query";

/** The buttons of a form that can be cancelled. */
export function FormButtons({
  onCancel,
  ...submit
}: Readonly<{
  label: string;
  busyLabel: string;
  isBusy: boolean;
  onCancel: () => void;
}>) {
  const isPhone = useMediaQuery("(max-width: 767px)");
  const width = isPhone ? "100%" : "auto";
  const cancel = (
    <OutlinedButton label={work.cancel} width={width} onClick={onCancel} />
  );
  return (
    <Stack
      direction={isPhone ? "vertical" : "horizontal"}
      gap={2}
      justify="end"
    >
      {!isPhone && cancel}
      <SubmitButton {...submit} width={width} />
      {isPhone && cancel}
    </Stack>
  );
}

/** Puts a problem beside one field of a form, as when the core names the field. */
export const problemWith = (field: string, message: string) =>
  new ApiError(422, "validation_failed", message, [
    { field, code: "invalid", message },
  ]);

/** Turns "this already exists" into a problem of the field that has to change. */
export function whenTaken(field: string, message: string) {
  return (error: unknown): never => {
    throw error instanceof ApiError && error.code === "already_exists"
      ? problemWith(field, message)
      : error;
  };
}

/**
 * Sends the same key again when the same values are sent after an answer got lost. The core then
 * repeats its answer instead of adding a second one.
 */
export function useRepeatKey() {
  const last = useRef<{ content: string; key: string }>(undefined);
  return async function once<Result>(
    values: unknown,
    send: (idempotencyKey: string) => Promise<Result>,
  ): Promise<Result> {
    const content = JSON.stringify(values);
    if (last.current?.content !== content)
      last.current = { content, key: crypto.randomUUID() };
    try {
      const result = await send(last.current.key);
      last.current = undefined;
      return result;
    } catch (error) {
      const isUnclear =
        !(error instanceof ApiError) ||
        error.status === 0 ||
        error.status >= 500 ||
        error.code === "request_in_progress";
      if (!isUnclear) last.current = undefined;
      throw error;
    }
  };
}
