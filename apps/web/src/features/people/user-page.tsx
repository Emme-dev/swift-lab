"use client";

import { Button } from "@astryxdesign/core/Button";
import { VStack } from "@astryxdesign/core/Stack";
import { Text } from "@astryxdesign/core/Text";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useSession } from "@/features/session/session";
import { PageHeader } from "@/features/shell/page-header";
import { ApiError, call } from "@/lib/api-client";
import { OutlinedButton, SubmitButton } from "@/lib/buttons";
import { DialogButton } from "@/lib/dialog-button";
import { FailureNotice, Form, required, useForm } from "@/lib/form";
import { showTime } from "@/lib/lists";
import { fill } from "@/lib/messages";
import { Action, Columns, LoadFailure, Panel, Trail } from "@/lib/page-parts";
import { LoadingRecords } from "@/lib/records";
import { useDone } from "@/lib/use-done";
import { work } from "../../../messages/en-work";
import {
  departmentsQuery,
  userQuery,
  useRefreshUsers,
  type Department,
  type User,
} from "./queries";
import { RoleFields } from "./role-fields";
import { sameRoles, toAssignments, toRoleValues } from "./roles";
import { UserStatus } from "./user-status";

const { user: text } = work;
const loadConfirm = () => import("@/lib/confirm");
const loadLastAdmin = () => import("./last-admin");

export function UserPage({ userId }: Readonly<{ userId: string }>) {
  const user = useQuery(userQuery(userId));
  const departments = useQuery(departmentsQuery);
  const error = user.error ?? departments.error;
  const isReady = user.data && departments.data;
  return (
    <>
      <Trail
        href="/admin"
        parent={work.users.title}
        back={work.users.back}
        current={user.data?.name ?? work.users.details}
      />
      {isReady ? (
        <Details user={user.data} departments={departments.data} />
      ) : error ? (
        <LoadFailure
          title={work.users.oneNotLoaded}
          error={error}
          isRetrying={user.isFetching || departments.isFetching}
          onRetry={() => {
            if (!user.data) void user.refetch();
            if (!departments.data) void departments.refetch();
          }}
        />
      ) : (
        <LoadingRecords />
      )}
    </>
  );
}

function Details({
  user,
  departments,
}: Readonly<{ user: User; departments: Department[] }>) {
  return (
    <>
      <PageHeader
        title={user.name}
        text={user.email}
        status={<UserStatus status={user.status} />}
      />
      <Columns>
        <Panel title={text.departmentAndRoles}>
          <RolesForm user={user} departments={departments} />
        </Panel>
        <VStack gap={6}>
          <TwoFactor user={user} />
          <Access user={user} />
        </VStack>
      </Columns>
    </>
  );
}

