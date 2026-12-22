/**
 * Accueil tant que rien n'a été dit (FR-001, NFR-008) : l'avatar de l'assistant, son nom, la
 * question en grand. Rien d'autre : le micro est dans la barre du bas,
 * sous le pouce, et le gain du jour reste dans « Mon suivi ».
 */
import AutoAwesomeRounded from "@mui/icons-material/AutoAwesomeRounded";
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { TEXTS } from "../constants/texts";
import { AccentTitle } from "./AccentTitle";
import type { RefObject } from "react";
import type { AvatarState } from "../types/ui";
import { Avatar } from "./avatar/Avatar";

export function Welcome({ state, level }: { state: AvatarState; level: RefObject<() => number> }) {
  return (
    <Box sx={{ my: "auto", width: "calc(100% - 32px)", maxWidth: 600, mx: "auto", py: 2, display: "flex",
      flexDirection: "column", alignItems: "center", gap: 2.5, textAlign: "center" }}>
      <Box data-reveal sx={{ width: 1, display: "flex", justifyContent: "center" }}><Avatar state={state} level={level} /></Box>
      <Box data-reveal sx={{ display: "flex", alignItems: "center", gap: 1, px: 2, minHeight: 36, borderRadius: 99,
        bgcolor: "background.paper", boxShadow: "0 2px 10px rgba(34,26,24,.06)" }}>
        <AutoAwesomeRounded sx={{ fontSize: 18, color: "primary.main" }} />
        <Typography variant="body2" sx={{ fontWeight: 700 }}>{TEXTS.assistantName}</Typography>
      </Box>
      <AccentTitle tone="ink" lead={TEXTS.askLead} accent={TEXTS.askAccent} />
    </Box>
  );
}
