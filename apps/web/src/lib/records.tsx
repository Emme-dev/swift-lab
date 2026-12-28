"use client";

import { Icon } from "@astryxdesign/core/Icon";
import { Link } from "@astryxdesign/core/Link";
import { Skeleton } from "@astryxdesign/core/Skeleton";
import { VStack } from "@astryxdesign/core/Stack";
import { VisuallyHidden } from "@astryxdesign/core/VisuallyHidden";
import type { ReactNode } from "react";
import { messages } from "./messages";
import { RecordTable } from "./record-table";
import styles from "./records.module.css";
import { useMediaQuery } from "./use-media-query";

export interface Column<Item> {
  key: string;
  header: string;
  /** In pixels. A column without a width takes the room that is left. */
  width?: number;
  show: (item: Item) => ReactNode;
}

export interface RecordsProps<Item> {
  label: string;
  items: readonly Item[];
  columns: Column<Item>[];
  /** The same record on a phone. */
  showOnPhone: (item: Item) => ReactNode;
  /** Whether each row opens something, which an arrow shows. */
  canOpen?: boolean;
}

/** Records in rows: a table on laptops, and a list on phones (docs/DESIGN.md section 7.9). */
export function Records<Item extends { id: string }>(
  props: Readonly<RecordsProps<Item>>,
) {
  const isPhone = useMediaQuery("(max-width: 767px)");
  const { label, items, showOnPhone, canOpen = true } = props;
  return (
    <div className={styles.frame}>
      {isPhone ? (
        <ul className={styles.list} aria-label={label}>
          {items.map((item) => (
            <li key={item.id} className={styles.row}>
              <div className={styles.content}>{showOnPhone(item)}</div>
              {canOpen && <Icon icon="chevronRight" />}
            </li>
          ))}
        </ul>
      ) : (
        <RecordTable {...props} />
      )}
    </div>
  );
}

/** The first letters of a name. The name itself stands beside it. */
export function Initials({ name }: Readonly<{ name: string }>) {
  const words = name.split(/\s+/).filter(Boolean);
  const letters = [words[0], ...words.slice(1).slice(-1)]
    .map((word) => Array.from(word ?? "")[0])
    .join("");
  return (
    <span className={styles.initials} aria-hidden="true">
      {letters.toUpperCase()}
    </span>
  );
}

/** The name of a record. Pressing anywhere on its row follows this link. */
export function OpenLink({
  href,
  children,
}: Readonly<{ href: string; children: string }>) {
  return (
    <Link href={href} weight="semibold" className={styles.open}>
      {children}
    </Link>
  );
}

export function LoadingRecords() {
  return (
    <VStack gap={2} aria-busy="true">
      <VisuallyHidden role="status">{messages.loading}</VisuallyHidden>
      {[0, 1, 2, 3].map((index) => (
        <Skeleton key={index} height="var(--spacing-12)" index={index} />
      ))}
    </VStack>
  );
}
