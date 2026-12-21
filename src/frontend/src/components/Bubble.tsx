/** Une phrase de la discussion, en bulle à queue façon WhatsApp ; celle de l'assistant peut être écoutée (FR-010). */
import AccessTimeRounded from "@mui/icons-material/AccessTimeRounded";
import CheckRounded from "@mui/icons-material/CheckRounded";
import ContentCopyRounded from "@mui/icons-material/ContentCopyRounded";
import DoneAllRounded from "@mui/icons-material/DoneAllRounded";
import VolumeUpRounded from "@mui/icons-material/VolumeUpRounded";
import Box from "@mui/material/Box";
import IconButton from "@mui/material/IconButton";
import Typography from "@mui/material/Typography";
import { keyframes } from "@mui/system";
import { useCopyToClipboard } from "minimal-shared/hooks";
import { useState } from "react";
import { TEXTS } from "../constants/texts";
import { RichText } from "./RichText";
import { plainText } from "../services/richText";
import { speak } from "../services/speech";
import { bubbleSx } from "./bubbleStyle";
import type { Line } from "../types/api";

/** Apparition courte depuis le coin de la queue : 180 ms, transform et opacité seulement. */
const pop = keyframes`
  from { opacity: 0; transform: translateY(6px) scale(.96); }
  to { opacity: 1; transform: none; }
`;

const formatTime = (at: number) =>
  new Date(at).toLocaleTimeString("fr-FR", { hour: "2-digit", minute: "2-digit" });

interface Props {
  line: Line;
  /** Première bulle d'une série du même auteur : seule elle porte la queue. */
  isFirstOfRun?: boolean;
}

export function Bubble({ line, isFirstOfRun = true }: Props) {
  const isMerchant = line.author === "merchant";
  const [isCopied, setCopied] = useState(false);

  // La copie peut être refusée (page non sécurisée) : on n'affiche « Copié » que si elle a réussi.
  const { copy } = useCopyToClipboard();
  const copyLine = async () => {
    if (!(await copy(plainText(line.text)))) return;
    setCopied(true);
    window.setTimeout(() => setCopied(false), 1500);
  };

  return (
    <Box
      component="li"
      data-author={line.author}
      sx={{
        alignSelf: isMerchant ? "flex-end" : "flex-start",
        maxWidth: "85%",
        mt: isFirstOfRun ? 1 : 0,
        display: "flex",
        flexDirection: "column",
        alignItems: isMerchant ? "flex-end" : "flex-start",
        transformOrigin: isMerchant ? "top right" : "top left",
        animation: `${pop} .18s ease-out`,
        "@media (prefers-reduced-motion: reduce)": { animation: "none" },
      }}
    >
      <Box sx={[bubbleSx(isMerchant, isFirstOfRun), { px: 1.5, pt: 0.75, pb: 0.5 }]}>
        <Typography component="div" sx={{ whiteSpace: "pre-line" }}>
          <RichText text={line.text} />
        </Typography>
        {line.at !== undefined && (
          <Box sx={{ display: "flex", justifyContent: "flex-end", alignItems: "center", gap: 0.5, mt: -0.25,
            opacity: 0.7, fontSize: 11, lineHeight: 1.4, fontVariantNumeric: "tabular-nums" }}>
            {formatTime(line.at)}
            {isMerchant && (line.pending
              ? <AccessTimeRounded aria-label="Envoi en cours" sx={{ fontSize: 14 }} />
              : <DoneAllRounded aria-label="Envoyé" sx={{ fontSize: 16 }} />)}
          </Box>
        )}
      </Box>
      {/* Actions discrètes sous la réponse, comme dans les assistants de discussion. */}
      {!isMerchant && (
        <Box sx={{ display: "flex", ml: -0.5 }}>
          <IconButton aria-label={TEXTS.listen} onClick={() => speak(line.text)} sx={{ width: 48, height: 48 }}>
            <VolumeUpRounded />
          </IconButton>
          <IconButton aria-label={isCopied ? TEXTS.copied : TEXTS.copy} onClick={() => void copyLine()} sx={{ width: 48, height: 48 }}>
            {isCopied ? <CheckRounded /> : <ContentCopyRounded />}
          </IconButton>
        </Box>
      )}
    </Box>
  );
}
