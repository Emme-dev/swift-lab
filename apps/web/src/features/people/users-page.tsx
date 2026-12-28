"use client";

import { Button } from "@astryxdesign/core/Button";
import { Icon } from "@astryxdesign/core/Icon";
import { HStack, VStack } from "@astryxdesign/core/Stack";
import { Text } from "@astryxdesign/core/Text";
import {
  keepPreviousData,
  useInfiniteQuery,
  useQuery,
} from "@tanstack/react-query";
import { useState } from "react";
import { useSession } from "@/features/session/session";
import { DialogButton } from "@/lib/dialog-button";
import { FailureNotice } from "@/lib/form";
import { showTime } from "@/lib/lists";
import { EmptyPanel, Filters, LoadFailure, NoMatches } from "@/lib/page-parts";
import { Initials, LoadingRecords, OpenLink, Records } from "@/lib/records";
import { SearchField } from "@/lib/search-field";
import { Select } from "@/lib/select";
import { useFilters } from "@/lib/use-filters";
import { InviteIcon } from "@/lib/work-icons";
import { work } from "../../../messages/en-work";
import { AdminHeader } from "./admin-header";
import {
  departmentsQuery,
  roleFilters,
  statusFilters,
  usersQuery,
  type User,
} from "./queries";
import { nameRoles } from "./roles";
import { UserStatus } from "./user-status";

const loadInvite = () => import("./invite-user");
const { users: text } = work;

function InviteButton({ isMain = false }: Readonly<{ isMain?: boolean }>) {
  return (
    <DialogButton
      load={loadInvite}
      label={text.invite}
      variant="primary"
      isOutlined={!isMain}
      width={isMain ? undefined : "auto"}
      icon={isMain ? <Icon icon={InviteIcon} /> : undefined}
    >
      {({ InviteUser }, close) => <InviteUser onClose={close} />}
    </DialogButton>
  );
}

export function UsersPage() {
  const { filters, isFiltered, setFilter, clearFilters } = useFilters([
    "q",
    "role",
    "status",
  ]);
  const [cleared, setCleared] = useState(0);
  const { data, error, isFetching, refetch, ...more } = useInfiniteQuery({
    ...usersQuery(filters),
    placeholderData: keepPreviousData,
  });
  const users = data?.pages.flatMap(({ items }) => items);
  const isAlone = !isFiltered && users?.length === 1;

  return (
    <>
      <AdminHeader tab="users" action={<InviteButton isMain />} />
      {!isAlone && !(error && !users) && (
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
            label={text.role}
            emptyText={text.allRoles}
            isOptional
            isMarkedOptional={false}
            value={filters.role}
            onChange={(value) => setFilter("role", value)}
            options={roleFilters.map((value) => ({
              value,
              label: work.roles[value],
            }))}
          />
          <Select
            label={text.status}
            emptyText={text.allStatuses}
            isOptional
            isMarkedOptional={false}
            value={filters.status}
            onChange={(value) => setFilter("status", value)}
            options={statusFilters.map((value) => ({
              value,
              label: text[value],
            }))}
          />
        </Filters>
      )}
      {!users && !error && <LoadingRecords />}
      {!users && !!error && (
        <LoadFailure
          title={text.notLoaded}
          error={error}
          isRetrying={isFetching}
          onRetry={() => void refetch()}
        />
      )}
      {users && !!error && <FailureNotice error={error} />}
      {users?.length === 0 && (
        <NoMatches
          onClear={() => {
            clearFilters();
            setCleared((count) => count + 1);
          }}
        />
      )}
      {isAlone && (
        <EmptyPanel
          title={text.onlyYouTitle}
          text={text.onlyYouText}
          action={<InviteButton />}
        />
      )}
      {users && users.length > 0 && <UserList users={users} />}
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

function UserList({ users }: Readonly<{ users: User[] }>) {
  const { timeZone } = useSession().user;
  const { data: departments } = useQuery(departmentsQuery);
  const nameDepartment = ({ departmentId }: User) =>
    departments?.find(({ id }) => id === departmentId)?.name ?? "";
  const person = ({ id, name, email }: User) => (
    <HStack gap={3} align="center">
      <Initials name={name} />
      <VStack>
        <OpenLink href={`/admin/users/${id}`}>{name}</OpenLink>
        <Text type="supporting" color="secondary" wordBreak="break-word">
          {email}
        </Text>
      </VStack>
    </HStack>
  );
  return (
    <Records
      label={text.tab}
      items={users}
      columns={[
        { key: "name", header: text.name, show: person },
        {
          key: "department",
          header: text.department,
          width: 150,
          show: nameDepartment,
        },
        {
          key: "roles",
          header: work.roles.label,
          width: 170,
          show: ({ roles }) => nameRoles(roles),
        },
        {
          key: "status",
          header: text.status,
          width: 150,
          show: ({ status }) => <UserStatus status={status} />,
        },
        {
          key: "lastActive",
          header: text.lastActive,
          width: 180,
          show: ({ lastSeenAt }) => (
            <Text color="secondary">
              {lastSeenAt ? showTime(lastSeenAt, timeZone) : text.notYet}
            </Text>
          ),
        },
      ]}
      showOnPhone={(user) => (
        <VStack gap={2}>
          {person(user)}
          <HStack justify="between" align="center" gap={2}>
            <VStack>
              <Text weight="medium">{nameRoles(user.roles)}</Text>
              <Text type="supporting" color="secondary">
                {nameDepartment(user)}
              </Text>
            </VStack>
            <UserStatus status={user.status} />
          </HStack>
        </VStack>
      )}
    />
  );
}
