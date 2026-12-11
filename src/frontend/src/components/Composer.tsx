/** Zone de saisie « voix d'abord » : le micro au centre, le clavier sur demande. */
import KeyboardRounded from "@mui/icons-material/KeyboardRounded";
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { useState } from "react";
import { TEXTS } from "../constants/texts";
import { MicButton } from "./MicButton";
import { RoundButton } from "./RoundButton";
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

const dome = {
  mb: { xs: 1.5, md: 3 },
  px: 2,
  pt: 3.5,
  pb: 2,
  bgcolor: "background.paper",
  borderRadius: "50% 50% 28px 28px / 44px 44px 28px 28px",
  boxShadow: "0 -6px 30px rgba(34,26,24,.06)",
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
    // Socle en dôme : le micro repose dessus, comme sur la référence validée.
    <Box data-reveal sx={{ ...dome, display: "grid", gridTemplateColumns: "1fr auto 1fr", alignItems: "center",
      justifyItems: "center", rowGap: 1.5 }}>
      <RoundButton label={TEXTS.write} onClick={() => setTyping(true)}>
        <KeyboardRounded />
      </RoundButton>
      <MicButton onClick={onVoice} />
      <span />
      <Typography variant="body2" sx={{ gridColumn: 2, fontWeight: 700, whiteSpace: "nowrap" }}>
        {TEXTS.tapToTalk}
      </Typography>
    </Box>
  );
}
