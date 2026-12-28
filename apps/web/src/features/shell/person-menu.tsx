"use client";

import {
  DropdownMenu,
  DropdownMenuDivider,
  DropdownMenuItem,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
} from "@astryxdesign/core/DropdownMenu";
import { Icon } from "@astryxdesign/core/Icon";
import { useState } from "react";
import { signOut, useSession } from "@/features/session/session";
import { THEME_MODES, toThemeMode } from "@/lib/choices";
import { FailureNotice } from "@/lib/form";
import { PersonIcon } from "@/lib/icons";
import { fill, messages } from "@/lib/messages";
import { useThemeMode } from "@/lib/theme";
import { takeFocus, type MenuProps } from "./lazy-menu";

/** Large, so it is loaded only when the person opens it. */
export function Menu({ isCollapsed }: Readonly<MenuProps>) {
  const { user } = useSession();
  const [mode, choose] = useThemeMode();
  const [isOpen, setIsOpen] = useState(true); // The press that loaded this file asked for it.
  const [failure, setFailure] = useState<unknown>();
  const leave = (everywhere: boolean) => {
    setFailure(undefined);
    signOut(everywhere).catch(setFailure);
  };
  return (
    <>
      {!!failure && <FailureNotice error={failure} />}
      <DropdownMenu
        button={{
          label: user.name,
          variant: "ghost",
          icon: <Icon icon={PersonIcon} />,
          isIconOnly: isCollapsed,
          ref: takeFocus,
        }}
        isMenuOpen={isOpen}
        onOpenChange={setIsOpen}
        placement="above"
        hasChevron={!isCollapsed}
      >
        <DropdownMenuRadioGroup
          label={messages.theme.label}
          value={mode}
          onChange={(value) => choose(toThemeMode(value))}
        >
          {THEME_MODES.map((one) => (
            <DropdownMenuRadioItem
              key={one}
              value={one}
              label={messages.theme[one]}
            />
          ))}
        </DropdownMenuRadioGroup>
        <DropdownMenuDivider />
        <DropdownMenuItem
          label={messages.navigation.signOut}
          description={fill(messages.navigation.signedInAs, {
            email: user.email,
          })}
          onClick={() => leave(false)}
        />
        <DropdownMenuItem
          label={messages.navigation.signOutEverywhere}
          onClick={() => leave(true)}
        />
      </DropdownMenu>
    </>
  );
}
