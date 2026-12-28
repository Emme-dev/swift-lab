import { messages } from "@/lib/messages";

const { errors } = messages;

/** What went wrong at Google or Microsoft. The core puts the code in the address (docs/API.md section 4.2). */
const known: Record<string, string> = {
  sign_in_failed: errors.signInFailed,
  sign_in_cancelled: errors.signInCancelled,
  link_not_valid: errors.linkNotValid,
  already_exists: errors.accountTaken,
  rate_limited: errors.rateLimited,
  dependency_unavailable: errors.providerDown,
};

export interface ReturnProblem {
  message: string;
  reference?: string;
}

/** Anyone can make such an address, so only known texts and a real reference are shown. */
export function readProblem(
  problem: string | undefined,
  reference: string | undefined,
): ReturnProblem | undefined {
  if (!problem) return undefined;
  const isKnown = Object.hasOwn(known, problem);
  const isReference = /^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i.test(
    reference ?? "",
  );
  return {
    message: isKnown ? known[problem] : errors.unexpected,
    reference: !isKnown && isReference ? reference : undefined,
  };
}
