import { Button } from "@astryxdesign/core/Button";
import { EmptyState } from "@astryxdesign/core/EmptyState";
import { messages } from "./messages";

/** Used for both "no access" and "does not exist", because the two are never told apart. */
export function NoAccess() {
  return (
    <EmptyState
      headingLevel={1}
      title={messages.errors.notFoundTitle}
      description={messages.errors.notFoundText}
      actions={<Button href="/" label={messages.errors.goHome} />}
    />
  );
}
