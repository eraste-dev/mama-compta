/** Bulle « l'assistante écrit » : trois points animés pendant qu'on attend la réponse du serveur (FR-003). */
import Box from "@mui/material/Box";
import { keyframes } from "@mui/system";
import { TEXTS } from "../constants/texts";
import { bubbleSx } from "./bubbleStyle";

const bounce = keyframes`
  0%, 60%, 100% { transform: translateY(0); opacity: 0.4; }
  30% { transform: translateY(-3px); opacity: 1; }
`;
const DOTS = [0, 1, 2];

export function TypingBubble() {
  return (
    <Box component="li" role="status" aria-label={TEXTS.thinking} sx={{ alignSelf: "flex-start", listStyle: "none" }}>
      <Box sx={[bubbleSx(false, true), { display: "flex", gap: 0.5, px: 1.75, py: 1.75 }]}>
        {DOTS.map((i) => (
          <Box key={i} sx={{
            width: 7, height: 7, borderRadius: "50%", bgcolor: "text.secondary",
            animation: `${bounce} 1.2s ease-in-out ${i * 0.15}s infinite`,
            "@media (prefers-reduced-motion: reduce)": { animation: "none", opacity: 0.7 },
          }} />
        ))}
      </Box>
    </Box>
  );
}
