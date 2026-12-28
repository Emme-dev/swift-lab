"use client";

import { Button } from "@astryxdesign/core/Button";
import { Divider } from "@astryxdesign/core/Divider";
import { VStack } from "@astryxdesign/core/Stack";
import { useEffect, useState } from "react";
import { call } from "@/lib/api-client";
import { FailureNotice } from "@/lib/form";
import { messages } from "@/lib/messages";

type Provider = "google" | "microsoft";

export function useProviders(): readonly Provider[] {
  const [providers, setProviders] = useState<readonly Provider[]>([]);
  useEffect(() => {
    const stop = new AbortController();
    call("get", "/auth/providers", { signal: stop.signal })
      .then((answer) => setProviders(answer.providers))
      .catch(() => {
        // The password form works without these buttons, and reports its own problems.
      });
    return () => stop.abort();
  }, []);
  return providers;
}

export function ProviderButtons({
  providers,
  start,
}: Readonly<{
  providers: readonly Provider[];
  start: { workspace: string; returnPath?: string } | { invitation: string };
}>) {
  const [failure, setFailure] = useState<unknown>();
  if (providers.length === 0) return null;

  async function open(provider: Provider): Promise<void> {
    setFailure(undefined);
    try {
      const { location } = await call("post", "/auth/{provider}/start", {
        path: { provider },
        body: start,
      });
      if (new URL(location).protocol !== "https:")
        throw new Error("The provider's address is not secure.");
      window.location.assign(location);
      // Keeps the button busy until the browser leaves this page.
      await new Promise(() => undefined);
    } catch (error) {
      setFailure(error);
    }
  }

  return (
    <VStack gap={4}>
      <Divider label={messages.signIn.or} />
      {!!failure && <FailureNotice error={failure} />}
      <VStack gap={2}>
        {providers.map((provider) => (
          <Button
            key={provider}
            label={messages.signIn[provider]}
            width="100%"
            size="lg"
            clickAction={() => open(provider)}
          />
        ))}
      </VStack>
    </VStack>
  );
}
