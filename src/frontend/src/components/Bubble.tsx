/** Une phrase de la discussion ; celle de l'assistant peut être écoutée (FR-010). */
import VolumeUpRounded from "@mui/icons-material/VolumeUpRounded";
import Box from "@mui/material/Box";
import IconButton from "@mui/material/IconButton";
import Typography from "@mui/material/Typography";
import { useRef } from "react";
import { TEXTS } from "../constants/texts";
import { useReveal } from "../hooks/useReveal";
import { speak } from "../services/speech";
import type { Line } from "../types/api";

export function Bubble({ line }: { line: Line }) {
  const isMerchant = line.author === "merchant";
  const bubble = useRef<HTMLLIElement>(null);
  useReveal(bubble, { delay: isMerchant ? 0 : 0.25 });

  return (
    <Box
      component="li"
      ref={bubble}
      data-reveal
      sx={{
        alignSelf: isMerchant ? "flex-end" : "flex-start",
        maxWidth: "88%",
        display: "flex",
        alignItems: "flex-end",
        gap: 0.5,
        px: 2,
        py: 1.5,
        borderRadius: "20px",
        bgcolor: isMerchant ? "text.primary" : "background.paper",
        color: isMerchant ? "background.default" : "text.primary",
      }}
    >
      <Typography sx={{ whiteSpace: "pre-line" }}>{line.text}</Typography>
      {!isMerchant && (
        <IconButton aria-label={TEXTS.listen} onClick={() => speak(line.text)} sx={{ width: 48, height: 48, m: -1 }}>
          <VolumeUpRounded />
        </IconButton>
      )}
    </Box>
  );
}
