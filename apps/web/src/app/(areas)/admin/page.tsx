import type { Metadata } from "next";
import { UsersPage } from "@/features/people/users-page";
import { work } from "../../../../messages/en-work";

export const metadata: Metadata = { title: work.users.title };

export default function Page() {
  return <UsersPage />;
}
