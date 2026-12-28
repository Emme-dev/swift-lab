"use client";

import { TextInput } from "@astryxdesign/core/TextInput";
import { useQuery } from "@tanstack/react-query";
import { call } from "@/lib/api-client";
import { Form, required, useForm } from "@/lib/form";
import { FormButtons, useRepeatKey, whenTaken } from "@/lib/form-parts";
import { fill } from "@/lib/messages";
import { Overlay } from "@/lib/overlay";
import { useDone } from "@/lib/use-done";
import { work } from "../../../messages/en-work";
import { departmentsQuery, useRefreshUsers } from "./queries";
import { RoleFields } from "./role-fields";
import { toAssignments } from "./roles";

const { invite: text } = work;

export function InviteUser({ onClose }: Readonly<{ onClose: () => void }>) {
  // Without them a person can still be invited, and gets a department later.
  const { data: departments = [] } = useQuery(departmentsQuery);
  const refresh = useRefreshUsers();
  const say = useDone();
  const once = useRepeatKey();
  const { form, field, isSending } = useForm(
    { name: "", email: "", departmentId: "", roles: "", managerScope: "own" },
    {
      name: required(text.nameRequired),
      email: required(text.emailRequired),
      roles: required(work.roles.required),
    },
    async (values) => {
      const body = {
        name: values.name.trim(),
        email: values.email.trim(),
        kind: "staff" as const,
        roles: toAssignments(values),
        departmentId: values.departmentId || undefined,
      };
      const { email } = await once(body, (idempotencyKey) =>
        call("post", "/users", { body, idempotencyKey }),
      ).catch(whenTaken("email", text.emailTaken));
      say(fill(text.done, { email }));
      onClose();
      await refresh();
    },
  );
  return (
    <Overlay title={work.users.invite} onClose={onClose}>
      <Form {...form}>
        <TextInput
          {...field("name")}
          size="lg"
          label={text.name}
          placeholder={text.nameExample}
          statusVariant="detached"
          autoComplete="off"
        />
        <TextInput
          {...field("email")}
          type="email"
          size="lg"
          label={text.email}
          placeholder={text.emailExample}
          statusVariant="detached"
          autoComplete="off"
        />
        <RoleFields field={field} departments={departments} />
        <FormButtons
          label={text.submit}
          busyLabel={text.sending}
          isBusy={isSending}
          onCancel={onClose}
        />
      </Form>
    </Overlay>
  );
}
