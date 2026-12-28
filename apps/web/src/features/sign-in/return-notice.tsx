import { Banner } from "@astryxdesign/core/Banner";
import { fill, messages } from "@/lib/messages";
import type { ReturnProblem } from "./problems";

export function ReturnNotice({ message, reference }: Readonly<ReturnProblem>) {
  return (
    <Banner
      status="error"
      title={message}
      description={reference && fill(messages.errors.reference, { reference })}
    />
  );
}
