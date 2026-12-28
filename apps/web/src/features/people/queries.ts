import {
  infiniteQueryOptions,
  queryOptions,
  useQueryClient,
} from "@tanstack/react-query";
import { sessionQuery, useSession } from "@/features/session/session";
import { call, type Schemas } from "@/lib/api-client";
import { LARGEST_PAGE, readAll } from "@/lib/lists";

export type User = Schemas["User"];
export type Department = Schemas["Department"];

export const departmentsQuery = queryOptions({
  queryKey: ["departments"],
  queryFn: ({ signal }) =>
    readAll((cursor) =>
      call("get", "/departments", {
        query: { limit: LARGEST_PAGE, cursor },
        signal,
      }),
    ),
});

export const roleFilters = [
  "tenant_admin",
  "process_owner",
  "builder",
  "manager",
  "staff",
] as const;
export const statusFilters = ["active", "invited", "deactivated"] as const;

/** Anyone can write anything in an address, and the core refuses a filter that does not exist. */
const known = <Value extends string>(values: readonly Value[], given: string) =>
  values.filter((value) => value === given);

export const usersQuery = (filters: {
  q: string;
  role: string;
  status: string;
}) =>
  infiniteQueryOptions({
    queryKey: ["users", "list", filters],
    queryFn: ({ pageParam, signal }) =>
      call("get", "/users", {
        query: {
          q: filters.q,
          role: known(roleFilters, filters.role),
          status: known(statusFilters, filters.status),
          cursor: pageParam,
        },
        signal,
      }),
    initialPageParam: "",
    getNextPageParam: (page) => page.nextCursor,
  });

export const userQuery = (userId: string) =>
  queryOptions({
    queryKey: ["users", "one", userId],
    queryFn: ({ signal }) =>
      call("get", "/users/{userId}", { path: { userId }, signal }),
  });

/** Everyone who can be given something to look after. */
export const currentStaffQuery = queryOptions({
  queryKey: ["users", "current"],
  queryFn: ({ signal }) =>
    readAll((cursor) =>
      call("get", "/users", {
        query: { status: ["active", "invited"], limit: LARGEST_PAGE, cursor },
        signal,
      }),
    ),
});

/** Returns a function that puts a changed person everywhere they are shown. */
export function useRefreshUsers() {
  const client = useQueryClient();
  const { user: self } = useSession();
  return async (changed?: User): Promise<void> => {
    if (changed) client.setQueryData(userQuery(changed.id).queryKey, changed);
    await Promise.all([
      client.invalidateQueries({ queryKey: ["users"] }),
      // Another role can make someone a process owner, or no longer one.
      client.invalidateQueries({ queryKey: ["processes"] }),
      changed?.id === self.id && client.invalidateQueries(sessionQuery),
    ]);
  };
}
