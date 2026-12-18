/** Bulle « l'assistante écrit » : trois points animés pendant qu'on attend la réponse du serveur (FR-003). */
import Box from "@mui/material/Box";
import { keyframes } from "@mui/system";
import { TEXTS } from "../constants/texts";

const bounce = keyframes`
  0%, 60%, 100% { transform: translateY(0); opacity: 0.4; }
  30% { transform: translateY(-4px); opacity: 1; }
`;
const DOTS = [0, 1, 2];

export function TypingBubble() {
  return (
    <Box component="li" role="status" aria-label={TEXTS.thinking} sx={{ alignSelf: "flex-start", listStyle: "none" }}>
      <Box sx={{ display: "flex", gap: 0.75, px: 2, py: 2, borderRadius: "20px", bgcolor: "background.paper" }}>
        {DOTS.map((i) => (
          <Box key={i} sx={{
            width: 8, height: 8, borderRadius: "50%", bgcolor: "text.secondary",
            animation: `${bounce} 1.2s ease-in-out ${i * 0.15}s infinite`,
            "@media (prefers-reduced-motion: reduce)": { animation: "none", opacity: 0.7 },
          }} />
        ))}
      </Box>
    </Box>
  );
}
