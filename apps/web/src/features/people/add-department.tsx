"use client";

import { useQueryClient } from "@tanstack/react-query";
import { call } from "@/lib/api-client";
import { Form, required, useForm } from "@/lib/form";
import { FormButtons, useRepeatKey, whenTaken } from "@/lib/form-parts";
import { fill } from "@/lib/messages";
import { Overlay } from "@/lib/overlay";
import { useDone } from "@/lib/use-done";
import { work } from "../../../messages/en-work";
import { DepartmentFields } from "./department-fields";
import { departmentsQuery } from "./queries";

const { departments: text } = work;

export function AddDepartment({ onClose }: Readonly<{ onClose: () => void }>) {
  const client = useQueryClient();
  const say = useDone();
  const once = useRepeatKey();
  const { form, field, isSending } = useForm(
    { name: "", ownerUserId: "" },
    { name: required(text.nameRequired) },
    async (values) => {
      const body = {
        name: values.name.trim(),
        ownerUserId: values.ownerUserId || undefined,
      };
      const { name } = await once(body, (idempotencyKey) =>
        call("post", "/departments", { body, idempotencyKey }),
      ).catch(whenTaken("name", text.nameTaken));
      say(fill(text.added, { name }));
      onClose();
      await client.invalidateQueries(departmentsQuery);
    },
  );
  return (
    <Overlay title={text.add} onClose={onClose}>
      <Form {...form}>
        <DepartmentFields name={field("name")} owner={field("ownerUserId")} />
        <FormButtons
          label={text.add}
          busyLabel={text.adding}
          isBusy={isSending}
          onCancel={onClose}
        />
      </Form>
    </Overlay>
  );
}
