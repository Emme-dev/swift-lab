import type { ReactNode } from "react";
import { AuthPage } from "@/features/sign-in/auth-page";

export default function AuthLayout({
  children,
}: Readonly<{ children: ReactNode }>) {
  return <AuthPage>{children}</AuthPage>;
}
