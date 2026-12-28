import type { Schemas } from "./api-client";
import type { Option } from "./select";

interface Page<Item> {
  items: Item[];
  nextCursor?: string;
}
export const LARGEST_PAGE = 100;

/** Reads every page of a list that people choose from. */
export async function readAll<Item>(
  read: (cursor: string | undefined) => Promise<Page<Item>>,
): Promise<Item[]> {
  const items: Item[] = [];
  let cursor: string | undefined;
  do {
    const page = await read(cursor);
    items.push(...page.items);
    cursor = page.nextCursor;
  } while (cursor);
  return items;
}

export const toOptions = (items: readonly Schemas["Ref"][]): Option[] =>
  items.map(({ id, name }) => ({ value: id, label: name }));

/** Adds what is chosen now if it can no longer be chosen, so that a form does not hide it. */
export function withCurrent(
  options: readonly Option[],
  current: Option | undefined,
): Option[] {
  return !current || options.some(({ value }) => value === current.value)
    ? [...options]
    : [current, ...options];
}

/** For example "27 Dec 2026, 07:45". */
export const showTime = (at: string, timeZone: string): string =>
  new Intl.DateTimeFormat("en-GB", {
    dateStyle: "medium",
    timeStyle: "short",
    timeZone,
  }).format(new Date(at));
