"use client";

import { EmptyState } from "@astryxdesign/core/EmptyState";
import { TextInput } from "@astryxdesign/core/TextInput";
import { useQuery } from "@tanstack/react-query";
import { departmentsQuery, type Department } from "@/features/people/queries";
import { useSession } from "@/features/session/session";
import { call, type Schemas } from "@/lib/api-client";
import { Form, required, useForm } from "@/lib/form";
import { FormButtons, useRepeatKey, whenTaken } from "@/lib/form-parts";
import { toOptions } from "@/lib/lists";
import { fill } from "@/lib/messages";
import { Overlay } from "@/lib/overlay";
import { LoadFailure } from "@/lib/page-parts";
import { LoadingRecords } from "@/lib/records";
import { Select } from "@/lib/select";
import { useDone } from "@/lib/use-done";
import { work } from "../../../messages/en-work";
import { ownersQuery, useRefreshProcesses } from "./queries";

const { processes: text } = work;

export function CreateProcess({ onClose }: Readonly<{ onClose: () => void }>) {
  const departments = useQuery(departmentsQuery);
  const owners = useQuery(ownersQuery);
  const error = departments.error ?? owners.error;
  let content = <LoadingRecords />;
  if (departments.data && owners.data)
    content =
      departments.data.length === 0 ? (
        <EmptyState
          headingLevel={3}
          title={text.noDepartmentsTitle}
          description={text.noDepartmentsText}
        />
      ) : owners.data.length === 0 ? (
        <EmptyState
          headingLevel={3}
          title={text.noOwnersTitle}
          description={text.noOwnersText}
        />
      ) : (
        <CreateForm
          departments={departments.data}
          owners={owners.data}
          onClose={onClose}
        />
      );
  else if (error)
    content = (
      <LoadFailure
        title={text.formNotLoaded}
        error={error}
        isRetrying={departments.isFetching || owners.isFetching}
        onRetry={() => {
          if (!departments.data) void departments.refetch();
          if (!owners.data) void owners.refetch();
        }}
      />
    );
  return (
    <Overlay title={text.create} onClose={onClose}>
      {content}
    </Overlay>
  );
}

function CreateForm({
  departments,
  owners,
  onClose,
}: Readonly<{
  departments: Department[];
  owners: Schemas["Ref"][];
  onClose: () => void;
}>) {
  const { user } = useSession();
  const refresh = useRefreshProcesses();
  const say = useDone();
  const once = useRepeatKey();
  const { form, field, isSending } = useForm(
    {
      name: "",
      departmentId: departments.length === 1 ? departments[0].id : "",
      // Most process owners create a process for themselves.
      ownerUserId: owners.some(({ id }) => id === user.id) ? user.id : "",
      recordPrefix: "",
    },
    {
      name: required(text.nameRequired),
      departmentId: required(text.departmentRequired),
      ownerUserId: required(text.ownerRequired),
      recordPrefix: (value) =>
        /^[A-Z]{2,6}$/.test(value.trim()) ? undefined : text.prefixInvalid,
    },
    async (values) => {
      const body = {
        ...values,
        name: values.name.trim(),
        recordPrefix: values.recordPrefix.trim(),
      };
      const { name } = await once(body, (idempotencyKey) =>
        call("post", "/processes", { body, idempotencyKey }),
      ).catch(whenTaken("name", text.nameTaken));
      say(fill(text.created, { name }));
      onClose();
      await refresh();
    },
  );
  const prefix = field("recordPrefix");
  return (
    <Form {...form}>
      <TextInput
        {...field("name")}
        size="lg"
        label={text.name}
        placeholder={text.nameExample}
        statusVariant="detached"
        autoComplete="off"
      />
      <Select
        {...field("departmentId")}
        label={text.department}
        emptyText={text.chooseDepartment}
        options={toOptions(departments)}
      />
      <Select
        {...field("ownerUserId")}
        label={text.owner}
        emptyText={text.chooseOwner}
        options={toOptions(owners)}
      />
      <TextInput
        {...prefix}
        onChange={(value) => prefix.onChange(value.toUpperCase())}
        size="lg"
        label={text.prefix}
        description={text.prefixHelp}
        placeholder={text.prefixExample}
        statusVariant="detached"
        autoComplete="off"
      />
      <FormButtons
        label={text.create}
        busyLabel={text.creating}
        isBusy={isSending}
        onCancel={onClose}
      />
    </Form>
  );
}
