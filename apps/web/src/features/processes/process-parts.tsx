import type { ComponentType, SVGProps } from "react";
import { fill } from "@/lib/messages";
import { StatusLabel } from "@/lib/status-label";
import {
  ActiveIcon,
  FlaskIcon,
  PausedIcon,
  PencilIcon,
} from "@/lib/work-icons";
import { work } from "../../../messages/en-work";
import type { Process } from "./queries";

const icons: Record<
  Process["status"],
  ComponentType<SVGProps<SVGSVGElement>>
> = {
  draft: PencilIcon,
  testing: FlaskIcon,
  live: ActiveIcon,
  paused: PausedIcon,
};

export function ProcessStatus({
  status,
}: Readonly<{ status: Process["status"] }>) {
  return <StatusLabel label={work.processes[status]} icon={icons[status]} />;
}

export function nameVersion({ liveVersion, testVersion }: Process): string {
  const version = liveVersion ?? testVersion;
  return version
    ? fill(work.processes.versionNumber, { number: version.versionNumber })
    : work.processes.noVersion;
}
