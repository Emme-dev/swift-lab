"use client";

import NextLink from "next/link";
import type { ReactNode } from "react";
import { PageHeader } from "@/features/shell/page-header";
import { work } from "../../../messages/en-work";
import styles from "./admin-header.module.css";

const tabs = [
  { name: "users", href: "/admin" },
  { name: "departments", href: "/admin/departments" },
] as const;

/**
 * The title and the two tabs that users and departments share. The tabs are links to pages. Astryx's
 * `TabList` adds 24 KB, which takes the users page over its size limit.
 */
export function AdminHeader({
  tab,
  action,
}: Readonly<{ tab: "users" | "departments"; action: ReactNode }>) {
  return (
    <>
      <PageHeader
        title={work.users.title}
        text={work[tab].text}
        action={action}
      />
      <nav className={styles.tabs} aria-label={work.users.tabs}>
        {tabs.map(({ name, href }) => (
          <NextLink
            key={name}
            href={href}
            aria-current={name === tab ? "page" : undefined}
          >
            {work[name].tab}
          </NextLink>
        ))}
      </nav>
    </>
  );
}
