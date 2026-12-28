import { Text } from "@astryxdesign/core/Text";
import type { ComponentType, SVGProps } from "react";
import styles from "./status-label.module.css";

/** A state in words with an icon. It is neutral, because colours only say how work is going. */
export function StatusLabel({
  label,
  icon: Icon,
}: Readonly<{ label: string; icon: ComponentType<SVGProps<SVGSVGElement>> }>) {
  return (
    <span className={styles.label}>
      <Icon />
      <Text color="inherit" weight="medium">
        {label}
      </Text>
    </span>
  );
}
