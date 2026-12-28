"use client";

import { Banner } from "@astryxdesign/core/Banner";
import { Button } from "@astryxdesign/core/Button";
import { Link } from "@astryxdesign/core/Link";
import { VStack } from "@astryxdesign/core/Stack";
import { TextInput } from "@astryxdesign/core/TextInput";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { call } from "@/lib/api-client";
import { remember } from "@/lib/choices";
import { Form, required, useForm } from "@/lib/form";
import { fill, messages } from "@/lib/messages";
import { PasswordField } from "./password-field";
import type { ReturnProblem } from "./problems";
import { ProviderButtons, useProviders } from "./provider-buttons";
import { ReturnNotice } from "./return-notice";
import { SecondStep, StepHeading, type SignInStatus } from "./second-step";

/** Workspace first, then the account, then a code if the person needs one. */
export function SignIn({
  rememberedWorkspace,
  returnPath,
  next,
  problem,
  notice,
}: Readonly<{
  rememberedWorkspace: string;
  returnPath?: string;
  /** What is still needed after Google or Microsoft. */
  next?: Exclude<SignInStatus, "signed_in">;
  problem?: ReturnProblem;
  notice?: string;
}>) {
  const router = useRouter();
  const [workspace, setWorkspace] = useState(rememberedWorkspace);
  const [status, setStatus] = useState<SignInStatus | undefined>(next);
  const [isFresh, setIsFresh] = useState(true);

  const finish = () => router.replace(returnPath ?? "/");
  if (status && status !== "signed_in")
    return (
      <SecondStep
        status={status}
        onDone={finish}
        onStartAgain={() => {
          setIsFresh(false);
          setStatus(undefined);
        }}
      />
    );
  return (
    <VStack gap={6}>
      <StepHeading
        title={messages.signIn.title}
        text={
          workspace
            ? fill(messages.signIn.signingInTo, { workspace })
            : undefined
        }
      />
      {isFresh && problem && <ReturnNotice {...problem} />}
      {isFresh && !problem && notice && <Banner status="info" title={notice} />}
      {workspace ? (
        <AccountForm
          workspace={workspace}
          returnPath={returnPath}
          onChangeWorkspace={() => {
            setIsFresh(false);
            setWorkspace("");
          }}
          onAccepted={(result) => {
            if (result === "signed_in") finish();
            else setStatus(result);
          }}
        />
      ) : (
        <WorkspaceForm
          onChosen={(chosen) => {
            remember("workspace", chosen);
            setWorkspace(chosen);
          }}
        />
      )}
    </VStack>
  );
}

function WorkspaceForm({
  onChosen,
}: Readonly<{ onChosen: (workspace: string) => void }>) {
  const { form, field } = useForm(
    { workspace: "" },
    { workspace: required(messages.signIn.workspaceRequired) },
    async ({ workspace }) => onChosen(workspace.trim().toLowerCase()),
  );
  return (
    <Form {...form}>
      <TextInput
        {...field("workspace")}
        label={messages.signIn.workspace}
        description={messages.signIn.workspaceHelp}
        autoComplete="organization"
        autoCapitalize="none"
        hasAutoCorrect={false}
        hasSpellCheck={false}
      />
      <Button
        type="submit"
        variant="primary"
        size="lg"
        width="100%"
        label={messages.continue}
      />
    </Form>
  );
}

function AccountForm({
  workspace,
  returnPath,
  onChangeWorkspace,
  onAccepted,
}: Readonly<{
  workspace: string;
  returnPath?: string;
  onChangeWorkspace: () => void;
  onAccepted: (status: SignInStatus) => void;
}>) {
  const providers = useProviders();
  const { form, field, isSending } = useForm(
    { email: "", password: "" },
    {
      email: required(messages.signIn.emailRequired),
      password: required(messages.signIn.passwordRequired),
    },
    async ({ email, password }) => {
      const { status } = await call("post", "/auth/sign-in", {
        body: { workspace, email: email.trim(), password },
      });
      onAccepted(status);
    },
  );
  return (
    <>
      <Form {...form}>
        <TextInput
          {...field("email")}
          type="email"
          label={messages.signIn.email}
          autoComplete="username"
          hasAutoFocus
        />
        <PasswordField
          {...field("password")}
          label={messages.signIn.password}
          autoComplete="current-password"
        />
        <Button
          type="submit"
          variant="primary"
          size="lg"
          width="100%"
          label={messages.signIn.submit}
          isLoading={isSending}
        />
      </Form>
      <ProviderButtons
        providers={providers}
        start={{ workspace, ...(returnPath && { returnPath }) }}
      />
      <VStack gap={2} align="start">
        <Link href="/forgot-password" hasUnderline>
          {messages.signIn.forgot}
        </Link>
        <Button
          variant="ghost"
          label={messages.signIn.changeWorkspace}
          onClick={onChangeWorkspace}
        />
      </VStack>
    </>
  );
}
