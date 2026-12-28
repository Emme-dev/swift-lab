"use client";

import { Banner } from "@astryxdesign/core/Banner";
import { Button } from "@astryxdesign/core/Button";
import { VStack } from "@astryxdesign/core/Stack";
import { TextInput } from "@astryxdesign/core/TextInput";
import { useRouter } from "next/navigation";
import { useEffect, useState, type ReactNode } from "react";
import { areaOf, areaPaths, startArea } from "@/features/session/areas";
import { ApiError, call } from "@/lib/api-client";
import { SubmitButton } from "@/lib/buttons";
import { remember } from "@/lib/choices";
import { Form, required, useForm } from "@/lib/form";
import { fill, messages } from "@/lib/messages";
import { AuthPage } from "./auth-page";
import {
  HintedInput,
  PlainButton,
  StepHeading,
  Unreachable,
  WorkspaceRow,
} from "./parts";
import { PasswordField } from "./password-field";
import type { ReturnProblem } from "./problems";
import { ProviderButtons, useProviders } from "./provider-buttons";
import { ReturnNotice } from "./return-notice";
import { SecondStep, type SignInStatus } from "./second-step";

interface Workspace {
  address: string;
  /** Unknown until the core has answered. */
  company?: string;
}

/** Workspace first, then the account, then a code if the person needs one. */
export function SignIn({
  rememberedWorkspace,
  lastArea,
  returnPath,
  next,
  problem,
  notice,
}: Readonly<{
  rememberedWorkspace: string;
  lastArea?: string;
  returnPath?: string;
  /** What is still needed after Google or Microsoft. */
  next?: Exclude<SignInStatus, "signed_in">;
  problem?: ReturnProblem;
  notice?: string;
}>) {
  const router = useRouter();
  const [workspace, setWorkspace] = useState<Workspace | undefined>(
    rememberedWorkspace ? { address: rememberedWorkspace } : undefined,
  );
  const [unknown, setUnknown] = useState<string>();
  const [email, setEmail] = useState("");
  const [status, setStatus] = useState<SignInStatus | undefined>(next);
  const [hadCode, setHadCode] = useState(!!next);
  const [isRecovery, setIsRecovery] = useState(false);
  const [target, setTarget] = useState("/");
  const [isFresh, setIsFresh] = useState(true);

  const address = workspace?.address;
  const needsCompany = !!workspace && !workspace.company;
  useEffect(() => {
    if (!address || !needsCompany) return;
    const stop = new AbortController();
    call("get", "/auth/workspaces/{address}", {
      path: { address },
      signal: stop.signal,
    }).then(
      ({ companyName }) => setWorkspace({ address, company: companyName }),
      (error: unknown) => {
        // Without the name the address is shown. Sending the form reports any other problem.
        if (!(error instanceof ApiError) || error.status !== 404) return;
        setUnknown(error.message);
        setIsFresh(false);
        setWorkspace(undefined);
      },
    );
    return () => stop.abort();
  }, [address, needsCompany]);

  async function finish(): Promise<void> {
    const path = returnPath ?? (await startPath(lastArea));
    setTarget(path);
    setStatus("signed_in");
    router.replace(path);
  }
  async function accept(result: SignInStatus): Promise<void> {
    setIsFresh(false);
    if (result === "signed_in") return finish();
    setHadCode(true);
    setStatus(result);
  }

  const step = status === "signed_in" ? 4 : status ? 3 : workspace ? 2 : 1;
  const { signIn } = messages;
  const progress = {
    current: step,
    steps: [
      { name: signIn.stepWorkspace, done: address ?? signIn.stepDone },
      { name: signIn.title, done: email || signIn.stepDone },
      {
        name: isRecovery ? messages.code.recoveryLabel : signIn.stepCode,
        done: hadCode ? signIn.stepCodeDone : signIn.stepNotNeeded,
      },
    ],
  };
  const row = workspace && (
    <WorkspaceRow
      company={workspace.company ?? workspace.address}
      onChange={
        step === 2
          ? () => {
              setIsFresh(false);
              setUnknown(undefined);
              setWorkspace(undefined);
            }
          : undefined
      }
    />
  );
  const notices = (
    <>
      {isFresh && problem && <ReturnNotice {...problem} />}
      {isFresh && !problem && notice && <Banner status="info" title={notice} />}
    </>
  );
  return (
    <AuthPage progress={progress}>
      <VStack gap={4}>
        {step > 2 && row}
        {step === 1 && (
          <WorkspaceForm
            notices={notices}
            unknown={unknown}
            hasFocus={!isFresh}
            onChosen={(chosen) => {
              remember("workspace", chosen.address);
              setWorkspace(chosen);
            }}
          />
        )}
        {step === 2 && address && (
          <AccountForm
            row={row}
            notices={notices}
            workspace={address}
            email={email}
            returnPath={returnPath}
            onEmail={setEmail}
            onAccepted={accept}
          />
        )}
        {step === 3 && status && status !== "signed_in" && (
          <SecondStep
            status={status}
            onRecovery={setIsRecovery}
            onDone={finish}
            onStartAgain={() => {
              setIsFresh(false);
              setIsRecovery(false);
              setHadCode(false);
              setStatus(undefined);
            }}
          />
        )}
        {step === 4 && <SignedIn target={target} />}
      </VStack>
    </AuthPage>
  );
}

