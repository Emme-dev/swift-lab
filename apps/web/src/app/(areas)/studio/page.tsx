import type { Metadata } from "next";
import { EmptyState } from "@astryxdesign/core/EmptyState";
import { PageHeader } from "@/features/shell/page-header";
import { messages } from "@/lib/messages";

export const metadata: Metadata = { title: messages.navigation.processes };

export default function ProcessesPage() {
  return (
    <>
      <PageHeader title={messages.navigation.processes} />
      <EmptyState
        headingLevel={2}
        title={messages.notReady.title}
        description={messages.notReady.text}
      />
    </>
  );
}
