import { Skeleton } from "@astryxdesign/core/Skeleton";
import { VStack } from "@astryxdesign/core/Stack";
import { VisuallyHidden } from "@astryxdesign/core/VisuallyHidden";
import { messages } from "@/lib/messages";

export function LoadingFrame() {
  return (
    <VStack as="main" gap={6} padding={6} aria-busy="true">
      <VisuallyHidden>{messages.loading}</VisuallyHidden>
      <Skeleton width="40%" height="var(--spacing-8)" />
      <Skeleton height="var(--spacing-10)" index={1} />
      <Skeleton height="var(--spacing-10)" index={2} />
    </VStack>
  );
}
