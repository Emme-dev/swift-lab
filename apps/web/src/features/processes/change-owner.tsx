"use client";

import { call } from "@/lib/api-client";
import { Form, required, useForm } from "@/lib/form";
import { FormButtons } from "@/lib/form-parts";
import { fill } from "@/lib/messages";
import { Overlay } from "@/lib/overlay";
import { useDone } from "@/lib/use-done";
import { work } from "../../../messages/en-work";
import { OwnerSelect } from "./owner-select";
import { useRefreshProcesses, type Process } from "./queries";

const { processes: text } = work;

export function ChangeOwner({
  process,
  onClose,
}: Readonly<{ process: Process; onClose: () => void }>) {
  const refresh = useRefreshProcesses();
  const say = useDone();
  const { form, field, isSending } = useForm(
    { ownerUserId: process.owner.id },
    { ownerUserId: required(text.ownerRequired) },
    async (body) => {
      if (body.ownerUserId !== process.owner.id) {
        const { name, owner } = await call("patch", "/processes/{processId}", {
          path: { processId: process.id },
          body,
        });
        say(fill(text.ownerChanged, { name, owner: owner.name }));
        void refresh();
      }
      onClose();
    },
  );
  return (
    <Overlay
      title={fill(text.changeOwnerOf, { name: process.name })}
      onClose={onClose}
    >
      <Form {...form}>
        <OwnerSelect {...field("ownerUserId")} current={process.owner} />
        <FormButtons
          label={text.changeOwner}
          busyLabel={work.saving}
          isBusy={isSending}
          onCancel={onClose}
        />
      </Form>
    </Overlay>
  );
}
