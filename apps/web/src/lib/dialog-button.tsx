"use client";

import { Button } from "@astryxdesign/core/Button";
import {
  useEffect,
  useRef,
  useState,
  type ComponentProps,
  type ReactNode,
} from "react";
import { OutlinedButton } from "./buttons";
import { FailureNotice } from "./form";

/** A button that loads what it opens at the first press, and gets the focus back afterwards. */
export function DialogButton<Part>({
  load,
  children,
  isOutlined = false,
  ...button
}: Readonly<
  Omit<ComponentProps<typeof Button>, "onClick" | "children" | "ref"> & {
    load: () => Promise<Part>;
    children: (part: Part, close: () => void) => ReactNode;
    isOutlined?: boolean;
  }
>) {
  const [part, setPart] = useState<{ loaded: Part }>();
  const [isLoading, setIsLoading] = useState(false);
  const [isOpen, setIsOpen] = useState(false);
  const [failure, setFailure] = useState<unknown>();
  const opener = useRef<HTMLButtonElement>(null);

  async function open(): Promise<void> {
    setFailure(undefined);
    setIsLoading(true);
    try {
      const loaded = await load();
      setPart({ loaded });
      setIsOpen(true);
    } catch (error) {
      setFailure(error);
    } finally {
      setIsLoading(false);
    }
  }
  useEffect(() => {
    if (!isOpen) return;
    const button = opener.current;
    return () => {
      // The dialog holds the focus until it is gone, and the button may be gone with it.
      setTimeout(() => {
        if (button?.isConnected) button.focus();
        else document.querySelector("main")?.focus();
      });
    };
  }, [isOpen]);

  const Shown = isOutlined ? OutlinedButton : Button;
  return (
    <>
      {!!failure && <FailureNotice error={failure} />}
      <Shown
        ref={opener}
        size="lg"
        aria-haspopup="dialog"
        {...button}
        isLoading={isLoading}
        onClick={() => void open()}
      />
      {isOpen && part && children(part.loaded, () => setIsOpen(false))}
    </>
  );
}
