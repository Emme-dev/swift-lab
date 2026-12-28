import {
  infiniteQueryOptions,
  queryOptions,
  useQueryClient,
} from "@tanstack/react-query";
import { call, type Schemas } from "@/lib/api-client";
import { LARGEST_PAGE, readAll } from "@/lib/lists";

export type Process = Schemas["Process"];

export const processStatuses = ["draft", "testing", "live", "paused"] as const;
const isId = (text: string) =>
  /^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i.test(text);

export const processesQuery = (filters: {
  q: string;
  departmentId: string;
  status: string;
}) =>
  infiniteQueryOptions({
    queryKey: ["processes", "list", filters],
    queryFn: ({ pageParam, signal }) =>
      call("get", "/processes", {
        query: {
          q: filters.q,
          // Anyone can write anything in an address, and the core refuses a filter that does not exist.
          departmentId: [filters.departmentId].filter(isId),
          status: processStatuses.filter((one) => one === filters.status),
          cursor: pageParam,
        },
        signal,
      }),
    initialPageParam: "",
    getNextPageParam: (page) => page.nextCursor,
  });

export const processQuery = (processId: string) =>
  queryOptions({
    queryKey: ["processes", "one", processId],
    queryFn: ({ signal }) =>
      call("get", "/processes/{processId}", { path: { processId }, signal }),
  });

export const ownersQuery = queryOptions({
  queryKey: ["processes", "owners"],
  queryFn: ({ signal }) =>
    readAll((cursor) =>
      call("get", "/processes/owners", {
        query: { limit: LARGEST_PAGE, cursor },
        signal,
      }),
    ),
});

/** Returns a function that reads every shown process again. */
export function useRefreshProcesses() {
  const client = useQueryClient();
  return () => client.invalidateQueries({ queryKey: ["processes"] });
}
