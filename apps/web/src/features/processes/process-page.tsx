"use client";

import {
  MetadataList,
  MetadataListItem,
} from "@astryxdesign/core/MetadataList";
import { TextInput } from "@astryxdesign/core/TextInput";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { PageHeader } from "@/features/shell/page-header";
import { call } from "@/lib/api-client";
import { SubmitButton } from "@/lib/buttons";
import { Form, required, useForm } from "@/lib/form";
import { whenTaken } from "@/lib/form-parts";
import { Action, LoadFailure, Panel, Trail } from "@/lib/page-parts";
import { LoadingRecords } from "@/lib/records";
import { useDone } from "@/lib/use-done";
import { work } from "../../../messages/en-work";
import { OwnerSelect } from "./owner-select";
import { nameVersion, ProcessStatus } from "./process-parts";
import { processQuery, useRefreshProcesses, type Process } from "./queries";
import styles from "./process-page.module.css";

const { processes: text } = work;

export function ProcessPage({ processId }: Readonly<{ processId: string }>) {
  const {
    data: process,
    error,
    isFetching,
    refetch,
  } = useQuery(processQuery(processId));
  return (
    <>
      <Trail
        href="/studio"
        parent={text.title}
        back={text.back}
        current={process?.name ?? text.details}
      />
      {process ? (
        <>
          <PageHeader
            title={process.name}
            text={process.department.name}
            status={<ProcessStatus status={process.status} />}
          />
          <div className={styles.column}>
            <Panel title={text.nameAndOwner}>
              {process.allowedActions.includes("rename") ? (
                <ProcessForm process={process} />
              ) : (
                <Facts process={process} />
              )}
            </Panel>
          </div>
        </>
      ) : error ? (
        <LoadFailure
          title={text.oneNotLoaded}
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

/** For someone who may look but not change. */
function Facts({ process }: Readonly<{ process: Process }>) {
  return (
    <MetadataList>
      <MetadataListItem label={text.name}>{process.name}</MetadataListItem>
      <MetadataListItem label={text.owner}>
        {process.owner.name}
      </MetadataListItem>
      <MetadataListItem label={text.version}>
        {nameVersion(process)}
      </MetadataListItem>
    </MetadataList>
  );
}

function ProcessForm({ process }: Readonly<{ process: Process }>) {
  const client = useQueryClient();
  const refresh = useRefreshProcesses();
  const router = useRouter();
  const say = useDone();
  const { form, field, isSending } = useForm(
    { name: process.name, ownerUserId: process.owner.id },
    {
      name: required(text.nameRequired),
      ownerUserId: required(text.ownerRequired),
    },
    async (values) => {
      const name = values.name.trim();
      const isRenamed = name !== process.name;
      const hasNewOwner = values.ownerUserId !== process.owner.id;
      if (isRenamed || hasNewOwner) {
        const changed = await call("patch", "/processes/{processId}", {
          path: { processId: process.id },
          body: {
            ...(isRenamed && { name }),
            ...(hasNewOwner && { ownerUserId: values.ownerUserId }),
          },
        }).catch(whenTaken("name", text.nameTaken));
        if (changed.allowedActions.includes("rename"))
          client.setQueryData(processQuery(process.id).queryKey, changed);
        // The former owner may no longer see this page.
        else router.replace("/studio");
        void refresh();
      }
      say(work.saved);
    },
  );
  return (
    <Form {...form}>
      <TextInput
        {...field("name")}
        size="lg"
        label={text.name}
        statusVariant="detached"
        autoComplete="off"
      />
      <OwnerSelect {...field("ownerUserId")} current={process.owner} />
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
