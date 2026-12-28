"use client";

import { Banner } from "@astryxdesign/core/Banner";
import { Button } from "@astryxdesign/core/Button";
import { CheckboxInput } from "@astryxdesign/core/CheckboxInput";
import { Skeleton } from "@astryxdesign/core/Skeleton";
import { VStack } from "@astryxdesign/core/Stack";
import { Heading, Text } from "@astryxdesign/core/Text";
import { TextInput } from "@astryxdesign/core/TextInput";
import { useCallback, useEffect, useRef, useState } from "react";
import { call, type Schemas } from "@/lib/api-client";
import { FailureNotice, Form, useForm } from "@/lib/form";
import { messages } from "@/lib/messages";
import { QrCode } from "./qr-code";

export type SignInStatus = Schemas["SignInResult"]["status"];

const checkCode = (value: string) =>
  /^\d{6}$/.test(value) ? undefined : messages.code.invalid;
const digitsOnly = (value: string) => value.replace(/\D/g, "").slice(0, 6);

/** Everything between the password and being signed in: a code, or setting one up. */
export function SecondStep({
  status,
  onDone,
  onStartAgain,
}: Readonly<{
  status: Exclude<SignInStatus, "signed_in">;
  onDone: () => void;
  onStartAgain: () => void;
}>) {
  const [step, setStep] = useState<"code" | "recovery" | "setup">(
    status === "two_factor_setup_required" ? "setup" : "code",
  );
  const [recoveryCodes, setRecoveryCodes] = useState<readonly string[]>();
  if (recoveryCodes)
    return <RecoveryCodes codes={recoveryCodes} onDone={onDone} />;

  const next = (result: { status: SignInStatus }) => {
    if (result.status === "signed_in") onDone();
    else
      setStep(result.status === "two_factor_setup_required" ? "setup" : "code");
  };
  return (
    <VStack gap={6}>
      {step === "code" && (
        <CodeForm next={next} onRecovery={() => setStep("recovery")} />
      )}
      {step === "recovery" && (
        <RecoveryForm next={next} onPhone={() => setStep("code")} />
      )}
      {step === "setup" && <SetupForm onConfirmed={setRecoveryCodes} />}
      <VStack gap={1}>
        <Text type="supporting" color="secondary">
          {messages.signIn.startAgainHint}
        </Text>
        <Button
          variant="ghost"
          label={messages.signIn.startAgain}
          onClick={onStartAgain}
        />
      </VStack>
    </VStack>
  );
}

function CodeForm({
  next,
  onRecovery,
}: Readonly<{
  next: (result: Schemas["SignInResult"]) => void;
  onRecovery: () => void;
}>) {
  const { form, field, isSending } = useForm(
    { code: "" },
    { code: checkCode },
    async (body) => next(await call("post", "/auth/two-factor", { body })),
  );
  return (
    <>
      <StepHeading title={messages.code.title} text={messages.code.text} />
      <Form {...form}>
        <CodeInput {...field("code")} />
        <Button
          type="submit"
          variant="primary"
          size="lg"
          width="100%"
          label={messages.code.submit}
          isLoading={isSending}
        />
      </Form>
      <Button label={messages.code.useRecovery} onClick={onRecovery} />
    </>
  );
}

function CodeInput({
  onChange,
  ...field
}: Readonly<ReturnType<ReturnType<typeof useForm>["field"]>>) {
  return (
    <TextInput
      {...field}
      label={messages.code.label}
      onChange={(value) => onChange(digitsOnly(value))}
      inputMode="numeric"
      autoComplete="one-time-code"
      hasAutoFocus
    />
  );
}

function RecoveryForm({
  next,
  onPhone,
}: Readonly<{
  next: (result: Schemas["SignInResult"]) => void;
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
  return (
    <>
      <StepHeading
        title={messages.code.recoveryTitle}
        text={messages.code.recoveryText}
      />
      <Form {...form}>
        <TextInput
          {...field("recoveryCode")}
          label={messages.code.recoveryLabel}
          autoComplete="off"
          autoCapitalize="none"
          hasAutoCorrect={false}
          hasSpellCheck={false}
          hasAutoFocus
        />
        <Button
          type="submit"
          variant="primary"
          size="lg"
          width="100%"
          label={messages.code.recoverySubmit}
          isLoading={isSending}
        />
      </Form>
      <Button label={messages.code.usePhone} onClick={onPhone} />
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
            <CodeInput {...field("code")} />
            <Button
              type="submit"
              variant="primary"
              size="lg"
              width="100%"
              label={messages.setup.submit}
              isLoading={isSending}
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
}: Readonly<{ codes: readonly string[]; onDone: () => void }>) {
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
        onClick={() => (isSaved ? onDone() : setIsMissing(true))}
      />
    </VStack>
  );
}

/** Moves the focus to the new step, so that screen readers read it. */
export function StepHeading({
  title,
  text,
}: Readonly<{ title: string; text?: string }>) {
  return (
    <VStack gap={2}>
      <Heading level={1}>{title}</Heading>
      {text && <Text color="secondary">{text}</Text>}
    </VStack>
  );
}
