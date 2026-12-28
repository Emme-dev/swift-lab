import type { Metadata } from "next";
import { ProcessPage } from "@/features/processes/process-page";
import { work } from "../../../../../../messages/en-work";

export const metadata: Metadata = { title: work.processes.details };

export default async function Page({
  params,
}: Readonly<{ params: Promise<{ processId: string }> }>) {
  const { processId } = await params;
  // A key for each one, so that a form never keeps the values of another.
  return <ProcessPage key={processId} processId={processId} />;
}
