"use client";

import { Banner } from "@astryxdesign/core/Banner";
import { Button } from "@astryxdesign/core/Button";
import { CheckboxInput } from "@astryxdesign/core/CheckboxInput";
import { Skeleton } from "@astryxdesign/core/Skeleton";
import { VStack } from "@astryxdesign/core/Stack";
import { Text } from "@astryxdesign/core/Text";
import { useCallback, useEffect, useRef, useState } from "react";
import { ApiError, call, type Schemas } from "@/lib/api-client";
import { OutlinedButton, SubmitButton } from "@/lib/buttons";
import { FailureNotice, Form, useForm } from "@/lib/form";
import { messages } from "@/lib/messages";
import { CodeInput, HintedInput, PlainButton, StepHeading } from "./parts";
import { QrCode } from "./qr-code";

export type SignInStatus = Schemas["SignInResult"]["status"];

const checkCode = (value: string) =>
  /^\d{6}$/.test(value) ? undefined : messages.code.invalid;

/** Everything between the password and being signed in: a code, or setting one up. */
export function SecondStep({
  status,
  onDone,
  onStartAgain,
  onRecovery,
}: Readonly<{
  status: Exclude<SignInStatus, "signed_in">;
  onDone: () => Promise<void>;
  /** Says whether a recovery code is asked for instead of a one-time code. */
  onRecovery?: (isRecovery: boolean) => void;
  onStartAgain: () => void;
}>) {
  const [step, setStep] = useState<"code" | "recovery" | "setup">(
    status === "two_factor_setup_required" ? "setup" : "code",
  );
  const [recoveryCodes, setRecoveryCodes] = useState<readonly string[]>();
  if (recoveryCodes)
    return <RecoveryCodes codes={recoveryCodes} onDone={onDone} />;

  const next = async (result: { status: SignInStatus }) => {
    if (result.status === "signed_in") await onDone();
    else
      setStep(result.status === "two_factor_setup_required" ? "setup" : "code");
  };
  const askFor = (kind: "code" | "recovery") => {
    setStep(kind);
    onRecovery?.(kind === "recovery");
  };
  return (
    <VStack gap={4}>
      {step === "code" && (
        <CodeForm next={next} onRecovery={() => askFor("recovery")} />
      )}
      {step === "recovery" && (
        <RecoveryForm next={next} onPhone={() => askFor("code")} />
      )}
      {step === "setup" && <SetupForm onConfirmed={setRecoveryCodes} />}
      {step !== "recovery" && (
        <PlainButton
          width="100%"
          label={messages.signIn.startAgain}
          onClick={onStartAgain}
        />
      )}
    </VStack>
  );
}

/** The core counts every attempt, so after too many there is nothing to try for a while. */
const isLocked = (failure: unknown) =>
  failure instanceof ApiError && failure.status === 429;

function CodeForm({
  next,
  onRecovery,
}: Readonly<{
  next: (result: Schemas["SignInResult"]) => Promise<void>;
  onRecovery: () => void;
}>) {
  const { form, field, isSending } = useForm(
    { code: "" },
    { code: checkCode },
    async (body) => next(await call("post", "/auth/two-factor", { body })),
  );
  const code = field("code");
  const locked = isLocked(form.failure);
  return (
    <>
      <StepHeading title={messages.code.title} text={messages.code.text} />
      <Form {...form} focusAfterFailure={locked ? undefined : code.id}>
        <CodeInput
          {...code}
          value={locked ? "" : code.value}
          hasProblem={!!form.failure && !locked}
          isDisabled={isSending || locked}
        />
        <SubmitButton
          label={messages.code.submit}
          busyLabel={messages.signIn.checking}
          isBusy={isSending}
          isDisabled={locked}
        />
      </Form>
      <OutlinedButton
        label={messages.code.useRecovery}
        isDisabled={isSending || locked}
        onClick={onRecovery}
      />
    </>
  );
}

