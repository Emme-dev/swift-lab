import type { Metadata } from "next";
import { AuthPage } from "@/features/sign-in/auth-page";
import { ResetPassword } from "@/features/sign-in/passwords";
import { messages } from "@/lib/messages";

export const metadata: Metadata = { title: messages.reset.title };

export default function ResetPasswordPage() {
  return (
    <AuthPage>
      <ResetPassword />
    </AuthPage>
  );
}
