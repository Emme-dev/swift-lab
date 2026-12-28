"use client";

import {
  DropdownMenu,
  DropdownMenuItem,
} from "@astryxdesign/core/DropdownMenu";
import { Icon } from "@astryxdesign/core/Icon";
import { usePathname, useRouter } from "next/navigation";
import { useState } from "react";
import { areaOf, areaPaths, useSession } from "@/features/session/session";
import { AreasIcon } from "@/lib/icons";
import { fill, messages } from "@/lib/messages";
import { destinations } from "./destinations";
import { takeFocus, type MenuProps } from "./lazy-menu";

/** Large, so it is loaded only when the person opens it. */
export function Menu({ isCollapsed }: Readonly<MenuProps>) {
  const { areas } = useSession();
  const router = useRouter();
  const area = areaOf(usePathname()) ?? areas[0];
  const [isOpen, setIsOpen] = useState(true); // The press that loaded this file asked for it.
  if (!area) return null;
  return (
    <DropdownMenu
      button={{
        label: fill(messages.navigation.switchAreaFrom, {
          area: messages.areas[area],
        }),
        variant: "ghost",
        icon: <Icon icon={AreasIcon} />,
        isIconOnly: isCollapsed,
        ref: takeFocus,
      }}
      isMenuOpen={isOpen}
      onOpenChange={setIsOpen}
      placement="below"
      hasChevron={!isCollapsed}
    >
      {areas.map((one) => (
        <DropdownMenuItem
          key={one}
          label={messages.areas[one]}
          icon={destinations[one][0].icon}
          onClick={() => router.push(areaPaths[one])}
        />
      ))}
    </DropdownMenu>
  );
}
