"use client";

import { useRouter } from "next/navigation";
import { useEffect } from "react";
import { NoAccess } from "@/lib/notices";
import { areaPaths, startArea, useSession } from "./session";

/** Opens the area that the person used last. */
export function StartPage({ lastArea }: Readonly<{ lastArea?: string }>) {
  const router = useRouter();
  const { areas } = useSession();
  const area = startArea(areas, lastArea);
  useEffect(() => {
    if (area) router.replace(areaPaths[area]);
  }, [area, router]);
  return area ? null : <NoAccess />;
}
