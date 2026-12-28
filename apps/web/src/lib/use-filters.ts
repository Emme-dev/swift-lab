import { useSearchParams } from "next/navigation";

/**
 * Keeps the filters of a list in the address, so that reloading and sharing keep them. The browser's
 * own history is used, because asking the server for the page again would only cost time.
 */
export function useFilters<Name extends string>(
  names: readonly Name[],
): {
  filters: Record<Name, string>;
  isFiltered: boolean;
  setFilter: (name: Name, value: string) => void;
  clearFilters: () => void;
} {
  const given = useSearchParams();
  const filters = Object.fromEntries(
    names.map((name) => [name, given.get(name)?.trim().slice(0, 200) ?? ""]),
  ) as Record<Name, string>;
  const write = (change: (values: URLSearchParams) => void) => {
    // Read now, because a search waits a moment and another filter may have changed since.
    const values = new URLSearchParams(window.location.search);
    change(values);
    const text = values.toString();
    window.history.replaceState(
      null,
      "",
      window.location.pathname + (text && `?${text}`),
    );
  };
  return {
    filters,
    isFiltered: names.some((name) => filters[name] !== ""),
    setFilter: (name, value) =>
      write((values) =>
        value.trim() ? values.set(name, value.trim()) : values.delete(name),
      ),
    clearFilters: () =>
      write((values) => names.forEach((name) => values.delete(name))),
  };
}
