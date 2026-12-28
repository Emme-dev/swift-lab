import type { Metadata } from "next";
import { EmptyState } from "@astryxdesign/core/EmptyState";
import { PageHeader } from "@/features/shell/page-header";
import { messages } from "@/lib/messages";

export const metadata: Metadata = { title: messages.navigation.home };

export default function PortalPage() {
  return (
    <>
      <PageHeader title={messages.navigation.home} />
      <EmptyState
        headingLevel={2}
        title={messages.portal.emptyTitle}
        description={messages.portal.emptyText}
      />
    </>
  );
}
