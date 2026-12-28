import type { ComponentType, SVGProps } from "react";
import type { Area } from "@/features/session/session";
import { HomeIcon, InboxIcon, PeopleIcon, ProcessIcon } from "@/lib/icons";
import { messages } from "@/lib/messages";

export interface Destination {
  path: string;
  label: string;
  /** For the bottom bar, where there is little room. */
  shortLabel: string;
  icon: ComponentType<SVGProps<SVGSVGElement>>;
}

const { navigation } = messages;

/** Only screens that exist. docs/DESIGN.md section 6.2 lists the ones that later phases add. */
export const destinations: Record<Area, readonly Destination[]> = {
  workspace: [
    {
      path: "/app",
      label: navigation.inbox,
      shortLabel: navigation.inbox,
      icon: InboxIcon,
    },
  ],
  studio: [
    {
      path: "/studio",
      label: navigation.processes,
      shortLabel: navigation.processes,
      icon: ProcessIcon,
    },
  ],
  portal: [
    {
      path: "/portal",
      label: navigation.home,
      shortLabel: navigation.home,
      icon: HomeIcon,
    },
  ],
  admin: [
    {
      path: "/admin",
      label: navigation.users,
      shortLabel: navigation.usersShort,
      icon: PeopleIcon,
    },
  ],
};

/** The destination that a page belongs to: the longest path that contains it. */
export function currentDestination(
  area: Area,
  pathname: string,
): Destination | undefined {
  return destinations[area]
    .filter(({ path }) => pathname === path || pathname.startsWith(`${path}/`))
    .sort((a, b) => b.path.length - a.path.length)[0];
}
