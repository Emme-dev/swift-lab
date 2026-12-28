import type { Metadata } from "next";
import { Invitation } from "@/features/sign-in/invitation";
import { readProblem } from "@/features/sign-in/problems";
import { messages } from "@/lib/messages";
import { one, type Search } from "@/lib/search";

export const metadata: Metadata = { title: messages.invitation.submit };

export default async function InvitationPage({
  searchParams,
}: Readonly<{ searchParams: Search }>) {
  const { problem, reference } = await searchParams;
  return <Invitation problem={readProblem(one(problem), one(reference))} />;
}
