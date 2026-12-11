/** Résultat du jour en grand, semaine et mois à côté (FR-011). */
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { PERIODS, TEXTS } from "../constants/texts";
import { formatFrancs } from "../services/format";
import type { Journal } from "../types/api";

export function Results({ journal }: { journal: Journal }) {
  return (
    <Box sx={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 1.5 }}>
      {PERIODS.map(({ key, name }) => {
        const isDay = key === "day";
        const { net, hasData } = journal[key];
        return (
          <Box data-reveal key={key} sx={{ p: 2.5, borderRadius: "24px", gridColumn: isDay ? "1 / -1" : "auto",
            bgcolor: isDay ? "text.primary" : "background.paper",
            color: isDay ? "background.default" : "text.primary" }}>
            <Typography>{name}</Typography>
            <Typography sx={{ fontWeight: 800, fontSize: isDay ? "2.75rem" : "1.375rem" }}>
              {hasData ? formatFrancs(net) : TEXTS.nothingNoted}
            </Typography>
          </Box>
        );
      })}
      {/* Le reste dû n'est pas un gain : il se dit à part, en toutes lettres (FR-034). */}
      {journal.toCollect > 0 && <Owed label={TEXTS.owedToYou} amount={journal.toCollect} />}
      {journal.toPay > 0 && <Owed label={TEXTS.youOwe} amount={journal.toPay} />}
    </Box>
  );
}

function Owed({ label, amount }: { label: string; amount: number }) {
  return (
    <Box data-reveal sx={{ gridColumn: "1 / -1", px: 2.5, py: 1.5, borderRadius: "24px", border: 1, borderColor: "divider" }}>
      <Typography variant="body2">{label}</Typography>
      <Typography sx={{ fontWeight: 700 }}>{formatFrancs(amount)}</Typography>
    </Box>
  );
}