function RolesForm({
  user,
  departments,
}: Readonly<{ user: User; departments: Department[] }>) {
  const refresh = useRefreshUsers();
  const say = useDone();
  const path = { userId: user.id };
  const { form, field, isSending } = useForm(
    toRoleValues(user),
    { roles: required(work.roles.required) },
    async (values) => {
      const roles = toAssignments(values, user.roles);
      const departmentId = values.departmentId || null;
      let changed: User | undefined;
      // The roles come first, because only they can be refused.
      if (!sameRoles(roles, user.roles))
        changed = await call("put", "/users/{userId}/roles", {
          path,
          body: { roles },
        }).catch((error: unknown) => {
          throw error instanceof ApiError && error.code === "invalid_state"
            ? new ApiError(error.status, error.code, text.onlyAdmin)
            : error;
        });
      try {
        if (departmentId !== (user.departmentId ?? null))
          changed = await call("patch", "/users/{userId}", {
            path,
            body: { departmentId },
          });
      } finally {
        // The roles may be saved even if the department is not.
        if (changed) void refresh(changed);
      }
      say(work.saved);
    },
  );
  return (
    <Form {...form}>
      <RoleFields field={field} departments={departments} held={user.roles} />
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

function TwoFactor({ user }: Readonly<{ user: User }>) {
  const { user: self } = useSession();
  const refresh = useRefreshUsers();
  const say = useDone();
  const [failure, setFailure] = useState<unknown>();
  const about = !user.twoFactorEnabled
    ? text.twoFactorOff
    : user.id === self.id
      ? text.twoFactorOwn
      : text.twoFactorOn;
  return (
    <Panel title={text.twoFactor}>
      <Text color="secondary">{about}</Text>
      {!!failure && <FailureNotice error={failure} />}
      {user.allowedActions.includes("reset_two_factor") && (
        <Action>
          <DialogButton
            isOutlined
            width="auto"
            label={text.reset}
            load={loadConfirm}
          >
            {({ Confirm }, close) => (
              <Confirm
                title={text.resetTitle}
                text={fill(text.resetText, { name: user.name })}
                actionLabel={text.reset}
                action={async () => {
                  await call("post", "/users/{userId}/two-factor-reset", {
                    path: { userId: user.id },
                  });
                  say(text.resetDone);
                  void refresh();
                }}
                onFailure={setFailure}
                onClose={close}
              />
            )}
          </DialogButton>
        </Action>
      )}
    </Panel>
  );
}

function Access({ user }: Readonly<{ user: User }>) {
  const { timeZone } = useSession().user;
  const refresh = useRefreshUsers();
  const say = useDone();
  const [failure, setFailure] = useState<unknown>();
  const path = { userId: user.id };
  const may = (action: string) => user.allowedActions.includes(action);
  const values = { name: user.name, email: user.email };

  /** Runs what a button does. Its failure stays on the page. */
  const run = (action: () => Promise<void>) => async () => {
    setFailure(undefined);
    await action().catch(setFailure);
  };

  return (
    <Panel title={text.access}>
      <VStack gap={1}>
        {user.status === "deactivated" && (
          <Text color="secondary">{text.deactivatedText}</Text>
        )}
        <Text color="secondary">
          {user.status === "invited"
            ? text.invitedText
            : user.lastSeenAt
              ? fill(text.lastActive, {
                  time: showTime(user.lastSeenAt, timeZone),
                })
              : text.neverActive}
        </Text>
      </VStack>
      {!!failure && <FailureNotice error={failure} />}
      {may("resend_invitation") && (
        <Action>
          <OutlinedButton
            width="auto"
            label={text.resend}
            clickAction={run(async () => {
              await call("post", "/users/{userId}/invitation", { path });
              say(fill(text.resent, values));
            })}
          />
        </Action>
      )}
      {may("reactivate") && (
        <Action>
          <Button
            variant="primary"
            size="lg"
            label={text.reactivate}
            clickAction={run(async () => {
              void refresh(
                await call("post", "/users/{userId}/reactivate", { path }),
              );
              say(fill(text.reactivated, values));
            })}
          />
        </Action>
      )}
      {may("deactivate") && (
        <Action>
          <DialogButton
            variant="destructive"
            label={text.deactivate}
            load={loadConfirm}
          >
            {({ Confirm }, close) => (
              <Confirm
                title={fill(text.deactivateTitle, values)}
                text={text.deactivateText}
                actionLabel={text.deactivate}
                action={async () => {
                  void refresh(
                    await call("post", "/users/{userId}/deactivate", { path }),
                  );
                  say(fill(text.deactivated, values));
                }}
                onFailure={setFailure}
                onClose={close}
              />
            )}
          </DialogButton>
        </Action>
      )}
      {/* The core leaves the action out for the last admin only. The button then explains why. */}
      {user.status === "active" && !may("deactivate") && (
        <Action>
          <DialogButton
            variant="destructive"
            label={text.deactivate}
            load={loadLastAdmin}
          >
            {({ LastAdmin }, close) => <LastAdmin onClose={close} />}
          </DialogButton>
        </Action>
      )}
    </Panel>
  );
}
