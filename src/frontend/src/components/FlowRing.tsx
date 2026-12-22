/**
 * Anneau du mois : la part sortie et la part qui reste, avec le résultat au centre (FR-011, FR-040).
 * Dessin SVG sans dépendance : deux arcs seulement. La phrase sous l'anneau dit la même chose
 * en toutes lettres, pour ne jamais compter sur la couleur seule.
 */
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { keyframes } from "@mui/system";
import { TEXTS } from "../constants/texts";
import { useMerchantId } from "../hooks/useMerchantId";
import { useReport } from "../hooks/useReport";
import { flowShares } from "../services/chartMath";
import { formatFrancs } from "../services/format";

const SIZE = 120;
const STROKE = 14;
const RADIUS = (SIZE - STROKE) / 2;
const CIRCUMFERENCE = 2 * Math.PI * RADIUS;

/** L'arc se trace en 700 ms (propriété de dessin SVG, sans effet sur la mise en page). */
const draw = keyframes`from { stroke-dasharray: 0 ${CIRCUMFERENCE}; }`;

function Arc({ start, share, color }: { start: number; share: number; color: string }) {
  if (share <= 0) return null;
  return (
    <circle cx={SIZE / 2} cy={SIZE / 2} r={RADIUS} fill="none" strokeWidth={STROKE}
      stroke={color}
      strokeDasharray={`${share * CIRCUMFERENCE} ${CIRCUMFERENCE}`}
      strokeDashoffset={-start * CIRCUMFERENCE}
      transform={`rotate(-90 ${SIZE / 2} ${SIZE / 2})`}
      style={{ animation: `${draw} .7s ease-out` }} />
  );
}

export function FlowRing() {
  const { data } = useReport(useMerchantId(), "month");
  if (!data?.hasData) return null;

  const outflow = data.purchases + data.expenses;
  const { out, kept } = flowShares(data.sales, outflow);
  const summary = TEXTS.ringSummary.replace("{in}", formatFrancs(data.sales)).replace("{out}", formatFrancs(outflow));

  return (
    <Box data-reveal sx={{ py: 1, display: "flex", flexDirection: "column", gap: 2,
      "@media (prefers-reduced-motion: reduce)": { "& circle": { animation: "none !important" } } }}>
      <Typography component="h3" variant="h6">{TEXTS.ringTitle}</Typography>
      <Box sx={{ position: "relative", width: 200, height: 200, alignSelf: "center" }}>
        <svg viewBox={`0 0 ${SIZE} ${SIZE}`} width="100%" height="100%" role="img" aria-label={summary}>
          <circle cx={SIZE / 2} cy={SIZE / 2} r={RADIUS} fill="none" strokeWidth={STROKE} stroke="var(--palette-background-neutral)" />
          <Arc start={0} share={out} color="var(--palette-info-main)" />
          <Arc start={out} share={kept} color="var(--palette-success-main)" />
        </svg>
        <Box sx={{ position: "absolute", inset: 0, display: "grid", placeContent: "center", textAlign: "center" }}>
          <Typography variant="body2" color="text.secondary">{TEXTS.reportResult}</Typography>
          <Typography sx={{ fontWeight: 700, fontSize: "1.5rem", fontVariantNumeric: "tabular-nums" }}>{formatFrancs(data.result)}</Typography>
        </Box>
      </Box>
      <Typography variant="body2" color="text.secondary" sx={{ textAlign: "center" }}>{summary}</Typography>
    </Box>
  );
}
