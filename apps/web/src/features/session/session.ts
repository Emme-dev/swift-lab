import { queryOptions, useQuery } from "@tanstack/react-query";
import { createContext, use } from "react";
import { call, type Schemas } from "@/lib/api-client";
import { choiceCookies } from "@/lib/choices";

export type Session = Schemas["Session"];
export type Area = Session["areas"][number];

export const areaPaths: Record<Area, string> = {
  workspace: "/app",
  studio: "/studio",
  portal: "/portal",
  admin: "/admin",
};

export const sessionQuery = queryOptions({
  queryKey: ["session"],
  queryFn: ({ signal }) => call("get", "/auth/session", { signal }),
});
export const useSessionQuery = () => useQuery(sessionQuery);

export const SessionContext = createContext<Session | undefined>(undefined);

/** The person who is signed in. Works only inside `SignedIn`. */
export function useSession(): Session {
  const session = use(SessionContext);
  if (!session) throw new Error("useSession needs SignedIn around it.");
  return session;
}

export function areaOf(pathname: string): Area | undefined {
  const first = `/${pathname.split("/")[1] ?? ""}`;
  return (Object.keys(areaPaths) as Area[]).find(
    (area) => areaPaths[area] === first,
  );
}

/** The area to open first: the last one used on this device, if the person may still open it. */
export function startArea(
  areas: readonly Area[],
  last: string | undefined,
): Area | undefined {
  return areas.find((area) => area === last) ?? areas[0];
}

/** Ends the session. A full page load then clears everything the page still holds. */
export async function signOut(everywhere: boolean): Promise<void> {
  await call("post", "/auth/sign-out", { body: { everywhere } });
  // The next person on a shared device should not land in this person's area.
  document.cookie = `${choiceCookies.area}=; Path=/; Max-Age=0`;
  window.location.replace("/sign-in");
}
