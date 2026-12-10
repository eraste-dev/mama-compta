/** Pictogramme d'un type d'opération, toujours accompagné de son nom écrit. */
import PaymentsRounded from "@mui/icons-material/PaymentsRounded";
import SavingsRounded from "@mui/icons-material/SavingsRounded";
import SellRounded from "@mui/icons-material/SellRounded";
import ShoppingBagRounded from "@mui/icons-material/ShoppingBagRounded";
import Box from "@mui/material/Box";
import type { EntryKind } from "../types/api";

const ICONS = {
  sale: SellRounded,
  purchase: ShoppingBagRounded,
  business_expense: PaymentsRounded,
  personal_expense: PaymentsRounded,
  savings: SavingsRounded,
} as const;

export function KindIcon({ kind }: { kind: EntryKind }) {
  const Icon = ICONS[kind];
  return (
    <Box
      sx={{ width: 48, height: 48, flexShrink: 0, borderRadius: "50%", display: "grid", placeItems: "center",
        bgcolor: "background.neutral", color: kind === "sale" ? "success.main" : "text.primary" }}
    >
      <Icon />
    </Box>
  );
}
