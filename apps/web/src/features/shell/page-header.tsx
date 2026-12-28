import { VStack } from "@astryxdesign/core/Stack";
import { Heading, Text } from "@astryxdesign/core/Text";
import type { ReactNode } from "react";
import styles from "./page-header.module.css";

export function PageHeader({
  title,
  text,
  status,
  action,
}: Readonly<{
  title: string;
  text?: string;
  status?: ReactNode;
  /** The main action of the page. */
  action?: ReactNode;
}>) {
  return (
    <div className={styles.header}>
      <VStack gap={1}>
        <Heading level={1}>{title}</Heading>
        {text && (
          <Text color="secondary" wordBreak="break-word">
            {text}
          </Text>
        )}
      </VStack>
      {status}
      {action && <div className={styles.action}>{action}</div>}
    </div>
  );
}
