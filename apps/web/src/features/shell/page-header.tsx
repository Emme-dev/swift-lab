import { VStack } from "@astryxdesign/core/Stack";
import { Heading, Text } from "@astryxdesign/core/Text";

export function PageHeader({
  title,
  text,
}: Readonly<{ title: string; text?: string }>) {
  return (
    <VStack gap={1}>
      <Heading level={1}>{title}</Heading>
      {text && <Text color="secondary">{text}</Text>}
    </VStack>
  );
}
