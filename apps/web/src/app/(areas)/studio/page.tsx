import type { Metadata } from "next";
import { ProcessesPage } from "@/features/processes/processes-page";
import { work } from "../../../../messages/en-work";

export const metadata: Metadata = { title: work.processes.title };

export default function Page() {
  return <ProcessesPage />;
}
