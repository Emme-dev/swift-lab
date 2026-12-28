"use client";

import { Banner } from "@astryxdesign/core/Banner";
import { FormLayout } from "@astryxdesign/core/FormLayout";
import { Link } from "@astryxdesign/core/Link";
import { VStack } from "@astryxdesign/core/Stack";
import { Text } from "@astryxdesign/core/Text";
import {
  useEffect,
  useEffectEvent,
  useId,
  useRef,
  useState,
  type FormEvent,
  type ReactNode,
} from "react";
import { ApiError } from "./api-client";
import { fill, messages } from "./messages";

type Values = Record<string, string>;
/** Returns what is wrong with a value, or nothing. */
type Check = (value: string) => string | undefined;

export const required =
  (message: string): Check =>
  (value) =>
    value.trim() ? undefined : message;

/** Keeps the values and problems of a form, following docs/DESIGN.md section 10. */
export function useForm<V extends Values>(
  initial: V,
  checks: { [Name in keyof V]?: Check },
  /** `change` sets a field, such as clearing a password that was refused. */
  send: (
    values: V,
    change: (name: keyof V, value: string) => void,
  ) => Promise<void>,
) {
  const formId = useId();
  const [values, setValues] = useState(initial);
  const [problems, setProblems] = useState<Partial<Record<keyof V, string>>>(
    {},
  );
  const [failure, setFailure] = useState<unknown>();
  const [submitted, setSubmitted] = useState(0);
  const [isSending, setIsSending] = useState(false);
  const isSendingNow = useRef(false);
  const isPressing = useRef(false);

  const idOf = (name: keyof V) => `${formId}${String(name)}`;
  const change = (name: keyof V, value: string) =>
    setValues((old) => ({ ...old, [name]: value }));
  const note = (name: keyof V, problem: string | undefined) =>
    setProblems((old) => ({ ...old, [name]: problem }));

  async function submit(event?: FormEvent): Promise<void> {
    event?.preventDefault();
    if (isSendingNow.current) return;
    setFailure(undefined);
    const found: Partial<Record<keyof V, string>> = {};
    for (const name of Object.keys(values) as (keyof V)[]) {
      const problem = checks[name]?.(values[name]);
      if (problem) found[name] = problem;
    }
    setProblems(found);
    if (Object.keys(found).length > 0) {
      setSubmitted((count) => count + 1);
      return;
    }
    isSendingNow.current = true;
    setIsSending(true);
    try {
      await send(values, change);
    } catch (error) {
      const known = error instanceof ApiError ? error.details : [];
      const ofFields = known.filter(
        ({ field }) => field !== undefined && field in values,
      );
      if (ofFields.length > 0)
        setProblems(
          Object.fromEntries(
            ofFields.map(({ field, message }) => [field, message]),
          ) as Partial<Record<keyof V, string>>,
        );
      else setFailure(error);
      setSubmitted((count) => count + 1);
    } finally {
      isSendingNow.current = false;
      setIsSending(false);
    }
  }

  const listed = (Object.keys(values) as (keyof V)[]).flatMap((name) => {
    const message = problems[name];
    return message ? [{ id: idOf(name), message }] : [];
  });

  return {
    values,
    isSending,
    submit,
    form: {
      onSubmit: submit,
      onPress: () => {
        isPressing.current = true;
        window.addEventListener(
          "pointerup",
          () => {
            isPressing.current = false;
          },
          { once: true },
        );
      },
      problems: listed,
      isSingle: Object.keys(values).length === 1,
      failure,
      submitted,
    },
    field: (name: keyof V & string) => {
      const problem = problems[name];
      return {
        id: idOf(name),
        value: values[name],
        width: "100%",
        onChange: (value: string) => {
          change(name, value);
          if (problem) note(name, checks[name]?.(value));
        },
        onBlur: () => {
          // Someone who only passes an empty field has not made a mistake yet.
          if (!values[name]) return;
          const check = () => note(name, checks[name]?.(values[name]));
          // A message moves what is below it. During a press, the button would move away from the pointer.
          if (isPressing.current)
            window.addEventListener("pointerup", () => setTimeout(check), {
              once: true,
            });
          else check();
        },
        status: problem
          ? ({ type: "error", message: problem } as const)
          : undefined,
      };
    },
  };
}

