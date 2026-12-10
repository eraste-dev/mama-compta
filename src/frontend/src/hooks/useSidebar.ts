/**
 * Tiroir : épinglé à côté du contenu sur ordinateur (choix mémorisé sur l'appareil),
 * par-dessus et refermé après usage sur téléphone.
 */
import { useTheme } from "@mui/material/styles";
import useMediaQuery from "@mui/material/useMediaQuery";
import { useState } from "react";
import type { Sidebar } from "../types/ui";

const KEY = "mc-sidebar";

export function useSidebar(): Sidebar {
  const theme = useTheme();
  const isDocked = useMediaQuery(theme.breakpoints.up("md"), { noSsr: true });
  const [isPinned, setPinned] = useState(() => localStorage.getItem(KEY) === "open");
  const [isOver, setOver] = useState(false);
  const setOpen = (open: boolean) => {
    if (!isDocked) return setOver(open);
    localStorage.setItem(KEY, open ? "open" : "closed");
    setPinned(open);
  };

  return {
    isDocked,
    isOpen: isDocked ? isPinned : isOver,
    open: () => setOpen(true),
    close: () => setOpen(false),
  };
}
