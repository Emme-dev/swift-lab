"use client";

import { Button } from "@astryxdesign/core/Button";
import { VStack } from "@astryxdesign/core/Stack";
import { Text } from "@astryxdesign/core/Text";
import { OutlinedButton } from "@/lib/buttons";
import { Overlay } from "@/lib/overlay";
import { work } from "../../../messages/en-work";

export function LastAdmin({ onClose }: Readonly<{ onClose: () => void }>) {
  return (
    <Overlay title={work.user.lastAdminTitle} onClose={onClose}>
      <VStack gap={4}>
        <Text>{work.user.lastAdminText}</Text>
        <VStack gap={2}>
          <Button
            variant="primary"
            size="lg"
            width="100%"
            href="/admin"
            label={work.user.chooseAdmin}
          />
          <OutlinedButton label={work.cancel} onClick={onClose} />
        </VStack>
      </VStack>
    </Overlay>
  );
}
