"use client";

import { CheckboxInput } from "@astryxdesign/core/CheckboxInput";
import { VStack } from "@astryxdesign/core/Stack";
import { TextInput } from "@astryxdesign/core/TextInput";
import { useState, type ComponentProps } from "react";
import { messages } from "@/lib/messages";

export const checkNewPassword = (value: string): string | undefined => {
  const { length } = Array.from(value); // Counts letters as the core does.
  return length >= 12 && length <= 200 ? undefined : messages.password.length;
};

export function PasswordField(
  props: Readonly<Omit<ComponentProps<typeof TextInput>, "type">>,
) {
  const [isShown, setIsShown] = useState(false);
  return (
    <VStack gap={2}>
      <TextInput
        {...props}
        type={isShown ? "text" : "password"}
        autoCapitalize="none"
        hasAutoCorrect={false}
        hasSpellCheck={false}
      />
      <CheckboxInput
        label={messages.password.show}
        value={isShown}
        onChange={setIsShown}
      />
    </VStack>
  );
}