/** The area that the person used last, or the first one they may open. */
async function startPath(lastArea: string | undefined): Promise<string> {
  try {
    const { areas } = await call("get", "/auth/session");
    const area = startArea(areas, lastArea);
    if (area) return areaPaths[area];
  } catch {
    // The start page asks again, and explains what is wrong.
  }
  return "/";
}

function SignedIn({ target }: Readonly<{ target: string }>) {
  const area = areaOf(target);
  const place =
    area === "workspace"
      ? messages.signIn.yourInbox
      : area
        ? messages.areas[area]
        : messages.appName;
  return (
    <>
      <StepHeading
        title={messages.signIn.doneTitle}
        text={fill(messages.signIn.doneText, { place })}
        hasFocus
      />
      <Button
        variant="primary"
        size="lg"
        width="100%"
        href={target}
        label={fill(messages.signIn.goTo, {
          place: area === "workspace" ? messages.signIn.inbox : place,
        })}
      />
    </>
  );
}

function WorkspaceForm({
  notices,
  unknown,
  hasFocus,
  onChosen,
}: Readonly<{
  notices: ReactNode;
  /** Why the remembered workspace no longer works. */
  unknown?: string;
  hasFocus: boolean;
  onChosen: (workspace: Workspace) => void;
}>) {
  const { form, field, isSending } = useForm(
    { workspace: "" },
    { workspace: required(messages.signIn.workspaceRequired) },
    async ({ workspace }) => {
      const address = workspace.trim().toLowerCase();
      try {
        const { companyName } = await call(
          "get",
          "/auth/workspaces/{address}",
          { path: { address } },
        );
        onChosen({ address, company: companyName });
      } catch (error) {
        if (!(error instanceof ApiError) || error.status !== 404) throw error;
        // The address is the only field, so the message belongs to it.
        const { code, message } = error;
        throw new ApiError(404, code, message, [
          { field: "workspace", code, message },
        ]);
      }
    },
  );
  return (
    <>
      <StepHeading
        title={messages.signIn.workspaceTitle}
        text={messages.signIn.workspaceText}
      />
      {notices}
      {unknown && <Banner status="error" title={unknown} />}
      <Form {...form}>
        <HintedInput
          {...field("workspace")}
          label={messages.signIn.workspace}
          hint={messages.signIn.workspaceHelp}
          placeholder={messages.signIn.workspaceExample}
          autoComplete="organization"
          autoCapitalize="none"
          hasAutoCorrect={false}
          hasSpellCheck={false}
          hasAutoFocus={hasFocus}
          isDisabled={isSending}
        />
        <SubmitButton
          label={messages.continue}
          busyLabel={messages.signIn.checking}
          isBusy={isSending}
        />
      </Form>
    </>
  );
}

function AccountForm({
  row,
  notices,
  workspace,
  email: knownEmail,
  returnPath,
  onEmail,
  onAccepted,
}: Readonly<{
  row: ReactNode;
  notices: ReactNode;
  workspace: string;
  email: string;
  returnPath?: string;
  onEmail: (email: string) => void;
  onAccepted: (status: SignInStatus) => Promise<void>;
}>) {
  const providers = useProviders();
  const { form, field, isSending, submit } = useForm(
    { email: knownEmail, password: "" },
    {
      email: required(messages.signIn.emailRequired),
      password: required(messages.signIn.passwordRequired),
    },
    async ({ email, password }, change) => {
      onEmail(email.trim());
      try {
        const { status } = await call("post", "/auth/sign-in", {
          body: { workspace, email: email.trim(), password },
        });
        await onAccepted(status);
      } catch (error) {
        // After a lost connection the same password is sent again.
        if (!(error instanceof ApiError) || error.status !== 0)
          change("password", "");
        throw error;
      }
    },
  );
  const { failure } = form;
  if (failure instanceof ApiError && failure.status === 0)
    return <Unreachable error={failure} onRetry={() => void submit()} />;
  const password = field("password");
  return (
    <>
      {row}
      <StepHeading
        title={messages.signIn.title}
        text={messages.signIn.accountText}
      />
      {notices}
      <Form {...form} focusAfterFailure={password.id}>
        <TextInput
          {...field("email")}
          type="email"
          label={messages.signIn.email}
          placeholder={messages.signIn.emailExample}
          statusVariant="detached"
          autoComplete="username"
          hasAutoFocus={!knownEmail}
          isDisabled={isSending}
        />
        <PasswordField
          {...password}
          label={messages.signIn.password}
          placeholder={messages.signIn.passwordExample}
          autoComplete="current-password"
          hasAutoFocus={!!knownEmail}
          isDisabled={isSending}
        />
        <SubmitButton
          label={messages.signIn.submit}
          busyLabel={messages.signIn.signingIn}
          isBusy={isSending}
        />
      </Form>
      <PlainButton
        href="/forgot-password"
        width="100%"
        label={messages.signIn.forgot}
      />
      <ProviderButtons
        providers={providers}
        labels={messages.signIn}
        isDisabled={isSending}
        start={{ workspace, ...(returnPath && { returnPath }) }}
      />
    </>
  );
}
