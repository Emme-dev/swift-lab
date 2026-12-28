"use client";

import { BottomSheet } from "@astryxdesign/core/BottomSheet";
import { Button } from "@astryxdesign/core/Button";
import { List, ListItem } from "@astryxdesign/core/List";
import { VStack } from "@astryxdesign/core/Stack";
import { Heading, Text } from "@astryxdesign/core/Text";
import { useRouter } from "next/navigation";
import { useState } from "react";
import {
  areaPaths,
  signOut,
  useSession,
  type Area,
} from "@/features/session/session";
import { FailureNotice } from "@/lib/form";
import { fill, messages } from "@/lib/messages";
import { ThemeSwitch } from "@/lib/theme";

/** What "More" opens on a phone. Loaded only then. */
export function MoreSheet({
  area,
  isOpen,
  onOpenChange,
}: Readonly<{
  area: Area;
  isOpen: boolean;
  onOpenChange: (isOpen: boolean) => void;
}>) {
  return (
    <BottomSheet
      isOpen={isOpen}
      onOpenChange={onOpenChange}
      label={messages.navigation.more}
      height="hug"
      padding={4}
    >
      <More area={area} close={() => onOpenChange(false)} />
    </BottomSheet>
  );
}

function More({ area, close }: Readonly<{ area: Area; close: () => void }>) {
  const { areas, tenant, user } = useSession();
  const router = useRouter();
  const [failure, setFailure] = useState<unknown>();
  const leave = (everywhere: boolean) => () => {
    setFailure(undefined);
    return signOut(everywhere).catch(setFailure);
  };
  return (
    <VStack gap={6}>
      <VStack>
        <Heading level={2}>{tenant.name}</Heading>
        <Text type="supporting" color="secondary" wordBreak="break-word">
          {fill(messages.navigation.signedInAs, { email: user.email })}
        </Text>
      </VStack>
      {areas.length > 1 && (
        <List header={messages.navigation.switchArea}>
          {areas.map((one) => (
            <ListItem
              key={one}
              label={messages.areas[one]}
              isSelected={one === area}
              onClick={() => {
                close();
                router.push(areaPaths[one]);
              }}
            />
          ))}
        </List>
      )}
      <ThemeSwitch />
      {!!failure && <FailureNotice error={failure} />}
      <VStack gap={2}>
        <Button
          label={messages.navigation.signOut}
          clickAction={leave(false)}
        />
        <Button
          variant="ghost"
          label={messages.navigation.signOutEverywhere}
          clickAction={leave(true)}
        />
      </VStack>
    </VStack>
  );
}
