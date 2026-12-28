import { Icon } from "@astryxdesign/core/Icon";
import { VisuallyHidden } from "@astryxdesign/core/VisuallyHidden";
import { work } from "../../messages/en-work";
import type { RecordsProps } from "./records";
import styles from "./records.module.css";

/**
 * Use `Records`, which shows this on laptops. Astryx's `Table` brings a data grid and menus, 66 KB in
 * all, which takes the users and processes pages over the size limit in docs/DESIGN.md section 14.
 */
export function RecordTable<Item extends { id: string }>({
  label,
  items,
  columns,
  canOpen = true,
}: Readonly<RecordsProps<Item>>) {
  return (
    <table className={styles.table} aria-label={label}>
      <thead>
        <tr>
          {columns.map(({ key, header, width }) => (
            <th key={key} scope="col" style={{ width }}>
              {header}
            </th>
          ))}
          {canOpen && (
            <th scope="col" className={styles.arrow}>
              <VisuallyHidden>{work.lists.open}</VisuallyHidden>
            </th>
          )}
        </tr>
      </thead>
      <tbody>
        {items.map((item) => (
          <tr key={item.id}>
            {columns.map(({ key, show }) => (
              <td key={key}>{show(item)}</td>
            ))}
            {canOpen && (
              <td>
                <Icon icon="chevronRight" />
              </td>
            )}
          </tr>
        ))}
      </tbody>
    </table>
  );
}
