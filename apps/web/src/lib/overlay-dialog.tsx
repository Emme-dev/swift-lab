"use client";

import { Dialog, DialogHeader } from "@astryxdesign/core/Dialog";
import { Layout, LayoutContent } from "@astryxdesign/core/Layout";
import type { OverlayProps } from "./overlay";

export function OverlayDialog({
  title,
  onClose,
  children,
}: Readonly<OverlayProps>) {
  return (
    <Dialog
      isOpen
      onOpenChange={onClose}
      purpose="form"
      width={480}
      maxHeight="90dvh"
    >
      <Layout
        height="auto"
        header={<DialogHeader title={title} onOpenChange={onClose} />}
        content={<LayoutContent>{children}</LayoutContent>}
      />
    </Dialog>
  );
}
