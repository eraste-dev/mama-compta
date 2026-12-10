/** Page d'attente des offres : aucun tarif tant qu'il n'est ni spécifié ni décidé. */
import AutoAwesomeRounded from "@mui/icons-material/AutoAwesomeRounded";
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { useRef } from "react";
import { TEXTS } from "../constants/texts";
import { useReveal } from "../hooks/useReveal";

export function PricingView() {
  const view = useRef<HTMLDivElement>(null);
  useReveal(view);

  return (
    <Box ref={view} sx={{ my: "auto", display: "flex", flexDirection: "column", alignItems: "center", gap: 2 }}>
      <AutoAwesomeRounded data-reveal color="primary" sx={{ fontSize: 56 }} />
      <Typography data-reveal variant="h5" sx={{ textAlign: "center" }}>
        {TEXTS.pricingSoon}
      </Typography>
    </Box>
  );
}
