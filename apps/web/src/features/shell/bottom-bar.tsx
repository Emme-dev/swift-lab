"use client";

import { Icon } from "@astryxdesign/core/Icon";
import { MediaTheme } from "@astryxdesign/core/theme";
import NextLink from "next/link";
import { useState } from "react";
import type { Area } from "@/features/session/session";
import { FailureNotice } from "@/lib/form";
import { messages } from "@/lib/messages";
import { useLoaded } from "@/lib/use-loaded";
import styles from "./bottom-bar.module.css";
import { currentDestination, destinations } from "./destinations";

const loadSheet = () => import("./more-sheet");

export function BottomBar({
  area,
  pathname,
}: Readonly<{ area: Area; pathname: string }>) {
  const [isOpen, setIsOpen] = useState(false);
  const [isWanted, setIsWanted] = useState(false);
  const { part, failure } = useLoaded(loadSheet, isWanted);
  const current = currentDestination(area, pathname);
  return (
    <>
      {!!failure && <FailureNotice error={failure} />}
      <nav className={styles.bar} aria-label={messages.navigation.label}>
        <MediaTheme mode="dark">
          <ul className={styles.list}>
            {destinations[area].map(({ path, shortLabel, icon }) => (
              <li key={path} className={styles.item}>
                <NextLink
                  href={path}
                  className={styles.target}
                  aria-current={path === current?.path ? "page" : undefined}
                >
                  <Icon icon={icon} />
                  {shortLabel}
                </NextLink>
              </li>
            ))}
            <li className={styles.item}>
              <button
                type="button"
                className={styles.target}
                aria-haspopup="dialog"
                aria-expanded={isOpen}
                aria-busy={isWanted && !part && !failure}
                onClick={() => {
                  setIsWanted(true);
                  setIsOpen(true);
                }}
              >
                <Icon icon="moreHorizontal" />
                {messages.navigation.more}
              </button>
            </li>
          </ul>
        </MediaTheme>
      </nav>
      {part && (
        <part.MoreSheet area={area} isOpen={isOpen} onOpenChange={setIsOpen} />
      )}
    </>
  );
}
