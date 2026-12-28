import { Button } from "@astryxdesign/core/Button";
import { Spinner } from "@astryxdesign/core/Spinner";
import { VisuallyHidden } from "@astryxdesign/core/VisuallyHidden";
import type { ComponentProps } from "react";
import styles from "./buttons.module.css";

/** The main button of a form. While it works, it says so instead of only turning. */
export function SubmitButton({
  label,
  busyLabel,
  isBusy,
  isDisabled,
  width = "100%",
}: Readonly<{
  label: string;
  busyLabel: string;
  isBusy: boolean;
  isDisabled?: boolean;
  width?: string;
}>) {
  return (
    <>
      <Button
        type="submit"
        variant="primary"
        size="lg"
        width={width}
        label={isBusy ? busyLabel : label}
        icon={isBusy ? <Spinner size="sm" shade="inherit" /> : undefined}
        aria-busy={isBusy || undefined}
        isDisabled={isDisabled}
      />
      <VisuallyHidden role="status">{isBusy ? busyLabel : ""}</VisuallyHidden>
    </>
  );
}

export function OutlinedButton(
  props: Readonly<Omit<ComponentProps<typeof Button>, "variant">>,
) {
  return (
    <Button size="lg" width="100%" className={styles.outlined} {...props} />
  );
}
