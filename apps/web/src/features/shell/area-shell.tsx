"use client";

import { Stack, VStack } from "@astryxdesign/core/Stack";
import dynamic from "next/dynamic";
import { usePathname } from "next/navigation";
import { useEffect, type ReactNode } from "react";
import { areaOf, useSession } from "@/features/session/session";
import { remember } from "@/lib/choices";
import { messages } from "@/lib/messages";
import { NoAccess } from "@/lib/notices";
import { useMediaQuery } from "@/lib/use-media-query";
import styles from "./area-shell.module.css";
import { BottomBar } from "./bottom-bar";

// Phones never load the sidebar.
const Sidebar = dynamic(() =>
  import("./sidebar").then(({ Sidebar }) => Sidebar),
);

/**
 * The frame of the four areas: a sidebar on laptops and a bottom bar on phones. It is made without
 * Astryx's `AppShell`, which adds 40 KB of script to every page (DD-13).
 */
export function AreaShell({ children }: Readonly<{ children: ReactNode }>) {
  const { areas } = useSession();
  const pathname = usePathname();
  const isPhone = useMediaQuery("(max-width: 767px)");
  const isTablet = useMediaQuery("(max-width: 1023px)");
  const asked = areaOf(pathname);
  const mayOpen = asked !== undefined && areas.includes(asked);

  useEffect(() => {
    if (mayOpen) remember("area", asked);
  }, [asked, mayOpen]);

  if (asked === undefined) return children; // The start page only decides where to go.

  // The core refuses the data too. This only spares people a page that cannot work.
  const area = mayOpen ? asked : areas[0];
  return (
    <Stack
      direction={isPhone ? "vertical" : "horizontal"}
      className={isPhone ? undefined : styles.laptop}
    >
      <a href="#content" className={styles.skip}>
        {messages.navigation.skip}
      </a>
      {!isPhone && area && (
        <Sidebar area={area} pathname={pathname} isCollapsed={isTablet} />
      )}
      <VStack
        as="main"
        id="content"
        tabIndex={-1}
        gap={6}
        className={
          isPhone ? `${styles.content} ${styles.phone}` : styles.content
        }
      >
        {mayOpen ? children : <NoAccess />}
      </VStack>
      {isPhone && area && <BottomBar area={area} pathname={pathname} />}
    </Stack>
  );
}
