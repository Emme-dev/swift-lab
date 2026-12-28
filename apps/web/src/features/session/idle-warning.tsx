"use client";

import { useEffect, useState } from "react";
import { serverNow } from "@/lib/api-client";
import { useLoaded } from "@/lib/use-loaded";
import { useSession, useSessionQuery } from "./session";

const WARNING = 60_000;
const LOAD_EARLY = 5 * 60_000;
const MARGIN = 1_000;
const loadDialog = () => import("./idle-dialog");

/** Warns one minute before the session ends. Other tabs may be in use, so it asks the core first. */
export function IdleWarning() {
  const session = useSession();
  const { refetch } = useSessionQuery();
  const [nearFor, setNearFor] = useState<string>();
  const [warnedFor, setWarnedFor] = useState<string>();
  const end = session.idleExpiresAt;
  // Loaded a little early, so that it is there on a poor connection. Without it, the session still ends.
  const { part } = useLoaded(loadDialog, nearFor === end);

  useEffect(() => {
    const left = Date.parse(end) - serverNow();
    const timers = [
      setTimeout(
        () => setNearFor(end),
        Math.max(0, left - WARNING - LOAD_EARLY),
      ),
      setTimeout(
        () => {
          void refetch().then(({ data }) => {
            if (data?.idleExpiresAt === end) setWarnedFor(end);
          });
        },
        Math.max(0, left - WARNING),
      ),
      // The core refuses the session now, which leads to sign-in.
      setTimeout(() => void refetch(), Math.max(0, left) + MARGIN),
    ];
    return () => timers.forEach(clearTimeout);
  }, [end, refetch]);

  if (!part || warnedFor !== end) return null;
  return (
    <part.IdleDialog
      // The limit of 12 hours cannot be moved.
      isLimit={end === session.expiresAt}
      onChecked={async () => {
        await refetch();
      }}
      onClose={() => setWarnedFor(undefined)}
    />
  );
}
