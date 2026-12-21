/** Ce qui est dû dans les deux sens, à part du résultat (FR-034). Le résultat du mois est dans l'anneau (FR-011). */
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { TEXTS } from "../constants/texts";
import { formatFrancs } from "../services/format";
import type { Journal } from "../types/api";

export function Results({ journal }: { journal: Journal }) {
  if (journal.toCollect <= 0 && journal.toPay <= 0) return null;
  return (
    <Box sx={{ display: "flex", flexDirection: "column", gap: 1.5 }}>
      {/* Le reste dû n'est pas un gain : il se dit à part, en toutes lettres (FR-034). */}
      {journal.toCollect > 0 && <Owed label={TEXTS.owedToYou} amount={journal.toCollect} />}
      {journal.toPay > 0 && <Owed label={TEXTS.youOwe} amount={journal.toPay} />}
    </Box>
  );
}

function Owed({ label, amount }: { label: string; amount: number }) {
  return (
    <Box data-reveal sx={{ px: 2.5, py: 1.5, borderRadius: "24px", border: 1, borderColor: "divider" }}>
      <Typography variant="body2">{label}</Typography>
      <Typography sx={{ fontWeight: 700 }}>{formatFrancs(amount)}</Typography>
    </Box>
  );
}
