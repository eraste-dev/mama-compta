/**
 * Anneau de l'activité (FR-011, FR-040) : trois arcs arrondis séparés par un petit vide, le pourcentage
 * de chaque catégorie sur l'arc, le résultat de la période au centre et le choix Semaine / Mois dessous.
 * Dessin SVG sans dépendance. Pattern : composant de présentation, l'état de la période vient du parent.
 *
 * @param categories - parts à dessiner (déjà calculées).
 * @param result - résultat de la période, en FCFA entiers (venu du serveur).
 * @param period - période affichée.
 * @param onPeriod - appelé quand on change de période.
 */
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { keyframes } from "@mui/system";
import { TEXTS } from "../constants/texts";
import { formatFrancs } from "../services/format";
import type { ReportPeriod } from "../types/api";
import type { CategoryShare } from "../types/ui";

const SIZE = 200;
const STROKE = 24;
const RADIUS = (SIZE - STROKE) / 2;
const CIRCUMFERENCE = 2 * Math.PI * RADIUS;
const GAP = STROKE + 8; // les bouts arrondis dépassent d'une demi-épaisseur de chaque côté ; même un arc seul reste ouvert
const draw = keyframes`from { stroke-dasharray: 0 ${CIRCUMFERENCE}; }`;

interface RingProps {
  categories: CategoryShare[];
  result: number;
  period: ReportPeriod;
  onPeriod: (next: ReportPeriod) => void;
}

const PERIOD_CHOICES: ReadonlyArray<{ value: ReportPeriod; label: string }> = [
  { value: "week", label: TEXTS.periodWeek },
  { value: "month", label: TEXTS.periodMonth },
];

export function ActivityRing({ categories, result, period, onPeriod }: RingProps) {
  const drawn = categories.filter((c) => c.share > 0);
  let cursor = 0;
  const arcs = drawn.map((c) => {
    const start = cursor;
    cursor += c.share;
    const length = Math.max(c.share * CIRCUMFERENCE - GAP, 0.1);
    const middle = (start + c.share / 2) * 2 * Math.PI - Math.PI / 2;
    return { c, length, offset: start * CIRCUMFERENCE + GAP / 2, middle };
  });
  const caption = `${TEXTS.reportResult} · ${period === "week" ? TEXTS.reportWeek : TEXTS.reportMonth}`.toLowerCase();

  return (
    <Box data-reveal sx={{ display: "flex", flexDirection: "column", alignItems: "center", gap: 2.5,
      "@media (prefers-reduced-motion: reduce)": { "& circle": { animation: "none !important" } } }}>
      <Box sx={{ position: "relative", width: "min(280px, 34dvh)", aspectRatio: "1", filter: "drop-shadow(0 10px 18px rgba(0,0,0,.08))" }}>
        <svg viewBox={`0 0 ${SIZE} ${SIZE}`} width="100%" height="100%" role="img" aria-label={`${caption} ${formatFrancs(result)}`}>
                    {arcs.map(({ c, length, offset }) => (
            <circle key={c.key} cx={SIZE / 2} cy={SIZE / 2} r={RADIUS} fill="none" strokeWidth={STROKE} strokeLinecap="round"
              stroke={`var(--palette-${c.color}-main)`} strokeDasharray={`${length} ${CIRCUMFERENCE}`}
              strokeDashoffset={-offset} transform={`rotate(-90 ${SIZE / 2} ${SIZE / 2})`}
              style={{ animation: `${draw} .7s ease-out` }} />
          ))}
        </svg>
        {arcs.map(({ c, middle }) => (
          <Box key={c.key} sx={{ position: "absolute", px: 0.75, py: 0.25, borderRadius: "8px", fontSize: 12, fontWeight: 600,
            bgcolor: `rgba(var(--palette-${c.color}-mainChannel) / 0.2)`, backdropFilter: "blur(6px)", transform: "translate(-50%, -50%)",
            left: `${50 + (RADIUS / SIZE) * 100 * Math.cos(middle)}%`, top: `${50 + (RADIUS / SIZE) * 100 * Math.sin(middle)}%` }}>
            {Math.round(c.share * 100)}%
          </Box>
        ))}
        <Box sx={{ position: "absolute", inset: 0, display: "grid", placeContent: "center", textAlign: "center" }}>
          <Typography variant="body2" color="text.secondary">{caption}</Typography>
          <Typography sx={{ fontWeight: 700, fontSize: "1.75rem", fontVariantNumeric: "tabular-nums" }}>{formatFrancs(result)}</Typography>
        </Box>
      </Box>
      <Box role="group" aria-label={TEXTS.periodChoice} sx={{ display: "flex", gap: 3 }}>
        {PERIOD_CHOICES.map(({ value, label }) => (
          <Box key={value} component="button" type="button" aria-pressed={period === value} onClick={() => onPeriod(value)}
            sx={{ minHeight: 48, px: 1, font: "inherit", fontWeight: period === value ? 700 : 500, cursor: "pointer",
              border: 0, bgcolor: "transparent", color: period === value ? "text.primary" : "text.disabled" }}>
            {label}
          </Box>
        ))}
      </Box>
    </Box>
  );
}
