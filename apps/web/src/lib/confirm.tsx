"use client";

import { AlertDialog } from "@astryxdesign/core/AlertDialog";
import { useState } from "react";

/** Asks before something that cannot be undone. A failure is shown on the page, not here. */
export function Confirm({
  title,
  text,
  actionLabel,
  action,
  onFailure,
  onClose,
}: Readonly<{
  title: string;
  text: string;
  actionLabel: string;
  action: () => Promise<void>;
  onFailure: (error: unknown) => void;
  onClose: () => void;
}>) {
  const [isWorking, setIsWorking] = useState(false);
  async function work(): Promise<void> {
    if (isWorking) return;
    setIsWorking(true);
    onFailure(undefined);
    try {
      await action();
    } catch (error) {
      onFailure(error);
    }
    onClose();
  }
  return (
    <AlertDialog
      isOpen
      onOpenChange={onClose}
      title={title}
      description={text}
      actionLabel={actionLabel}
      isActionLoading={isWorking}
      onAction={() => void work()}
    />
  );
}
