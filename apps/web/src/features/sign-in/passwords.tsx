"use client";

import { Button } from "@astryxdesign/core/Button";
import { EmptyState } from "@astryxdesign/core/EmptyState";
import { Link } from "@astryxdesign/core/Link";
import { VStack } from "@astryxdesign/core/Stack";
import { TextInput } from "@astryxdesign/core/TextInput";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { call } from "@/lib/api-client";
import { Form, required, useForm } from "@/lib/form";
import { messages } from "@/lib/messages";
import { checkNewPassword, PasswordField } from "./password-field";
import { StepHeading } from "./second-step";
import { useAddressToken } from "./use-address-token";

export function ForgotPassword({
  rememberedWorkspace,
}: Readonly<{ rememberedWorkspace: string }>) {
  const [isDone, setIsDone] = useState(false);
  const { form, field, isSending } = useForm(
    { workspace: rememberedWorkspace, email: "" },
    {
      workspace: required(messages.signIn.workspaceRequired),
      email: required(messages.signIn.emailRequired),
    },
    async ({ workspace, email }) => {
      await call("post", "/auth/password-reset", {
        body: {
          workspace: workspace.trim().toLowerCase(),
          email: email.trim(),
        },
      });
      setIsDone(true);
    },
  );
  const { forgot } = messages;
  if (isDone)
    return (
      <VStack role="status">
        <EmptyState
          headingLevel={1}
          title={forgot.doneTitle}
          description={forgot.doneText}
          actions={<Button href="/sign-in" label={forgot.back} />}
        />
      </VStack>
    );
  return (
    <VStack gap={6}>
      <StepHeading title={forgot.title} text={forgot.text} />
      <Form {...form}>
        <TextInput
          {...field("workspace")}
          label={messages.signIn.workspace}
          autoComplete="organization"
          autoCapitalize="none"
          hasAutoCorrect={false}
          hasSpellCheck={false}
        />
        <TextInput
          {...field("email")}
          type="email"
          label={messages.signIn.email}
          autoComplete="username"
        />
        <Button
          type="submit"
          variant="primary"
          size="lg"
          width="100%"
          label={forgot.submit}
          isLoading={isSending}
        />
      </Form>
      <Link href="/sign-in" hasUnderline>
        {forgot.back}
      </Link>
    </VStack>
  );
}

export function ResetPassword() {
  const router = useRouter();
  const token = useAddressToken();
  const { form, field, isSending } = useForm(
    { newPassword: "" },
    { newPassword: checkNewPassword },
    async ({ newPassword }) => {
      await call("post", "/auth/password-reset/confirm", {
        body: { token: token ?? "", newPassword },
      });
      router.replace("/sign-in?changed=password");
    },
  );
  const { reset } = messages;
  if (token === "")
    return (
      <EmptyState
        headingLevel={1}
        title={reset.missingTitle}
        description={reset.missingText}
        actions={<Button href="/forgot-password" label={reset.askAgain} />}
      />
    );
  return (
    <VStack gap={6}>
      <StepHeading title={reset.title} text={reset.text} />
      <Form {...form}>
        <PasswordField
          {...field("newPassword")}
          label={reset.newPassword}
          description={messages.password.help}
          autoComplete="new-password"
        />
        <Button
          type="submit"
          variant="primary"
          size="lg"
          width="100%"
          label={reset.submit}
          isLoading={isSending}
        />
      </Form>
      <Link href="/forgot-password" hasUnderline>
        {reset.askAgain}
      </Link>
    </VStack>
  );
}
