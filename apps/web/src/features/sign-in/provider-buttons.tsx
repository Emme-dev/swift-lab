"use client";

import { Divider } from "@astryxdesign/core/Divider";
import { VStack } from "@astryxdesign/core/Stack";
import { useEffect, useState } from "react";
import { call } from "@/lib/api-client";
import { OutlinedButton } from "@/lib/buttons";
import { FailureNotice } from "@/lib/form";
import { GoogleIcon, MicrosoftIcon } from "@/lib/icons";
import { messages } from "@/lib/messages";

type Provider = "google" | "microsoft";
const icons = { google: <GoogleIcon />, microsoft: <MicrosoftIcon /> };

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
  labels,
  isDisabled,
  start,
}: Readonly<{
  providers: readonly Provider[];
  labels: Record<Provider, string>;
  isDisabled?: boolean;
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
      <VStack gap={4}>
        {providers.map((provider) => (
          <OutlinedButton
            key={provider}
            label={labels[provider]}
            icon={icons[provider]}
            isDisabled={isDisabled}
            clickAction={() => open(provider)}
          />
        ))}
      </VStack>
    </VStack>
  );
}