function RecoveryForm({
  next,
  onPhone,
}: Readonly<{
  next: (result: Schemas["SignInResult"]) => Promise<void>;
  onPhone: () => void;
}>) {
  const { form, field, isSending } = useForm(
    { recoveryCode: "" },
    {
      recoveryCode: (value) =>
        value.trim().length >= 16 && value.trim().length <= 40
          ? undefined
          : messages.code.recoveryInvalid,
    },
    async ({ recoveryCode }) =>
      next(
        await call("post", "/auth/two-factor/recovery", {
          body: { recoveryCode: recoveryCode.trim() },
        }),
      ),
  );
  const code = field("recoveryCode");
  const locked = isLocked(form.failure);
  return (
    <>
      <StepHeading
        title={messages.code.recoveryTitle}
        text={messages.code.recoveryText}
      />
      <Form {...form} focusAfterFailure={locked ? undefined : code.id}>
        <HintedInput
          {...code}
          label={messages.code.recoveryLabel}
          hint={messages.code.recoveryHint}
          placeholder={messages.code.recoveryExample}
          autoComplete="off"
          autoCapitalize="none"
          hasAutoCorrect={false}
          hasSpellCheck={false}
          hasAutoFocus
          isDisabled={isSending || locked}
        />
        <SubmitButton
          label={messages.code.submit}
          busyLabel={messages.signIn.checking}
          isBusy={isSending}
          isDisabled={locked}
        />
      </Form>
      <OutlinedButton
        label={messages.code.usePhone}
        isDisabled={isSending || locked}
        onClick={onPhone}
      />
      <Text type="supporting" color="secondary">
        {messages.code.recoveryLost}
      </Text>
    </>
  );
}

function SetupForm({
  onConfirmed,
}: Readonly<{ onConfirmed: (codes: readonly string[]) => void }>) {
  const [setup, setSetup] = useState<Schemas["TwoFactorSetup"]>();
  const [failure, setFailure] = useState<unknown>();
  const hasStarted = useRef(false);

  const start = useCallback(async () => {
    setFailure(undefined);
    try {
      setSetup(await call("post", "/auth/two-factor/setup"));
    } catch (error) {
      setFailure(error);
    }
  }, []);
  useEffect(() => {
    // Each start makes a new key, so a second one would break the image on screen.
    if (hasStarted.current) return;
    hasStarted.current = true;
    void start();
  }, [start]);

  const { form, field, isSending } = useForm(
    { code: "" },
    { code: checkCode },
    async (body) => {
      const { recoveryCodes } = await call("post", "/auth/two-factor/confirm", {
        body,
      });
      onConfirmed(recoveryCodes);
    },
  );
  return (
    <>
      <StepHeading title={messages.setup.title} text={messages.setup.text} />
      {!!failure && (
        <FailureNotice
          error={failure}
          action={<Button label={messages.tryAgain} clickAction={start} />}
        />
      )}
      {!setup && !failure && <Skeleton height={200} width={200} />}
      {setup && (
        <>
          <QrCode text={setup.otpauthUri} label={messages.setup.qrLabel} />
          <VStack gap={1}>
            <Text color="secondary">{messages.setup.manual}</Text>
            <Text type="code" wordBreak="break-word">
              {setup.secret.match(/.{1,4}/g)?.join(" ")}
            </Text>
          </VStack>
          <Form {...form}>
            <CodeInput {...field("code")} isDisabled={isSending} />
            <SubmitButton
              label={messages.setup.submit}
              busyLabel={messages.signIn.checking}
              isBusy={isSending}
            />
          </Form>
        </>
      )}
    </>
  );
}

function RecoveryCodes({
  codes,
  onDone,
}: Readonly<{ codes: readonly string[]; onDone: () => Promise<void> }>) {
  const [isSaved, setIsSaved] = useState(false);
  const [isMissing, setIsMissing] = useState(false);
  const [copy, setCopy] = useState<"copied" | "failed">();
  return (
    <VStack gap={6}>
      <StepHeading
        title={messages.recovery.title}
        text={messages.recovery.text}
      />
      <VStack as="ul" gap={1} aria-label={messages.recovery.listLabel}>
        {codes.map((code) => (
          <li key={code}>
            <Text type="code">{code}</Text>
          </li>
        ))}
      </VStack>
      <Button
        label={messages.recovery.copy}
        clickAction={async () => {
          try {
            await navigator.clipboard.writeText(codes.join("\n"));
            setCopy("copied");
          } catch {
            setCopy("failed");
          }
        }}
      />
      {copy && (
        <VStack role="status">
          <Banner
            status={copy === "copied" ? "success" : "warning"}
            title={
              copy === "copied"
                ? messages.recovery.copied
                : messages.recovery.copyFailed
            }
          />
        </VStack>
      )}
      <CheckboxInput
        label={messages.recovery.saved}
        value={isSaved}
        onChange={(checked) => {
          setIsSaved(checked);
          setIsMissing(false);
        }}
        status={
          isMissing
            ? { type: "error", message: messages.recovery.savedRequired }
            : undefined
        }
      />
      <Button
        variant="primary"
        size="lg"
        label={messages.continue}
        clickAction={() => (isSaved ? onDone() : setIsMissing(true))}
      />
    </VStack>
  );
}
