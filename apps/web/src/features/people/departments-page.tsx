"use client";

import { Icon } from "@astryxdesign/core/Icon";
import { VStack } from "@astryxdesign/core/Stack";
import { Text } from "@astryxdesign/core/Text";
import { useQueries, useQuery } from "@tanstack/react-query";
import { DialogButton } from "@/lib/dialog-button";
import { FailureNotice } from "@/lib/form";
import { messages } from "@/lib/messages";
import { EmptyPanel, LoadFailure } from "@/lib/page-parts";
import { LoadingRecords, OpenLink, Records } from "@/lib/records";
import { PlusIcon } from "@/lib/work-icons";
import { work } from "../../../messages/en-work";
import { AdminHeader } from "./admin-header";
import { departmentsQuery, userQuery, type Department } from "./queries";

const loadAdd = () => import("./add-department");
const { departments: text } = work;

function AddButton({ isMain = false }: Readonly<{ isMain?: boolean }>) {
  return (
    <DialogButton
      load={loadAdd}
      label={text.add}
      variant="primary"
      isOutlined={!isMain}
      width={isMain ? undefined : "auto"}
      icon={isMain ? <Icon icon={PlusIcon} /> : undefined}
    >
      {({ AddDepartment }, close) => <AddDepartment onClose={close} />}
    </DialogButton>
  );
}

export function DepartmentsPage() {
  const {
    data: departments,
    error,
    isFetching,
    refetch,
  } = useQuery(departmentsQuery);
  return (
    <>
      <AdminHeader tab="departments" action={<AddButton isMain />} />
      {!departments && !error && <LoadingRecords />}
      {!departments && !!error && (
        <LoadFailure
          title={text.notLoaded}
          error={error}
          isRetrying={isFetching}
          onRetry={() => void refetch()}
        />
      )}
      {departments && !!error && <FailureNotice error={error} />}
      {departments?.length === 0 && (
        <EmptyPanel
          title={text.emptyTitle}
          text={text.emptyText}
          action={<AddButton />}
        />
      )}
      {departments && departments.length > 0 && (
        <DepartmentList departments={departments} />
      )}
    </>
  );
}

function DepartmentList({
  departments,
}: Readonly<{ departments: Department[] }>) {
  // A department names its owner only by ID.
  const ownerIds = [
    ...new Set(departments.flatMap(({ ownerUserId }) => ownerUserId ?? [])),
  ];
  const owners = useQueries({ queries: ownerIds.map(userQuery) });
  const nameOwner = ({ ownerUserId }: Department) => {
    if (!ownerUserId) return text.noOwner;
    const { data, isPending } = owners[ownerIds.indexOf(ownerUserId)];
    return data?.name ?? (isPending ? messages.loading : text.ownerUnknown);
  };
  const name = (department: Department) => (
    <OpenLink href={`/admin/departments/${department.id}`}>
      {department.name}
    </OpenLink>
  );
  return (
    <Records
      label={text.tab}
      items={departments}
      columns={[
        { key: "name", header: work.users.department, show: name },
        { key: "owner", header: text.owner, show: nameOwner },
      ]}
      showOnPhone={(department) => (
        <VStack>
          {name(department)}
          <Text type="supporting" color="secondary">
            {nameOwner(department)}
          </Text>
        </VStack>
      )}
    />
  );
}
