import { HStack, VStack } from "@astryxdesign/core/Stack";
import { Text } from "@astryxdesign/core/Text";
import { MediaTheme } from "@astryxdesign/core/theme";
import type { ReactNode } from "react";
import { messages } from "@/lib/messages";
import { ThemeSwitch } from "@/lib/theme";
import styles from "./auth-page.module.css";

/** The frame of the pages that work without signing in: one narrow column. */
export function AuthPage({ children }: Readonly<{ children: ReactNode }>) {
  return (
    <VStack minHeight="100dvh">
      <HStack as="header" justify="center" className={styles.header}>
        <MediaTheme mode="dark">
          <HStack width="100%" maxWidth={400}>
            <Text type="large" weight="semibold">
              {messages.appName}
            </Text>
          </HStack>
        </MediaTheme>
      </HStack>
      <VStack as="main" align="center" padding={4} paddingBlock={8}>
        <VStack width="100%" maxWidth={400} gap={8}>
          {children}
          <HStack>
            <ThemeSwitch />
          </HStack>
        </VStack>
      </VStack>
    </VStack>
  );
}
