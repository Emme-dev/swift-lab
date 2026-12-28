"use client";

import { Button } from "@astryxdesign/core/Button";
import { TextInput } from "@astryxdesign/core/TextInput";
import { useState, type ComponentProps } from "react";
import { EyeIcon, EyeOffIcon } from "@/lib/icons";
import { messages } from "@/lib/messages";
import { HintedInput } from "./parts";
import styles from "./parts.module.css";

export const checkNewPassword = (value: string): string | undefined => {
  const { length } = Array.from(value); // Counts letters as the core does.
  return length >= 12 && length <= 200 ? undefined : messages.password.length;
};

export function PasswordField({
  hint,
  ...field
}: Readonly<
  Omit<ComponentProps<typeof TextInput>, "type"> & { id: string; hint?: string }
>) {
  const [isShown, setIsShown] = useState(false);
  const input = {
    ...field,
    type: isShown ? "text" : "password",
    autoCapitalize: "none",
    hasAutoCorrect: false,
    hasSpellCheck: false,
  } as const;
  return (
    <div className={styles.password}>
      {hint ? (
        <HintedInput {...input} hint={hint} />
      ) : (
        <TextInput {...input} statusVariant="detached" />
      )}
      <Button
        className={styles.eye}
        variant="ghost"
        size="lg"
        isIconOnly
        icon={isShown ? <EyeOffIcon /> : <EyeIcon />}
        label={messages.password.show}
        aria-pressed={isShown}
        isDisabled={field.isDisabled}
        onClick={() => setIsShown(!isShown)}
      />
    </div>
  );
}
