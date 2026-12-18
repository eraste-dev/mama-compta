/** Une phrase de la discussion ; celle de l'assistant peut être écoutée (FR-010). */
import CheckRounded from "@mui/icons-material/CheckRounded";
import ContentCopyRounded from "@mui/icons-material/ContentCopyRounded";
import VolumeUpRounded from "@mui/icons-material/VolumeUpRounded";
import Box from "@mui/material/Box";
import IconButton from "@mui/material/IconButton";
import Typography from "@mui/material/Typography";
import { useCopyToClipboard } from "minimal-shared/hooks";
import { useRef, useState } from "react";
import { TEXTS } from "../constants/texts";
import { useReveal } from "../hooks/useReveal";
import { RichText } from "./RichText";
import { plainText } from "../services/richText";
import { speak } from "../services/speech";
import type { Line } from "../types/api";

export function Bubble({ line }: { line: Line }) {
  const isMerchant = line.author === "merchant";
  const bubble = useRef<HTMLLIElement>(null);
  const [isCopied, setCopied] = useState(false);
  useReveal(bubble, { delay: isMerchant ? 0 : 0.25 });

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
      ref={bubble}
      data-reveal
      sx={{
        alignSelf: isMerchant ? "flex-end" : "flex-start",
        maxWidth: "88%",
        display: "flex",
        flexDirection: "column",
        alignItems: isMerchant ? "flex-end" : "flex-start",
      }}
    >
      <Box sx={{ px: 2, py: 1.5, borderRadius: "20px",
        bgcolor: isMerchant ? "text.primary" : "background.paper",
        color: isMerchant ? "background.default" : "text.primary" }}>
        <Typography sx={{ whiteSpace: "pre-line" }}><RichText text={line.text} /></Typography>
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
