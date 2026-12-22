/**
 * Tuiles « Où va l'argent » (FR-011, FR-040) : montant et part en haut, libellé, puis une pastille ronde
 * colorée avec son icône (couleur + icône + mot, jamais la couleur seule). Pattern : composant de présentation.
 *
 * @param categories - les trois catégories de la période.
 */
import ReceiptLongOutlined from "@mui/icons-material/ReceiptLongOutlined";
import ShoppingBagOutlined from "@mui/icons-material/ShoppingBagOutlined";
import StorefrontOutlined from "@mui/icons-material/StorefrontOutlined";
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import type { ReactElement } from "react";
import { TEXTS } from "../constants/texts";
import { formatFrancs } from "../services/format";
import type { CategoryShare } from "../types/ui";

const ICONS: Record<CategoryShare["key"], ReactElement> = {
  sales: <StorefrontOutlined />,
  purchases: <ShoppingBagOutlined />,
  expenses: <ReceiptLongOutlined />,
};

export function CategoryTiles({ categories }: { categories: CategoryShare[] }) {
  return (
    <Box data-reveal sx={{ display: "flex", flexDirection: "column", gap: 1.5 }}>
      <Typography component="h3" variant="h6">{TEXTS.categoriesTitle}</Typography>
      <Box sx={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 1.5 }}>
        {categories.map((c) => (
          <Box key={c.key} sx={{ p: 2, borderRadius: "16px", minHeight: 128, display: "flex", flexDirection: "column", gap: 0.5,
            bgcolor: "background.neutral" }}>
            <Box sx={{ display: "flex", justifyContent: "space-between", gap: 1 }}>
              <Typography sx={{ fontWeight: 700, fontVariantNumeric: "tabular-nums" }}>{formatFrancs(c.amount)}</Typography>
              <Typography sx={{ fontWeight: 600 }}>{Math.round(c.share * 100)}%</Typography>
            </Box>
            <Typography variant="body2" color="text.secondary">{c.label}</Typography>
            <Box sx={{ mt: "auto", width: 36, height: 36, borderRadius: "50%", display: "grid", placeItems: "center",
              color: "common.white", bgcolor: `${c.color}.main`, "& svg": { fontSize: 20 } }}>
              {ICONS[c.key]}
            </Box>
          </Box>
        ))}
      </Box>
    </Box>
  );
}
