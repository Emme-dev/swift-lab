"use client";

import { Button } from "@astryxdesign/core/Button";
import { Icon } from "@astryxdesign/core/Icon";
import { HStack, VStack } from "@astryxdesign/core/Stack";
import { Heading, Text } from "@astryxdesign/core/Text";
import {
  keepPreviousData,
  useInfiniteQuery,
  useQuery,
} from "@tanstack/react-query";
import { useState } from "react";
import { departmentsQuery } from "@/features/people/queries";
import { PageHeader } from "@/features/shell/page-header";
import { DialogButton } from "@/lib/dialog-button";
import { FailureNotice } from "@/lib/form";
import { toOptions } from "@/lib/lists";
import { EmptyPanel, Filters, LoadFailure, NoMatches } from "@/lib/page-parts";
import { LoadingRecords, OpenLink, Records } from "@/lib/records";
import { SearchField } from "@/lib/search-field";
import { Select } from "@/lib/select";
import { useFilters } from "@/lib/use-filters";
import { PlusIcon } from "@/lib/work-icons";
import { work } from "../../../messages/en-work";
import { ProcessStatus, nameVersion } from "./process-parts";
import { processesQuery, processStatuses, type Process } from "./queries";

const loadCreate = () => import("./create-process");
const { processes: text } = work;

function CreateButton({ isMain = false }: Readonly<{ isMain?: boolean }>) {
  return (
    <DialogButton
      load={loadCreate}
      label={text.create}
      variant="primary"
      isOutlined={!isMain}
      width={isMain ? undefined : "auto"}
      icon={isMain ? <Icon icon={PlusIcon} /> : undefined}
    >
      {({ CreateProcess }, close) => <CreateProcess onClose={close} />}
    </DialogButton>
  );
}

export function ProcessesPage() {
  const { filters, isFiltered, setFilter, clearFilters } = useFilters([
    "q",
    "departmentId",
    "status",
  ]);
  const [cleared, setCleared] = useState(0);
  const { data: departments = [] } = useQuery(departmentsQuery);
  const { data, error, isFetching, refetch, ...more } = useInfiniteQuery({
    ...processesQuery(filters),
    placeholderData: keepPreviousData,
  });
  const processes = data?.pages.flatMap(({ items }) => items);
  const hasNone = !isFiltered && processes?.length === 0;

  return (
    <>
      <PageHeader
        title={text.title}
        text={text.text}
        action={<CreateButton isMain />}
      />
      {!hasNone && !(error && !processes) && (
        <Filters>
          <SearchField
            key={cleared}
            startsEmpty={cleared > 0}
            label={text.search}
            placeholder={text.searchExample}
            value={filters.q}
            onSearch={(value) => setFilter("q", value)}
          />
          <Select
            label={text.department}
            emptyText={text.allDepartments}
            isOptional
            isMarkedOptional={false}
            value={filters.departmentId}
            onChange={(value) => setFilter("departmentId", value)}
            options={toOptions(departments)}
          />
          <Select
            label={text.status}
            emptyText={text.allStatuses}
            isOptional
            isMarkedOptional={false}
            value={filters.status}
            onChange={(value) => setFilter("status", value)}
            options={processStatuses.map((value) => ({
              value,
              label: text[value],
            }))}
          />
        </Filters>
      )}
      {!processes && !error && <LoadingRecords />}
      {!processes && !!error && (
        <LoadFailure
          title={text.notLoaded}
          error={error}
          isRetrying={isFetching}
          onRetry={() => void refetch()}
        />
      )}
      {processes && !!error && <FailureNotice error={error} />}
      {hasNone && (
        <EmptyPanel
          title={text.emptyTitle}
          text={text.emptyText}
          action={<CreateButton />}
        />
      )}
      {isFiltered && processes?.length === 0 && (
        <NoMatches
          onClear={() => {
            clearFilters();
            setCleared((count) => count + 1);
          }}
        />
      )}
      {processes && <ByDepartment processes={processes} />}
      {more.hasNextPage && (
        <HStack justify="center">
          <Button
            size="lg"
            label={work.lists.more}
            isLoading={more.isFetchingNextPage}
            onClick={() => void more.fetchNextPage()}
          />
        </HStack>
      )}
    </>
  );
}

/** The core lists the processes of one department together. */
function ByDepartment({ processes }: Readonly<{ processes: Process[] }>) {
  const groups = Map.groupBy(processes, ({ department }) => department.id);
  const name = ({ id, name }: Process) => (
    <OpenLink href={`/studio/processes/${id}`}>{name}</OpenLink>
  );
  return [...groups.values()].map((items) => {
    const { department } = items[0];
    return (
      <VStack as="section" key={department.id} gap={3}>
        <Heading level={2}>{department.name}</Heading>
        <Records
          label={department.name}
          items={items}
          columns={[
            { key: "name", header: text.name, show: name },
            {
              key: "version",
              header: text.version,
              width: 150,
              show: nameVersion,
            },
            {
              key: "status",
              header: text.status,
              width: 130,
              show: ({ status }) => <ProcessStatus status={status} />,
            },
            {
              key: "owner",
              header: text.owner,
              width: 200,
              show: ({ owner }) => owner.name,
            },
          ]}
          showOnPhone={(process) => (
            <VStack gap={2}>
              {name(process)}
              <HStack justify="between" align="center" gap={2}>
                <VStack>
                  <Text>{process.owner.name}</Text>
                  <Text type="supporting" color="secondary">
                    {nameVersion(process)}
                  </Text>
                </VStack>
                <ProcessStatus status={process.status} />
              </HStack>
            </VStack>
          )}
        />
      </VStack>
    );
  });
}
