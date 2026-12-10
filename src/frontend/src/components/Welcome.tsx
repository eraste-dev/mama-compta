/** Accueil tant que rien n'a été dit : une grande question et des exemples, près du pouce. */
import Box from "@mui/material/Box";
import { STARTERS, TEXTS } from "../constants/texts";
import { AccentTitle } from "./AccentTitle";
import { StarterCard } from "./StarterCard";

export function Welcome({ onStart }: { onStart: (phrase: string) => void }) {
  return (
    <Box sx={{ mt: "auto", width: 1, maxWidth: 720, mx: "auto", pt: 2, pb: 2, display: "flex",
      flexDirection: "column", gap: 3 }}>
      <Box>
        <AccentTitle tone="ink" lead={TEXTS.askLead} accent={TEXTS.askAccent} />
      </Box>
      {/* La carte coupée au bord invite à glisser. */}
      <Box component="ul" sx={{ display: "flex", gap: 1.25, overflowX: "auto", scrollSnapType: "x mandatory",
        scrollbarWidth: "none" }}>
        {STARTERS.map((starter) => (
          <StarterCard key={starter.name} starter={starter} onStart={onStart} />
        ))}
      </Box>
    </Box>
  );
}
