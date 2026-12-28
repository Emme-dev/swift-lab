import type { Metadata } from "next";
import { cookies } from "next/headers";
import { readProblem } from "@/features/sign-in/problems";
import { SignIn } from "@/features/sign-in/sign-in";
import { choiceCookies, toWorkspace } from "@/lib/choices";
import { messages } from "@/lib/messages";
import { ownPath } from "@/lib/return-path";
import { one, type Search } from "@/lib/search";

export const metadata: Metadata = { title: messages.signIn.title };

export default async function SignInPage({
  searchParams,
}: Readonly<{ searchParams: Search }>) {
  const search = await searchParams;
  const next = one(search.next);
  const saved = await cookies();
  const returnPath = ownPath(one(search.returnPath));
  const notice =
    search.changed === "password"
      ? messages.signIn.passwordChanged
      : returnPath && messages.signIn.signedOut;
  return (
    <SignIn
      rememberedWorkspace={toWorkspace(
        saved.get(choiceCookies.workspace)?.value,
      )}
      lastArea={saved.get(choiceCookies.area)?.value}
      returnPath={returnPath}
      next={
        next === "two_factor_required" || next === "two_factor_setup_required"
          ? next
          : undefined
      }
      problem={readProblem(one(search.problem), one(search.reference))}
      notice={notice}
    />
  );
}
