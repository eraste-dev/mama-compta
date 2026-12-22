/**
 * Deux tuiles du mois, comme sur un relevé : ce qui est entré et ce qui est sorti (FR-011, FR-040).
 * Les chiffres viennent du rapport du serveur ; ici, aucune règle comptable. Pattern : composant de présentation.
 */
import ArrowOutwardRounded from "@mui/icons-material/ArrowOutwardRounded";
import SouthWestRounded from "@mui/icons-material/SouthWestRounded";
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import type { ReactElement } from "react";
import { TEXTS } from "../constants/texts";
import { useMerchantId } from "../hooks/useMerchantId";
import { useReport } from "../hooks/useReport";
import { formatFrancs } from "../services/format";

interface TileProps {
  label: string;
  amount: number;
  icon: ReactElement;
  /** Couleur du thème teintée en transparence : lisible en clair comme en sombre. */
  channel: "success" | "info";
}

function Tile({ label, amount, icon, channel }: TileProps) {
  return (
    <Box data-reveal sx={{ p: 2, borderRadius: "20px", minHeight: 112, display: "flex", flexDirection: "column", gap: 1.5,
      bgcolor: `rgba(var(--palette-${channel}-mainChannel) / 0.18)` }}>
      <Box sx={{ width: 28, height: 28, borderRadius: "50%", display: "grid", placeItems: "center",
        bgcolor: "text.primary", color: "background.default", "& svg": { fontSize: 16 } }}>
        {icon}
      </Box>
      <Box sx={{ mt: "auto" }}>
        <Typography variant="body2">{label} <Box component="span" sx={{ color: "text.secondary" }}>· {TEXTS.flowMonth}</Box></Typography>
        <Typography sx={{ fontWeight: 700, fontSize: "1.25rem", fontVariantNumeric: "tabular-nums" }}>{formatFrancs(amount)}</Typography>
      </Box>
    </Box>
  );
}

export function FlowTiles() {
  const { data } = useReport(useMerchantId(), "month");
  // Rien de noté, rapport en attente ou en erreur : on ne montre aucun chiffre inventé.
  if (!data?.hasData) return null;
  return (
    <Box sx={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 1.5 }}>
      <Tile label={TEXTS.flowIn} amount={data.sales} icon={<ArrowOutwardRounded />} channel="success" />
      <Tile label={TEXTS.flowOut} amount={data.purchases + data.expenses} icon={<SouthWestRounded />} channel="info" />
    </Box>
  );
}
