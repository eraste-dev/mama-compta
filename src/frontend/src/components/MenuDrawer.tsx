/** Navigation : sur ordinateur tiroir épinglé ou barre d'icônes ; sur téléphone tiroir par-dessus. */
import Box from "@mui/material/Box";
import Drawer from "@mui/material/Drawer";
import { useState } from "react";
import type { MenuProps } from "../types/ui";
import { AccountDialog } from "./AccountDialog";
import { DrawerContent } from "./DrawerContent";
import { MiniRail } from "./MiniRail";
import { SearchDialog } from "./SearchDialog";

// Marges sur la grille de 4 px : 16 autour, 24 entre la tête et la liste.
const paper = { p: 2, gap: 3, display: "flex", flexDirection: "column" };

function Panel(props: MenuProps & { onSearch: () => void }) {
  const { sidebar, screen, onChange, onNewChat, onSearch, onAccount } = props;
  if (!sidebar.isDocked) {
    return (
      <Drawer open={sidebar.isOpen} onClose={sidebar.close}
        slotProps={{ paper: { sx: { ...paper, width: "min(84vw, 300px)", backgroundImage: "none" } } }}>
        <DrawerContent {...props} />
      </Drawer>
    );
  }
  if (!sidebar.isOpen) {
    return <MiniRail screen={screen} onExpand={sidebar.open} onNewChat={onNewChat} onSearch={onSearch}
      onChange={onChange} onAccount={onAccount} />;
  }
  return (
    <Box component="aside" sx={{ ...paper, width: 280, flexShrink: 0, height: "100dvh",
      borderRight: "1px solid", borderColor: "divider" }}>
      <DrawerContent {...props} />
    </Box>
  );
}

export function MenuDrawer(props: MenuProps) {
  const [isSearching, setSearching] = useState(false);
  const [isAccountOpen, setAccountOpen] = useState(false);
  const pick = () => {
    setSearching(false);
    props.onChange("follow");
    if (!props.sidebar.isDocked) props.sidebar.close();
  };

  return (
    <>
      <Panel {...props} onSearch={() => setSearching(true)} onAccount={() => setAccountOpen(true)} />
      <AccountDialog isOpen={isAccountOpen} onClose={() => setAccountOpen(false)} />
      <SearchDialog isOpen={isSearching} onClose={() => setSearching(false)} onPick={pick} />
    </>
  );
}
