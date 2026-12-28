"use client";

import { Icon } from "@astryxdesign/core/Icon";
import { SideNavItem, SideNavSection } from "@astryxdesign/core/SideNav";
import { VStack } from "@astryxdesign/core/Stack";
import { Text } from "@astryxdesign/core/Text";
import { MediaTheme } from "@astryxdesign/core/theme";
import NextLink from "next/link";
import { useSession, type Area } from "@/features/session/session";
import { AreasIcon, PersonIcon } from "@/lib/icons";
import { fill, messages } from "@/lib/messages";
import bar from "./bottom-bar.module.css";
import { currentDestination, destinations } from "./destinations";
import { LazyMenu } from "./lazy-menu";
import styles from "./sidebar.module.css";

const loadAreas = () => import("./area-menu");
const loadPerson = () => import("./person-menu");

/**
 * Laptops, and tablets as a narrow rail. Astryx's `SideNav` container is left out, because it alone
 * adds 43 KB of script to every page (DD-13).
 */
export function Sidebar({
  area,
  pathname,
  isCollapsed,
}: Readonly<{ area: Area; pathname: string; isCollapsed: boolean }>) {
  const { areas, tenant, user } = useSession();
  const current = currentDestination(area, pathname);
  return (
    <VStack
      as="nav"
      aria-label={messages.navigation.label}
      className={isCollapsed ? styles.rail : styles.sidebar}
      gap={4}
    >
      <MediaTheme mode="dark">
        <VStack gap={1}>
          {!isCollapsed && (
            <Text weight="semibold" maxLines={2} className={styles.name}>
              {tenant.name}
            </Text>
          )}
          {areas.length > 1 && (
            <LazyMenu
              label={fill(messages.navigation.switchAreaFrom, {
                area: messages.areas[area],
              })}
              icon={AreasIcon}
              isCollapsed={isCollapsed}
              load={loadAreas}
            />
          )}
        </VStack>
        <div className={styles.destinations}>
          {isCollapsed ? (
            <ul className={styles.list}>
              {destinations[area].map(({ path, shortLabel, icon }) => (
                <li key={path} className={styles.item}>
                  <NextLink
                    href={path}
                    className={bar.target}
                    aria-current={path === current?.path ? "page" : undefined}
                  >
                    <Icon icon={icon} />
                    {shortLabel}
                  </NextLink>
                </li>
              ))}
            </ul>
          ) : (
            <SideNavSection title={messages.areas[area]} isHeaderHidden>
              {destinations[area].map(({ path, label, icon }) => (
                <SideNavItem
                  key={path}
                  label={label}
                  href={path}
                  icon={icon}
                  isSelected={path === current?.path}
                />
              ))}
            </SideNavSection>
          )}
        </div>
        <LazyMenu
          label={user.name}
          icon={PersonIcon}
          isCollapsed={isCollapsed}
          load={loadPerson}
        />
      </MediaTheme>
    </VStack>
  );
}
