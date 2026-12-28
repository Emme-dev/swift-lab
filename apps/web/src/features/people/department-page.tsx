"use client";

import { useQuery, useQueryClient } from "@tanstack/react-query";
import { DepartmentProcesses } from "@/features/processes/department-processes";
import { PageHeader } from "@/features/shell/page-header";
import { call } from "@/lib/api-client";
import { SubmitButton } from "@/lib/buttons";
import { Form, required, useForm } from "@/lib/form";
import { whenTaken } from "@/lib/form-parts";
import { fill } from "@/lib/messages";
import { NoAccess } from "@/lib/notices";
import { Action, Columns, LoadFailure, Panel, Trail } from "@/lib/page-parts";
import { LoadingRecords } from "@/lib/records";
import type { Option } from "@/lib/select";
import { useDone } from "@/lib/use-done";
import { work } from "../../../messages/en-work";
import { DepartmentFields } from "./department-fields";
import { departmentsQuery, userQuery, type Department } from "./queries";

const { departments: text } = work;

export function DepartmentPage({
  departmentId,
}: Readonly<{ departmentId: string }>) {
  const { data, error, isFetching, refetch } = useQuery(departmentsQuery);
  const department = data?.find(({ id }) => id === departmentId);
  if (data && !department) return <NoAccess />;
  return (
    <>
      <Trail
        href="/admin/departments"
        parent={text.tab}
        back={text.back}
        current={department?.name ?? text.details}
      />
      {department ? (
        <>
          <PageHeader title={department.name} />
          <Columns>
            <Panel title={text.processes}>
              <DepartmentProcesses departmentId={departmentId} />
            </Panel>
            <Panel title={text.nameAndOwner}>
              <DepartmentForm department={department} />
            </Panel>
          </Columns>
        </>
      ) : error ? (
        <LoadFailure
          title={text.notLoaded}
          error={error}
          isRetrying={isFetching}
          onRetry={() => void refetch()}
        />
      ) : (
        <LoadingRecords />
      )}
    </>
  );
}

function DepartmentForm({ department }: Readonly<{ department: Department }>) {
  const client = useQueryClient();
  const say = useDone();
  const ownerId = department.ownerUserId;
  const { data: owner } = useQuery({
    ...userQuery(ownerId ?? ""),
    enabled: !!ownerId,
  });
  const { form, field, isSending } = useForm(
    { name: department.name, ownerUserId: ownerId ?? "" },
    { name: required(text.nameRequired) },
    async (values) => {
      const name = values.name.trim();
      const isRenamed = name !== department.name;
      const hasNewOwner = values.ownerUserId !== (ownerId ?? "");
      if (isRenamed || hasNewOwner) {
        await call("patch", "/departments/{departmentId}", {
          path: { departmentId: department.id },
          // An owner who has left stays until someone else is chosen.
          body: {
            ...(isRenamed && { name }),
            ...(hasNewOwner && { ownerUserId: values.ownerUserId || null }),
          },
        }).catch(whenTaken("name", text.nameTaken));
        await client.invalidateQueries(departmentsQuery);
      }
      say(work.saved);
    },
  );
  return (
    <Form {...form}>
      <DepartmentFields
        name={field("name")}
        owner={field("ownerUserId")}
        currentOwner={
          ownerId ? showOwner(ownerId, owner?.name, owner?.status) : undefined
        }
      />
      <Action>
        <SubmitButton
          label={work.save}
          busyLabel={work.saving}
          isBusy={isSending}
          width="auto"
        />
      </Action>
    </Form>
  );
}

const showOwner = (
  value: string,
  name: string = text.ownerUnknown,
  status?: string,
): Option => ({
  value,
  label: status === "deactivated" ? fill(text.ownerGone, { name }) : name,
});
