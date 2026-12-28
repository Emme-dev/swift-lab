import { messages } from "../../messages/en";

export { messages };

/** Fills the named places of a message, such as `{email}`. */
export function fill(
  text: string,
  values: Readonly<Record<string, string | number>>,
): string {
  return text.replace(/\{(\w+)\}/g, (place, name: string) =>
    name in values ? String(values[name]) : place,
  );
}
