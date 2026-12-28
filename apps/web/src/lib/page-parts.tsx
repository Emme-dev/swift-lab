"use client";

import { Button } from "@astryxdesign/core/Button";
import { EmptyState } from "@astryxdesign/core/EmptyState";
import { Link } from "@astryxdesign/core/Link";
import { VStack } from "@astryxdesign/core/Stack";
import { Heading, Text } from "@astryxdesign/core/Text";
import type { ReactNode } from "react";
import { work } from "../../messages/en-work";
import { ApiError } from "./api-client";
import { OutlinedButton } from "./buttons";
import { explain } from "./form";
import { fill, messages } from "./messages";
import { NoAccess } from "./notices";
import styles from "./page-parts.module.css";
import { useMediaQuery } from "./use-media-query";
import { BackIcon } from "./work-icons";

/** The search field and two selects above a list. */
export function Filters({ children }: Readonly<{ children: ReactNode }>) {
  return (
    <search className={styles.filters} aria-label={work.lists.filters}>
      {children}
    </search>
  );
}

/** A titled part of a page. */
export function Panel({
  title,
  children,
}: Readonly<{ title: string; children: ReactNode }>) {
  return (
    <VStack as="section" gap={4} className={styles.panel}>
      <Heading level={2}>{title}</Heading>
      {children}
    </VStack>
  );
}

/** A button below content. On phones it is as wide as the content. */
export function Action({ children }: Readonly<{ children: ReactNode }>) {
  return <div className={styles.action}>{children}</div>;
}

/** A wide part, with a narrow one beside it when there is room. */
export function Columns({ children }: Readonly<{ children: ReactNode }>) {
  return <div className={styles.columns}>{children}</div>;
}

/** The way back: breadcrumbs on laptops, and one link on phones. */
export function Trail({
  href,
  parent,
  back,
  current,
}: Readonly<{ href: string; parent: string; back: string; current: string }>) {
  const isPhone = useMediaQuery("(max-width: 767px)");
  return (
    <nav className={styles.trail} aria-label={work.trail}>
      {isPhone ? (
        <Link href={href} weight="semibold">
          <BackIcon />
          {back}
        </Link>
      ) : (
        <>
          <Link href={href}>{parent}</Link>
          <Text color="secondary" aria-hidden="true">
            /
          </Text>
          <Text aria-current="page" maxLines={1}>
            {current}
          </Text>
        </>
      )}
    </nav>
  );
}

/** Takes the place of content that could not be loaded. */
export function LoadFailure({
  title,
  error,
  isRetrying,
  onRetry,
}: Readonly<{
  title: string;
  error: unknown;
  isRetrying: boolean;
  onRetry: () => void;
}>) {
  // An unknown ID, and one of another workspace, are both answered with 404.
  if (error instanceof ApiError && error.status === 404) return <NoAccess />;
  const { message, reference, wait } = explain(error);
  return (
    <VStack align="center" gap={2} role="alert" className={styles.panel}>
      <EmptyState
        headingLevel={2}
        title={title}
        description={[message, wait].filter(Boolean).join(" ")}
        actions={
          <Button
            variant="primary"
            size="lg"
            label={messages.tryAgain}
            isLoading={isRetrying}
            onClick={onRetry}
          />
        }
      />
      {reference && (
        <Text type="supporting" wordBreak="break-word">
          {fill(messages.errors.reference, { reference })}
        </Text>
      )}
    </VStack>
  );
}

/** Says why a list is empty, and what to do about it. */
export function EmptyPanel({
  title,
  text,
  action,
}: Readonly<{ title: string; text: string; action?: ReactNode }>) {
  return (
    <div className={styles.panel}>
      <EmptyState
        headingLevel={2}
        title={title}
        description={text}
        actions={action}
      />
    </div>
  );
}

export function NoMatches({ onClear }: Readonly<{ onClear: () => void }>) {
  return (
    <EmptyPanel
      title={work.lists.noMatchesTitle}
      text={work.lists.noMatchesText}
      action={
        <OutlinedButton
          width="auto"
          label={work.lists.clearFilters}
          onClick={onClear}
        />
      }
    />
  );
}
