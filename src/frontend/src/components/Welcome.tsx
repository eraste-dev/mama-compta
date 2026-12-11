/**
 * Accueil tant que rien n'a été dit (FR-001, NFR-008) : une question, un exemple de phrase et
 * quatre raccourcis ronds alignés (vente, achat, dépense, gain). Le micro est en bas, sous le pouce.
 */
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { STARTERS, TEXTS } from "../constants/texts";
import { AccentTitle } from "./AccentTitle";
import { StarterCard } from "./StarterCard";

export function Welcome({ onStart }: { onStart: (phrase: string) => void }) {
  return (
    <Box sx={{ my: "auto", width: "calc(100% - 32px)", maxWidth: 600, mx: "auto", py: 2, display: "flex",
      flexDirection: "column", alignItems: "center", gap: 2.5, textAlign: "center" }}>
      <AccentTitle tone="ink" lead={TEXTS.askLead} accent={TEXTS.askAccent} />
      <Typography data-reveal color="text.secondary" sx={{ maxWidth: 420 }}>
        {TEXTS.sayFor} « {STARTERS[0].phrase} »
      </Typography>
      <Box component="ul" sx={{ width: 1, maxWidth: 460, display: "grid", gridTemplateColumns: "repeat(4, 1fr)",
        gap: 1, mt: 1 }}>
        {STARTERS.map((starter) => (
          <StarterCard key={starter.name} starter={starter} onStart={onStart} />
        ))}
      </Box>
    </Box>
  );
}
