"use client";

import { Button } from "@astryxdesign/core/Button";
import { EmptyState } from "@astryxdesign/core/EmptyState";
import { VStack } from "@astryxdesign/core/Stack";
import { Text } from "@astryxdesign/core/Text";
import { useEffect, useState } from "react";
import { fill, messages } from "./messages";
import { reportError } from "./report-error";

/** Shows an unexpected error with a reference code, and reports it under the same code. */
export function ErrorPage({
  error,
  retry,
}: Readonly<{ error: unknown; retry: () => void }>) {
  const [reference] = useState(() => crypto.randomUUID());
  useEffect(() => reportError(error, reference), [error, reference]);
  return (
    <VStack align="center" gap={2} padding={4} role="alert">
      <EmptyState
        headingLevel={1}
        title={messages.errors.unexpectedTitle}
        description={messages.errors.unexpectedText}
        actions={
          <Button variant="primary" label={messages.tryAgain} onClick={retry} />
        }
      />
      <Text type="supporting" wordBreak="break-word">
        {fill(messages.errors.reference, { reference })}
      </Text>
    </VStack>
  );
}
