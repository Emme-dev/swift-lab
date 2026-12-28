import type { Schemas } from "@/lib/api-client";

export type Area = Schemas["Session"]["areas"][number];

export const areaPaths: Record<Area, string> = {
  workspace: "/app",
  studio: "/studio",
  portal: "/portal",
  admin: "/admin",
};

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
