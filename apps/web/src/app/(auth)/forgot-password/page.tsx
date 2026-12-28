import type { Metadata } from "next";
import { cookies } from "next/headers";
import { AuthPage } from "@/features/sign-in/auth-page";
import { ForgotPassword } from "@/features/sign-in/passwords";
import { choiceCookies, toWorkspace } from "@/lib/choices";
import { messages } from "@/lib/messages";

export const metadata: Metadata = { title: messages.forgot.title };

export default async function ForgotPasswordPage() {
  const workspace = (await cookies()).get(choiceCookies.workspace)?.value;
  return (
    <AuthPage>
      <ForgotPassword rememberedWorkspace={toWorkspace(workspace)} />
    </AuthPage>
  );
}
