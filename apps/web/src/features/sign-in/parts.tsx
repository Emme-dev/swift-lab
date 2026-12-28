"use client";

import { Button } from "@astryxdesign/core/Button";
import { Field } from "@astryxdesign/core/Field";
import { Spinner } from "@astryxdesign/core/Spinner";
import { HStack, VStack } from "@astryxdesign/core/Stack";
import { Heading, Text } from "@astryxdesign/core/Text";
import { TextInput } from "@astryxdesign/core/TextInput";
import { VisuallyHidden } from "@astryxdesign/core/VisuallyHidden";
import { useEffect, useRef, type ComponentProps, type ReactNode } from "react";
import type { ApiError } from "@/lib/api-client";
import type { useForm } from "@/lib/form";
import { CloudAlertIcon } from "@/lib/icons";
import { fill, messages } from "@/lib/messages";
import styles from "./parts.module.css";

type FieldValues = ReturnType<ReturnType<typeof useForm>["field"]>;

export function StepHeading({
  title,
  text,
  hasFocus = false,
}: Readonly<{
  title: string;
  text?: string;
  /** For a step without a field, so that screen readers read it. */
  hasFocus?: boolean;
}>) {
  const root = useRef<HTMLElement>(null);
  useEffect(() => {
    if (hasFocus) root.current?.focus();
  }, [hasFocus]);
  return (
    <VStack
      gap={1}
      ref={root}
      tabIndex={hasFocus ? -1 : undefined}
      className={styles.message}
    >
      <Heading level={1}>{title}</Heading>
      {text && <Text color="secondary">{text}</Text>}
    </VStack>
  );
}

/** The main button of a form. While it works, it says so instead of only turning. */
export function SubmitButton({
  label,
  busyLabel,
  isBusy,
  isDisabled,
}: Readonly<{
  label: string;
  busyLabel: string;
  isBusy: boolean;
  isDisabled?: boolean;
}>) {
  return (
    <>
      <Button
        type="submit"
        variant="primary"
        size="lg"
        width="100%"
        label={isBusy ? busyLabel : label}
        icon={isBusy ? <Spinner size="sm" shade="inherit" /> : undefined}
        aria-busy={isBusy || undefined}
        isDisabled={isDisabled}
      />
      <VisuallyHidden role="status">{isBusy ? busyLabel : ""}</VisuallyHidden>
    </>
  );
}

export function OutlinedButton(
  props: Readonly<Omit<ComponentProps<typeof Button>, "variant">>,
) {
  return (
    <Button size="lg" width="100%" className={styles.outlined} {...props} />
  );
}

export function PlainButton(
  props: Readonly<Omit<ComponentProps<typeof Button>, "variant">>,
) {
  return (
    <Button variant="ghost" size="lg" className={styles.plain} {...props} />
  );
}

/** Shows help below a field. A problem takes its place. */
export function Hinted({
  id,
  text,
  hasProblem,
  children,
}: Readonly<{
  id: string;
  text: string;
  hasProblem: boolean;
  children: ReactNode;
}>) {
  return (
    <div className={styles.hinted}>
      {children}
      {!hasProblem && (
        <Text id={id} type="supporting" color="secondary">
          {text}
        </Text>
      )}
    </div>
  );
}

export function HintedInput({
  hint,
  ...input
}: Readonly<ComponentProps<typeof TextInput> & { id: string; hint: string }>) {
  const hintId = `${input.id}-hint`;
  return (
    <Hinted id={hintId} text={hint} hasProblem={!!input.status}>
      <TextInput
        {...input}
        statusVariant="detached"
        aria-describedby={input.status ? undefined : hintId}
      />
    </Hinted>
  );
}

const LENGTH = 6;
const digitsOnly = (value: string) => value.replace(/\D/g, "").slice(0, LENGTH);

export function CodeInput({
  id,
  value,
  onChange,
  onBlur,
  status,
  hasProblem = false,
  isDisabled = false,
}: Readonly<
  FieldValues & {
    /** The core refused the code, which is said above the form. */
    hasProblem?: boolean;
    isDisabled?: boolean;
  }
>) {
  const problemId = `${id}-status`;
  const hintId = `${id}-hint`;
  const active = Math.min(value.length, LENGTH - 1);
  const input = useRef<HTMLInputElement>(null);
  useEffect(() => input.current?.focus(), []);
  return (
    <Hinted id={hintId} text={messages.code.hint} hasProblem={!!status}>
      <Field
        label={messages.code.label}
        inputID={id}
        status={status && { ...status, messageID: problemId }}
        statusVariant="detached"
        isDisabled={isDisabled}
      >
        <div
          className={styles.digits}
          data-problem={hasProblem || status ? "" : undefined}
          data-disabled={isDisabled ? "" : undefined}
        >
          <input
            ref={input}
            id={id}
            value={value}
            onChange={(event) => onChange(digitsOnly(event.target.value))}
            onBlur={onBlur}
            // The cursor is not drawn, so it always stays behind the last digit.
            onClick={(event) =>
              event.currentTarget.setSelectionRange(LENGTH, LENGTH)
            }
            inputMode="numeric"
            autoComplete="one-time-code"
            // Keeps the focus, and phones keep their keyboard.
            readOnly={isDisabled}
            aria-disabled={isDisabled || undefined}
            aria-invalid={hasProblem || !!status}
            aria-describedby={status ? problemId : hintId}
          />
          {Array.from({ length: LENGTH }, (_, index) => (
            <span
              key={index}
              aria-hidden="true"
              className={`${styles.digit} ${index === active ? styles.active : ""}`}
            >
              <Text type="large" weight="semibold">
                {value[index]}
              </Text>
            </span>
          ))}
        </div>
      </Field>
    </Hinted>
  );
}

export function WorkspaceRow({
  company,
  onChange,
}: Readonly<{ company: string; onChange?: () => void }>) {
  const initials = company
    .split(/[\s-]+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((word) => Array.from(word)[0].toUpperCase())
    .join("");
  return (
    <HStack gap={3} align="center" minHeight={44}>
      <span className={styles.initials} aria-hidden="true">
        <Text type="supporting" color="inherit" weight="semibold">
          {initials}
        </Text>
      </span>
      <Text weight="semibold" className={styles.company}>
        {company}
      </Text>
      {onChange && (
        <PlainButton
          label={messages.signIn.change}
          aria-label={messages.signIn.changeWorkspace}
          onClick={onChange}
        />
      )}
    </HStack>
  );
}

/** Takes the place of the form while Swift Lab cannot be reached. The form keeps what was typed. */
export function Unreachable({
  error,
  onRetry,
}: Readonly<{ error: ApiError; onRetry: () => void }>) {
  const root = useRef<HTMLElement>(null);
  useEffect(() => root.current?.focus(), []);
  return (
    <VStack
      ref={root}
      tabIndex={-1}
      role="alert"
      gap={4}
      padding={6}
      align="center"
      className={`${styles.message} ${styles.unreachable}`}
    >
      <CloudAlertIcon />
      <VStack gap={1}>
        <Heading level={1}>{messages.unreachable.title}</Heading>
        <Text color="secondary">{messages.unreachable.text}</Text>
      </VStack>
      {error.reference && (
        <Text type="supporting" wordBreak="break-word">
          {fill(messages.errors.reference, { reference: error.reference })}
        </Text>
      )}
      <Button
        variant="primary"
        size="lg"
        label={messages.tryAgain}
        onClick={onRetry}
      />
    </VStack>
  );
}
