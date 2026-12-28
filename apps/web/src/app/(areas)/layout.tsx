import type { ReactNode } from "react";
import { SignedIn } from "@/features/session/signed-in";
import { AreaShell } from "@/features/shell/area-shell";
import { LoadingFrame } from "@/features/shell/loading-frame";

export default function AreasLayout({
  children,
}: Readonly<{ children: ReactNode }>) {
  return (
    <SignedIn loading={<LoadingFrame />}>
      <AreaShell>{children}</AreaShell>
    </SignedIn>
  );
}
