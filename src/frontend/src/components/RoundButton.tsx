/** Bouton rond posé sur le fond, repris dans les barres et sur l'écran vocal. */
import IconButton from "@mui/material/IconButton";
import type { ReactNode } from "react";

interface Props {
  label: string;
  onClick: () => void;
  children: ReactNode;
}

export function RoundButton({ label, onClick, children }: Props) {
  return (
    <IconButton aria-label={label} onClick={onClick}
      sx={{ width: 52, height: 52, bgcolor: "background.paper", color: "text.primary", flexShrink: 0,
        boxShadow: "0 6px 20px rgba(34,26,24,.08)", "&:hover": { bgcolor: "background.neutral" } }}>
      {children}
    </IconButton>
  );
}
