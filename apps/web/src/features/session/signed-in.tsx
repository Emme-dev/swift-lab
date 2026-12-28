"use client";

import { Button } from "@astryxdesign/core/Button";
import { VStack } from "@astryxdesign/core/Stack";
import { Heading } from "@astryxdesign/core/Text";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { useEffect, useState, type ReactNode } from "react";
import { ApiError } from "@/lib/api-client";
import { FailureNotice } from "@/lib/form";
import { messages } from "@/lib/messages";
import { reportError } from "@/lib/report-error";
import { IdleWarning } from "./idle-warning";
import { SessionContext, useSessionQuery } from "./session";

const MOST_RETRIES = 2;

function newQueryClient(): QueryClient {
  return new QueryClient({
    defaultOptions: {
      queries: {
        staleTime: 30_000,
        // Only trouble on the way is worth another try. A refusal stays a refusal.
        retry: (count, error) =>
          count < MOST_RETRIES &&
          error instanceof ApiError &&
          (error.status === 0 || error.status >= 500),
      },
    },
  });
}

/** Shows its content only to someone who is signed in, and sends everyone else to sign-in. */
export function SignedIn({
  loading,
  children,
}: Readonly<{ loading: ReactNode; children: ReactNode }>) {
  const [client] = useState(newQueryClient);
  return (
    <QueryClientProvider client={client}>
      <Gate loading={loading}>{children}</Gate>
    </QueryClientProvider>
  );
}

function Gate({
  loading,
  children,
}: Readonly<{ loading: ReactNode; children: ReactNode }>) {
  const { data: session, error, refetch, isFetching } = useSessionQuery();
  const isSignedOut = error instanceof ApiError && error.isSignedOut;

  useEffect(() => {
    if (!isSignedOut) return;
    const { pathname, search } = window.location;
    const target =
      pathname === "/"
        ? "/sign-in"
        : `/sign-in?${new URLSearchParams({ returnPath: pathname + search }).toString()}`;
    // A full page load clears everything the page still holds about this workspace.
    window.location.replace(target);
  }, [isSignedOut]);

  useEffect(() => {
    const onError = (event: ErrorEvent) => reportError(event.error);
    const onRejection = (event: PromiseRejectionEvent) =>
      reportError(event.reason);
    window.addEventListener("error", onError);
    window.addEventListener("unhandledrejection", onRejection);
    return () => {
      window.removeEventListener("error", onError);
      window.removeEventListener("unhandledrejection", onRejection);
    };
  }, []);

  if (session && !isSignedOut)
    return (
      <SessionContext value={session}>
        {children}
        <IdleWarning />
      </SessionContext>
    );
  if (error && !isSignedOut)
    return (
      <VStack
        as="main"
        minHeight="100dvh"
        padding={4}
        align="center"
        justify="center"
      >
        <VStack width="100%" maxWidth={400} gap={4}>
          <Heading level={1}>{messages.errors.unexpectedTitle}</Heading>
          <FailureNotice
            error={error}
            action={
              <Button
                label={messages.tryAgain}
                isLoading={isFetching}
                onClick={() => void refetch()}
              />
            }
          />
        </VStack>
      </VStack>
    );
  return loading;
}
