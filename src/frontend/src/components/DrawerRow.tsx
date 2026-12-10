/** Ligne compacte du tiroir. */
import ListItemButton from "@mui/material/ListItemButton";
import type { ReactNode } from "react";

interface Props {
  isSelected?: boolean;
  onClick: () => void;
  children: ReactNode;
}

export function DrawerRow({ isSelected = false, onClick, children }: Props) {
  return (
    <ListItemButton data-reveal selected={isSelected} onClick={onClick}
      sx={{ flexGrow: 0, flexShrink: 0, gap: 1.5, minHeight: 44, px: 1.5, borderRadius: "12px",
        "&.Mui-selected, &.Mui-selected:hover": { bgcolor: "background.neutral" } }}>
      {children}
    </ListItemButton>
  );
}
