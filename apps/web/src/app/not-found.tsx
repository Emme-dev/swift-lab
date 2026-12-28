import { VStack } from "@astryxdesign/core/Stack";
import { NoAccess } from "@/lib/notices";

export default function NotFound() {
  return (
    <VStack as="main" minHeight="100dvh" padding={4} justify="center">
      <NoAccess />
    </VStack>
  );
}
