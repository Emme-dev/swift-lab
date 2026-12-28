"use client";

import { Button } from "@astryxdesign/core/Button";
import { HStack, VStack } from "@astryxdesign/core/Stack";
import { Text } from "@astryxdesign/core/Text";
import { useInfiniteQuery } from "@tanstack/react-query";
import { DialogButton } from "@/lib/dialog-button";
import { FailureNotice } from "@/lib/form";
import { messages, fill } from "@/lib/messages";
import { LoadingRecords, Records } from "@/lib/records";
import { work } from "../../../messages/en-work";
import { Action } from "@/lib/page-parts";
import { ProcessStatus } from "./process-parts";
import { processesQuery, type Process } from "./queries";

const loadChange = () => import("./change-owner");
const { processes: text } = work;

/** For an admin, who may give a process a new owner when the old one leaves (API-24). */
export function DepartmentProcesses({
  departmentId,
}: Readonly<{ departmentId: string }>) {
  const { data, error, isFetching, refetch, ...more } = useInfiniteQuery(
    processesQuery({ q: "", status: "", departmentId }),
  );
  const processes = data?.pages.flatMap(({ items }) => items);
  const name = (process: Process) => (
    <Text weight="semibold" wordBreak="break-word">
      {process.name}
    </Text>
  );
  const change = (process: Process) =>
    process.allowedActions.includes("change_owner") && (
      <DialogButton
        load={loadChange}
        isOutlined
        width="auto"
        label={text.changeOwner}
        aria-label={fill(text.changeOwnerOf, { name: process.name })}
      >
        {({ ChangeOwner }, close) => (
          <ChangeOwner process={process} onClose={close} />
        )}
      </DialogButton>
    );
  return (
    <>
      {!!error && (
        <FailureNotice
          error={error}
          action={
            <Button
              label={messages.tryAgain}
              isLoading={isFetching}
              onClick={() => void refetch()}
            />
          }
        />
      )}
      {!processes && !error && <LoadingRecords />}
      {processes?.length === 0 && (
        <Text color="secondary">{work.departments.noProcesses}</Text>
      )}
      {processes && processes.length > 0 && (
        <Records
          label={text.title}
          items={processes}
          canOpen={false}
          columns={[
            { key: "name", header: text.name, show: name },
            {
              key: "status",
              header: text.status,
              width: 120,
              show: ({ status }) => <ProcessStatus status={status} />,
            },
            {
              key: "owner",
              header: text.owner,
              show: ({ owner }) => owner.name,
            },
            {
              key: "change",
              header: text.changeOwner,
              width: 170,
              show: change,
            },
          ]}
          showOnPhone={(process) => (
            <VStack gap={2}>
              <HStack justify="between" align="center" gap={2}>
                <VStack>
                  {name(process)}
                  <Text type="supporting" color="secondary">
                    {process.owner.name}
                  </Text>
                </VStack>
                <ProcessStatus status={process.status} />
              </HStack>
              <Action>{change(process)}</Action>
            </VStack>
          )}
        />
      )}
      {more.hasNextPage && (
        <Action>
          <Button
            size="lg"
            label={work.lists.more}
            isLoading={more.isFetchingNextPage}
            onClick={() => void more.fetchNextPage()}
          />
        </Action>
      )}
    </>
  );
}
