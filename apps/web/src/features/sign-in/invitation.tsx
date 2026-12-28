"use client";

import { Button } from "@astryxdesign/core/Button";
import { EmptyState } from "@astryxdesign/core/EmptyState";
import { Skeleton } from "@astryxdesign/core/Skeleton";
import { VStack } from "@astryxdesign/core/Stack";
import { TextInput } from "@astryxdesign/core/TextInput";
import { VisuallyHidden } from "@astryxdesign/core/VisuallyHidden";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { ApiError, call } from "@/lib/api-client";
import { SubmitButton } from "@/lib/buttons";
import { FailureNotice, Form, required, useForm } from "@/lib/form";
import { fill, messages } from "@/lib/messages";
import { checkNewPassword, PasswordField } from "./password-field";
import type { ReturnProblem } from "./problems";
import { ProviderButtons, useProviders } from "./provider-buttons";
import { ReturnNotice } from "./return-notice";
import { StepHeading } from "./parts";
import { SecondStep, type SignInStatus } from "./second-step";
import { useAddressToken } from "./use-address-token";

export function Invitation({ problem }: Readonly<{ problem?: ReturnProblem }>) {
  const token = useAddressToken();
  // After Google or Microsoft the address no longer has the invitation, only what went wrong.
  if (problem && !token)
    return (
      <VStack gap={4}>
        <NotValid />
        <ReturnNotice {...problem} />
      </VStack>
    );
  if (token === undefined) return <Checking />;
  if (!token) return <NotValid />;
  return <OpenInvitation key={token} token={token} />;
}

function OpenInvitation({ token }: Readonly<{ token: string }>) {
  const router = useRouter();
  const [invited, setInvited] = useState<{
    companyName: string;
    email: string;
  }>();
  const [failure, setFailure] = useState<unknown>();
  const [status, setStatus] = useState<SignInStatus>();

  const open = useCallback(
    () =>
      call("get", "/auth/invitations/{token}", { path: { token } }).then(
        (answer) => {
          setInvited(answer);
          setFailure(undefined);
        },
        setFailure,
      ),
    [token],
  );
  useEffect(() => void open(), [open]);

  if (status && status !== "signed_in")
    return (
      <SecondStep
        status={status}
        onDone={async () => router.replace("/")}
        onStartAgain={() => router.push("/sign-in")}
      />
    );
  if (failure instanceof ApiError && failure.status === 404)
    return <NotValid />;
  if (failure)
    return (
      <FailureNotice
        error={failure}
        action={<Button label={messages.tryAgain} clickAction={open} />}
      />
    );
  if (!invited) return <Checking />;
  return (
    <AcceptForm
      token={token}
      companyName={invited.companyName}
      email={invited.email}
      onAccepted={(result) => {
        if (result === "signed_in") router.replace("/");
        else setStatus(result);
      }}
    />
  );
}

function AcceptForm({
  token,
  companyName,
  email,
  onAccepted,
}: Readonly<{
  token: string;
  companyName: string;
  email: string;
  onAccepted: (status: SignInStatus) => void;
}>) {
  const providers = useProviders();
  const { form, field, isSending } = useForm(
    { name: "", password: "" },
    {
      name: required(messages.invitation.nameRequired),
      password: checkNewPassword,
    },
    async ({ name, password }) => {
      const { status } = await call(
        "post",
        "/auth/invitations/{token}/accept",
        {
          path: { token },
          body: { name: name.trim(), password },
        },
      );
      onAccepted(status);
    },
  );
  const { invitation } = messages;
  return (
    <VStack gap={4}>
      <StepHeading
        title={fill(invitation.title, { company: companyName })}
        text={fill(
          providers.length > 0 ? invitation.text : invitation.textPasswordOnly,
          { email },
        )}
      />
      <Form {...form}>
        <TextInput
          {...field("name")}
          label={invitation.name}
          statusVariant="detached"
          autoComplete="name"
        />
        <PasswordField
          {...field("password")}
          label={messages.signIn.password}
          hint={messages.password.help}
          autoComplete="new-password"
        />
        <SubmitButton
          label={invitation.submit}
          busyLabel={invitation.joining}
          isBusy={isSending}
        />
      </Form>
      <ProviderButtons
        providers={providers}
        labels={invitation}
        start={{ invitation: token }}
      />
    </VStack>
  );
}

function Checking() {
  return (
    <VStack gap={4} aria-busy="true">
      <VisuallyHidden>{messages.invitation.checking}</VisuallyHidden>
      <Skeleton width="70%" height="var(--spacing-8)" />
      <Skeleton height="var(--spacing-10)" index={1} />
      <Skeleton height="var(--spacing-10)" index={2} />
    </VStack>
  );
}

function NotValid() {
  return (
    <EmptyState
      headingLevel={1}
      title={messages.invitation.notValidTitle}
      description={messages.invitation.notValidText}
      actions={
        <Button href="/sign-in" label={messages.invitation.goToSignIn} />
      }
    />
  );
}
