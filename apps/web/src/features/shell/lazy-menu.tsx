"use client";

import { Button } from "@astryxdesign/core/Button";
import { Icon } from "@astryxdesign/core/Icon";
import { useState, type ComponentProps, type ComponentType } from "react";
import { FailureNotice } from "@/lib/form";
import { useLoaded } from "@/lib/use-loaded";

export interface MenuProps {
  isCollapsed: boolean;
}

/**
 * For the button of a loaded menu. It replaces the button that was pressed, so it takes over the
 * focus. The menu then gives the focus back to it when it closes.
 */
export function takeFocus(button: HTMLElement | null): void {
  button?.focus();
}

/** A menu button that loads its menu at the first press, and then opens it. */
export function LazyMenu({
  label,
  icon,
  isCollapsed,
  load,
}: Readonly<{
  label: string;
  icon: ComponentProps<typeof Icon>["icon"];
  isCollapsed: boolean;
  /** Must be the same function at every render. */
  load: () => Promise<{ Menu: ComponentType<MenuProps> }>;
}>) {
  const [isWanted, setIsWanted] = useState(false);
  const { part, failure } = useLoaded(load, isWanted);
  if (part) return <part.Menu isCollapsed={isCollapsed} />;
  return (
    <>
      {!!failure && <FailureNotice error={failure} />}
      <Button
        variant="ghost"
        label={label}
        icon={<Icon icon={icon} />}
        isIconOnly={isCollapsed}
        aria-haspopup="menu"
        aria-expanded={false}
        isLoading={isWanted && !failure}
        onClick={() => setIsWanted(true)}
      />
    </>
  );
}
