"use client";

import { useToast } from "@astryxdesign/core/Toast";
import { useEffect, useEffectEvent } from "react";

/** Says once that something is done. Use `useDone`, which loads this when it is needed. */
export function Toaster({ text }: Readonly<{ text: string }>) {
  const showToast = useToast();
  const show = useEffectEvent(() => {
    showToast({ body: text });
  });
  useEffect(() => show(), []);
  return null;
}
