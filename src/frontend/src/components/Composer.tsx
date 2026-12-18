/** Zone de saisie « voix d'abord » : le micro au centre, le clavier et la lecture à voix haute de part et d'autre. */
import VolumeUpRounded from "@mui/icons-material/VolumeUpRounded";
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
  /** Dit à voix haute la dernière réponse (ou la question de l'accueil). */
  onSpeak: () => void;
}

/** Saisie au clavier : aucune carte, la barre de saisie et le micro flottent sur le fond, comme le reste. */
const sheet = { mb: { xs: 2, md: 3 } };

/** Pas de socle : la barre flotte sur le fond. Écrire à gauche, micro au centre, écouter à droite. */
const dock = {
  mb: { xs: 2, md: 3 },
  display: "flex",
  flexDirection: "column",
  alignItems: "center",
  gap: 1,
};

/** Petits ronds blancs (56 px, bien au-dessus des 48 exigés) de part et d'autre du micro. */
const side = {
  width: 56,
  height: 56,
  borderRadius: "50%",
  bgcolor: "background.paper",
  color: "text.primary",
  boxShadow: "0 4px 14px rgba(34,26,24,.07)",
  transition: "transform .15s",
  "&:active": { transform: "scale(.94)" },
  "&:focus-visible": { outline: "3px solid var(--palette-text-primary)", outlineOffset: 2 },
};

export function Composer({ disabled, onSend, onVoice, onSpeak }: Props) {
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
      <Box sx={{ display: "flex", alignItems: "center", justifyContent: "space-between", width: 1 }}>
        <ButtonBase aria-label={TEXTS.write} onClick={() => setTyping(true)} sx={side}><KeyboardRounded /></ButtonBase>
        <MicButton onClick={onVoice} />
        <ButtonBase aria-label={TEXTS.listen} onClick={onSpeak} sx={side}><VolumeUpRounded /></ButtonBase>
      </Box>
      <Typography variant="body2" sx={{ fontWeight: 700 }}>{TEXTS.tapToTalk}</Typography>
    </Box>
  );
}