export function Form({
  onSubmit,
  onPress,
  problems,
  isSingle,
  failure,
  submitted,
  focusAfterFailure,
  children,
}: Readonly<{
  onSubmit: (event: FormEvent) => Promise<void>;
  onPress: () => void;
  problems: { id: string; message: string }[];
  /** With one field, its own message is enough, so there is no summary. */
  isSingle: boolean;
  failure: unknown;
  /** Counts the attempts that failed, so that each one moves the focus to the summary. */
  submitted: number;
  /** The field to correct after an answer that names none. Without it, the message gets the focus. */
  focusAfterFailure?: string;
  children: ReactNode;
}>) {
  const summary = useRef<HTMLElement>(null);
  const moveFocus = useEffectEvent(() => {
    const id = failure
      ? focusAfterFailure
      : isSingle
        ? problems[0]?.id
        : undefined;
    const field = id ? document.getElementById(id) : null;
    if (field instanceof HTMLInputElement) {
      field.focus();
      field.select();
    } else summary.current?.focus();
  });
  useEffect(() => {
    if (submitted > 0) moveFocus();
  }, [submitted]);

  const hasSummary =
    submitted > 0 && ((problems.length > 0 && !isSingle) || !!failure);
  return (
    <form
      onSubmit={(event) => void onSubmit(event)}
      onPointerDownCapture={onPress}
      noValidate
    >
      <VStack gap={4}>
        {hasSummary && (
          <VStack ref={summary} tabIndex={-1} role="alert">
            {failure ? (
              <FailureNotice error={failure} isInAlert />
            ) : (
              <Banner
                status="error"
                title={messages.errors.summary}
                description={
                  <VStack gap={1}>
                    {problems.map(({ id, message }) => (
                      <Link
                        key={id}
                        href={`#${id}`}
                        hasUnderline
                        onClick={(event) => {
                          event.preventDefault();
                          document.getElementById(id)?.focus();
                        }}
                      >
                        {message}
                      </Link>
                    ))}
                  </VStack>
                }
              />
            )}
          </VStack>
        )}
        <FormLayout>{children}</FormLayout>
      </VStack>
    </form>
  );
}

/** Says what went wrong, with the reference code when the fault is ours. */
export function FailureNotice({
  error,
  action,
  isInAlert = false,
}: Readonly<{
  error: unknown;
  action?: ReactNode;
  /** Whether something around it is announced already. */
  isInAlert?: boolean;
}>) {
  const { message, reference, wait } = explain(error);
  return (
    <Banner
      status="error"
      role={isInAlert ? undefined : "alert"}
      title={message}
      description={
        wait || reference ? (
          <VStack>
            {wait && <Text>{wait}</Text>}
            {reference && (
              <Text type="supporting" wordBreak="break-word">
                {fill(messages.errors.reference, { reference })}
              </Text>
            )}
          </VStack>
        ) : undefined
      }
      endContent={action}
    />
  );
}

export function explain(error: unknown): {
  message: string;
  reference?: string;
  wait?: string;
} {
  if (!(error instanceof ApiError))
    return { message: messages.errors.unexpected };
  // The message about a locked account already says how long to wait.
  const seconds =
    error.status === 429 && error.code !== "account_locked"
      ? error.retryAfterSeconds
      : undefined;
  return {
    message: error.message,
    reference: error.status >= 500 ? error.reference : undefined,
    wait:
      seconds === undefined
        ? undefined
        : seconds < 90
          ? fill(messages.errors.waitSeconds, { seconds })
          : fill(messages.errors.waitMinutes, {
              minutes: Math.ceil(seconds / 60),
            }),
  };
}
