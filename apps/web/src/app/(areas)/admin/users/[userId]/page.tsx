import type { Metadata } from "next";
import { UserPage } from "@/features/people/user-page";
import { work } from "../../../../../../messages/en-work";

export const metadata: Metadata = { title: work.users.details };

export default async function Page({
  params,
}: Readonly<{ params: Promise<{ userId: string }> }>) {
  const { userId } = await params;
  // A key for each one, so that a form never keeps the values of another.
  return <UserPage key={userId} userId={userId} />;
}
