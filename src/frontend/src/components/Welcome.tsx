/**
 * Accueil tant que rien n'a été dit (FR-001, NFR-008) : une question, un exemple de phrase et
 * quatre cartes posées en croix autour de la signature sonore. Le micro est en bas, sous le pouce.
 */
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { STARTERS, TEXTS } from "../constants/texts";
import { AccentTitle } from "./AccentTitle";
import { SoundMark } from "./SoundMark";
import { StarterCard } from "./StarterCard";

/** Place de chaque carte dans la grille 3 × 3 : haut, gauche, droite, bas ; le centre porte la signature. */
const CROSS = { sale: [2, 1], purchase: [1, 2], expense: [3, 2], gain: [2, 3] } as const;

export function Welcome({ onStart }: { onStart: (phrase: string) => void }) {
  return (
    <Box sx={{ my: "auto", width: "calc(100% - 32px)", maxWidth: 600, mx: "auto", py: 2, display: "flex",
      flexDirection: "column", alignItems: "center", gap: 2.5, textAlign: "center" }}>
      <AccentTitle tone="ink" lead={TEXTS.askLead} accent={TEXTS.askAccent} />
      <Typography data-reveal color="text.secondary" sx={{ maxWidth: 420 }}>
        {TEXTS.sayFor} « {STARTERS[0].phrase} »
      </Typography>
      <Box component="ul" sx={{ width: 1, maxWidth: 460, display: "grid", gridTemplateColumns: "repeat(3, 1fr)",
        gridAutoRows: "minmax(92px, auto)", gap: 1 }}>
        {STARTERS.map((starter) => (
          <StarterCard key={starter.name} starter={starter} onStart={onStart} cell={CROSS[starter.icon]} />
        ))}
        <Box component="li" aria-hidden sx={{ gridColumn: 2, gridRow: 2, display: "grid", placeItems: "center" }}>
          <SoundMark scale={0.55} />
        </Box>
      </Box>
    </Box>
  );
}
