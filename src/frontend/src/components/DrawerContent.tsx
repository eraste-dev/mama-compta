/** Tiroir déplié : nom et recherche en tête, actions compactes, puis les opérations récentes. */
import EditSquare from "@mui/icons-material/EditSquare";
import Box from "@mui/material/Box";
import { useRef } from "react";
import { TEXTS } from "../constants/texts";
import { useReveal } from "../hooks/useReveal";
import type { MenuProps } from "../types/ui";
import { AccountFooter } from "./AccountFooter";
import { DrawerHeader } from "./DrawerHeader";
import { DrawerRow } from "./DrawerRow";
import { NAV_LINKS } from "./navLinks";
import { ChatList } from "./ChatList";
import { ScrollArea } from "./ScrollArea";

export function DrawerContent({ sidebar, screen, onChange, onNewChat, onSearch, onAccount, chats }: MenuProps & { onSearch: () => void }) {
  const list = useRef<HTMLDivElement>(null);
  useReveal(list, { delay: 0.1 });
  const then = (action: () => void) => () => {
    action();
    // Épinglé, le tiroir reste ouvert après un choix.
    if (!sidebar.isDocked) sidebar.close();
  };

  return (
    <>
      <DrawerHeader onSearch={onSearch} onClose={sidebar.close} />
      <ScrollArea>
        <Box ref={list} sx={{ display: "flex", flexDirection: "column", gap: 0.5, pb: 2 }}>
          <DrawerRow isSelected={screen === "talk"} onClick={then(onNewChat)}>
            <EditSquare fontSize="small" />
            {TEXTS.newChat}
          </DrawerRow>
          {NAV_LINKS.map(({ screen: target, name, Icon }) => (
            <DrawerRow key={target} isSelected={screen === target} onClick={then(() => onChange(target))}>
              <Icon fontSize="small" />
              {name}
            </DrawerRow>
          ))}
          {chats && (
            <ChatList activeId={chats.activeId} onBeforeDelete={chats.onBeforeDelete}
              onOpen={(id) => then(() => chats.onOpen(id))()} />
          )}
        </Box>
      </ScrollArea>
      {onAccount && <AccountFooter onClick={then(onAccount)} />}
    </>
  );
}
