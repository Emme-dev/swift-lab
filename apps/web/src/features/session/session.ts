import { queryOptions, useQuery } from "@tanstack/react-query";
import { createContext, use } from "react";
import { call, type Schemas } from "@/lib/api-client";
import { choiceCookies } from "@/lib/choices";

export type Session = Schemas["Session"];
// Sign-in uses these too, but not the rest of this file.
export { areaOf, areaPaths, startArea, type Area } from "./areas";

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

/** Ends the session. A full page load then clears everything the page still holds. */
export async function signOut(everywhere: boolean): Promise<void> {
  await call("post", "/auth/sign-out", { body: { everywhere } });
  // The next person on a shared device should not land in this person's area.
  document.cookie = `${choiceCookies.area}=; Path=/; Max-Age=0`;
  window.location.replace("/sign-in");
}
