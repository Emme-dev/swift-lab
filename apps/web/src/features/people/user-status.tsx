import type { ComponentType, SVGProps } from "react";
import { StatusLabel } from "@/lib/status-label";
import { ActiveIcon, BlockedIcon, MailIcon } from "@/lib/work-icons";
import { work } from "../../../messages/en-work";
import type { User } from "./queries";

const icons: Record<User["status"], ComponentType<SVGProps<SVGSVGElement>>> = {
  active: ActiveIcon,
  invited: MailIcon,
  deactivated: BlockedIcon,
  erased: BlockedIcon,
};

export function UserStatus({ status }: Readonly<{ status: User["status"] }>) {
  return <StatusLabel label={work.users[status]} icon={icons[status]} />;
}
