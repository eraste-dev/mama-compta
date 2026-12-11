/** Zone de saisie « voix d'abord » : le micro au centre, le clavier sur demande. */
import KeyboardRounded from "@mui/icons-material/KeyboardRounded";
import Box from "@mui/material/Box";
import ButtonBase from "@mui/material/ButtonBase";
import Typography from "@mui/material/Typography";
import { useState } from "react";
import { TEXTS } from "../constants/texts";
import { MicButton } from "./MicButton";
import { TextField } from "./TextField";

interface Props {
  disabled: boolean;
  onSend: (text: string) => Promise<boolean>;
  onVoice: () => void;
}

/** Panneau calme et contrasté qui porte la saisie, posé au bas de l'écran. */
const sheet = {
  mb: { xs: 1.5, md: 3 },
  p: 2,
  borderRadius: "32px",
  bgcolor: "background.paper",
  boxShadow: "0 -10px 40px rgba(34,26,24,.10)",
};

/** Pas de socle blanc : le micro flotte sur le fond, comme les cartes du dessus. */
const dock = {
  mb: { xs: 2, md: 3 },
  display: "flex",
  flexDirection: "column",
  alignItems: "center",
  gap: 1.25,
};

/** Bouton « Écrire » : même langage que les cartes (grands arrondis, teinte douce), icône et mot. */
const writeChip = {
  gap: 0.75,
  px: 1.75,
  height: 44,
  borderRadius: "22px",
  bgcolor: "background.paper",
  color: "text.primary",
  font: "inherit",
  fontSize: "0.9rem",
  fontWeight: 700,
  boxShadow: "0 4px 14px rgba(34,26,24,.07)",
  "&:hover": { bgcolor: "background.neutral" },
  "&:focus-visible": { outline: "3px solid var(--palette-text-primary)", outlineOffset: 2 },
};

export function Composer({ disabled, onSend, onVoice }: Props) {
  const [isTyping, setTyping] = useState(false);

  if (isTyping) {
    return (
      <Box data-reveal sx={{ ...sheet, display: "flex", alignItems: "center", gap: 1.5 }}>
        <TextField disabled={disabled} onSend={onSend} />
        <MicButton onClick={onVoice} size={56} />
      </Box>
    );
  }
  return (
    <Box data-reveal sx={dock}>
      <MicButton onClick={onVoice} />
      <Typography variant="body2" sx={{ fontWeight: 700 }}>{TEXTS.tapToTalk}</Typography>
      <ButtonBase aria-label={TEXTS.write} onClick={() => setTyping(true)} sx={writeChip}>
        <KeyboardRounded fontSize="small" />
        {TEXTS.write}
      </ButtonBase>
    </Box>
  );
}
