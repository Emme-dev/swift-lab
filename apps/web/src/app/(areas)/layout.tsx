import type { ReactNode } from "react";
import { SignedIn } from "@/features/session/signed-in";
import { AreaShell } from "@/features/shell/area-shell";
import { LoadingFrame } from "@/features/shell/loading-frame";
import { DoneMessages } from "@/lib/use-done";

export default function AreasLayout({
  children,
}: Readonly<{ children: ReactNode }>) {
  return (
    <SignedIn loading={<LoadingFrame />}>
      <DoneMessages>
        <AreaShell>{children}</AreaShell>
      </DoneMessages>
    </SignedIn>
  );
}
