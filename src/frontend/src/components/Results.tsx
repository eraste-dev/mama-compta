/** Résultat du jour en grand, semaine et mois en dessous, sans carte (FR-011). */
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { PERIODS, TEXTS } from "../constants/texts";
import { formatFrancs } from "../services/format";
import type { Journal } from "../types/api";

export function Results({ journal }: { journal: Journal }) {
  const [day, ...others] = PERIODS;
  return (
    <Box sx={{ display: "flex", flexDirection: "column", gap: 1.5 }}>
      <Box data-reveal>
        <Typography color="text.secondary">{day.name}</Typography>
        <Typography sx={{ fontWeight: 700, fontSize: "2.75rem", lineHeight: 1.15, fontVariantNumeric: "tabular-nums" }}>
          {journal.day.hasData ? formatFrancs(journal.day.net) : TEXTS.nothingNoted}
        </Typography>
        <Box sx={{ display: "flex", gap: 3, mt: 0.5 }}>
          {others.map(({ key, name }) => (
            <Typography key={key} variant="body2" color="text.secondary">
              {name} <Box component="strong" sx={{ color: "text.primary", fontWeight: 600, fontVariantNumeric: "tabular-nums" }}>
                {journal[key].hasData ? formatFrancs(journal[key].net) : TEXTS.nothingNoted}
              </Box>
            </Typography>
          ))}
        </Box>
      </Box>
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
