import type { Metadata } from "next";
import { EmptyState } from "@astryxdesign/core/EmptyState";
import { PageHeader } from "@/features/shell/page-header";
import { messages } from "@/lib/messages";

export const metadata: Metadata = { title: messages.navigation.users };

export default function UsersPage() {
  return (
    <>
      <PageHeader title={messages.navigation.users} />
      <EmptyState
        headingLevel={2}
        title={messages.notReady.title}
        description={messages.notReady.text}
      />
    </>
  );
}
