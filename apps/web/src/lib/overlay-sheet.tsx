"use client";

import { BottomSheet } from "@astryxdesign/core/BottomSheet";
import { Button } from "@astryxdesign/core/Button";
import { Icon } from "@astryxdesign/core/Icon";
import { HStack, VStack } from "@astryxdesign/core/Stack";
import { Heading } from "@astryxdesign/core/Text";
import { work } from "../../messages/en-work";
import type { OverlayProps } from "./overlay";

export function OverlaySheet({
  title,
  onClose,
  children,
}: Readonly<OverlayProps>) {
  return (
    <BottomSheet
      isOpen
      onOpenChange={onClose}
      label={title}
      purpose="form"
      height="hug"
      padding={4}
    >
      <VStack gap={4}>
        <HStack justify="between" align="center" gap={2}>
          <Heading level={2}>{title}</Heading>
          <Button
            variant="ghost"
            label={work.close}
            icon={<Icon icon="close" />}
            isIconOnly
            onClick={onClose}
          />
        </HStack>
        {children}
      </VStack>
    </BottomSheet>
  );
}
