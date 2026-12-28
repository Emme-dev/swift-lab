import type { Metadata } from "next";
import { EmptyState } from "@astryxdesign/core/EmptyState";
import { PageHeader } from "@/features/shell/page-header";
import { messages } from "@/lib/messages";

export const metadata: Metadata = { title: messages.navigation.inbox };

export default function InboxPage() {
  return (
    <>
      <PageHeader title={messages.navigation.inbox} />
      <EmptyState
        headingLevel={2}
        title={messages.inbox.emptyTitle}
        description={messages.inbox.emptyText}
      />
    </>
  );
}
