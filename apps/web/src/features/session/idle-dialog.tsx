"use client";

import { Button } from "@astryxdesign/core/Button";
import { Dialog, DialogHeader } from "@astryxdesign/core/Dialog";
import { Layout, LayoutContent, LayoutFooter } from "@astryxdesign/core/Layout";
import { HStack, VStack } from "@astryxdesign/core/Stack";
import { Text } from "@astryxdesign/core/Text";
import { useState } from "react";
import { ApiError, call } from "@/lib/api-client";
import { FailureNotice } from "@/lib/form";
import { messages } from "@/lib/messages";
import { signOut } from "./session";

export function IdleDialog({
  isLimit,
  onChecked,
  onClose,
}: Readonly<{
  /** The session ends whatever the person does. */
  isLimit: boolean;
  /** Reads the session again. */
  onChecked: () => Promise<void>;
  onClose: () => void;
}>) {
  const [failure, setFailure] = useState<unknown>();

  async function stay(): Promise<void> {
    setFailure(undefined);
    try {
      // Reading the session is not activity, but any other request is.
      await call("get", "/departments");
      await onChecked();
    } catch (error) {
      if (error instanceof ApiError && error.isSignedOut) await onChecked();
      else setFailure(error);
    }
  }

  return (
    <Dialog isOpen onOpenChange={() => undefined} purpose="required">
      <Layout
        height="auto"
        header={<DialogHeader title={messages.session.endingTitle} />}
        content={
          <LayoutContent>
            <VStack gap={4}>
              <Text>
                {isLimit
                  ? messages.session.limitText
                  : messages.session.endingText}
              </Text>
              {!!failure && <FailureNotice error={failure} />}
            </VStack>
          </LayoutContent>
        }
        footer={
          <LayoutFooter>
            <HStack gap={2} justify="end" wrap="wrap">
              <Button
                label={messages.session.signOutNow}
                clickAction={() => signOut(false).catch(setFailure)}
              />
              <Button
                variant="primary"
                label={
                  isLimit ? messages.session.understood : messages.session.stay
                }
                clickAction={isLimit ? onClose : stay}
              />
            </HStack>
          </LayoutFooter>
        }
      />
    </Dialog>
  );
}
