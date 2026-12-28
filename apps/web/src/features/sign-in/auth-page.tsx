import { VStack } from "@astryxdesign/core/Stack";
import { Text } from "@astryxdesign/core/Text";
import type { ReactNode } from "react";
import { CheckIcon } from "@/lib/icons";
import { fill, messages } from "@/lib/messages";
import { ThemeButton } from "@/lib/theme";
import styles from "./auth-page.module.css";

export interface Progress {
  /** Counts from 1. After the last step, the person is signed in. */
  current: number;
  /** The name of each step, and what it says once it is done. */
  steps: readonly { name: string; done: string }[];
}

/** The frame of the pages that work without signing in: one column on a phone, a card on a laptop. */
export function AuthPage({
  progress,
  children,
}: Readonly<{ progress?: Progress; children: ReactNode }>) {
  return (
    <div className={styles.page}>
      <Lines />
      <header className={styles.header}>
        <div className={styles.logo} role="img" aria-label={messages.appName}>
          <span className={styles.tile} />
          <span className={styles.swift} />
          <span className={styles.labb} />
        </div>
        {progress && <Steps {...progress} />}
        <div className={styles.theme}>
          <ThemeButton />
        </div>
      </header>
      <main className={styles.main}>
        {progress && <Bars {...progress} />}
        <div className={styles.content}>{children}</div>
        <div className={styles.help}>
          <Text type="supporting" color="secondary">
            {messages.signIn.help}
          </Text>
        </div>
      </main>
    </div>
  );
}

/** For phones. Laptops show the names of the steps instead. */
function Bars({ current, steps }: Readonly<Progress>) {
  return (
    <div className={styles.progress}>
      <Text type="supporting" color="secondary">
        {current > steps.length
          ? messages.signIn.stepsDone
          : fill(messages.signIn.step, { current, count: steps.length })}
      </Text>
      <div className={styles.bars} aria-hidden="true">
        {steps.map(({ name }, index) => (
          <span
            key={name}
            className={index < current ? styles.reached : undefined}
          />
        ))}
      </div>
    </div>
  );
}

function Steps({ current, steps }: Readonly<Progress>) {
  return (
    <ol className={styles.steps} aria-label={messages.signIn.stepsLabel}>
      {steps.map(({ name, done }, index) => {
        const isDone = index + 1 < current;
        const isCurrent = index + 1 === current;
        return (
          <li
            key={index}
            aria-current={isCurrent ? "step" : undefined}
            className={`${styles.step} ${isDone ? styles.done : isCurrent ? styles.current : ""}`}
          >
            <span className={styles.marker} aria-hidden="true">
              {isDone ? (
                <CheckIcon />
              ) : (
                <Text type="supporting" color="inherit" weight="semibold">
                  {index + 1}
                </Text>
              )}
            </span>
            <VStack className={styles.detail}>
              <Text color="inherit" weight={isCurrent ? "semibold" : "normal"}>
                {name}
              </Text>
              <Text type="supporting" color="inherit">
                {isDone
                  ? done
                  : isCurrent
                    ? messages.signIn.stepNow
                    : messages.signIn.stepToDo}
              </Text>
            </VStack>
          </li>
        );
      })}
    </ol>
  );
}

/** One line that crosses itself. The wider line in the page's colour makes the gap. */
function Lines() {
  return (
    <>
      <svg
        className={`${styles.lines} ${styles.phoneLines}`}
        viewBox="0 0 360 800"
        preserveAspectRatio="xMidYMid slice"
        fill="none"
        strokeWidth={32}
        aria-hidden="true"
      >
        <path
          className={styles.line}
          d="M94 513l-14-13c-40-45 10-100 70-95 90 7 170 65 240 155 70 90 250 140 430 80"
        />
        <path
          className={styles.gap}
          strokeWidth={48}
          d="M820 300c-100 170-340 180-430 30-30-50-70-68-95-50-40 30-20 120-55 180-30 60-120 80-160 40"
        />
        <path
          className={styles.line}
          d="M820 300c-100 170-340 180-430 30-30-50-70-68-95-50-40 30-20 120-55 180-30 60-120 80-160 40"
        />
        <path
          className={styles.line}
          d="M-30 600c90 20 140 100 120 160-15 50-70 70-120 70"
        />
      </svg>
      <svg
        className={`${styles.lines} ${styles.laptopLines}`}
        viewBox="0 0 1440 900"
        preserveAspectRatio="xMidYMid slice"
        fill="none"
        strokeWidth={56}
        aria-hidden="true"
      >
        <path
          className={styles.line}
          d="M1040 540l-20 0c-120-6-140-160-20-170 160-12 330 100 520 290"
        />
        <path
          className={styles.gap}
          strokeWidth={72}
          d="M1520 330c-70-140-145-185-200-160-70 32-50 160-90 260-35 85-110 115-210 110"
        />
        <path
          className={styles.line}
          d="M1520 330c-70-140-145-185-200-160-70 32-50 160-90 260-35 85-110 115-210 110"
        />
        <path className={styles.line} d="M360 500c120 45 235 160 240 460" />
      </svg>
    </>
  );
}
