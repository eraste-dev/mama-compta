/** Trois ronds : pause, envoi (le grand, en couleur primaire) et fermeture. */
import CloseRounded from "@mui/icons-material/CloseRounded";
import MicRounded from "@mui/icons-material/MicRounded";
import PauseRounded from "@mui/icons-material/PauseRounded";
import PlayArrowRounded from "@mui/icons-material/PlayArrowRounded";
import SendRounded from "@mui/icons-material/SendRounded";
import Box from "@mui/material/Box";
import ButtonBase from "@mui/material/ButtonBase";
import { TEXTS } from "../constants/texts";
import { RoundButton } from "./RoundButton";

interface Props {
  isPaused: boolean;
  canSend: boolean;
  /** Vrai après un vocal raté : le grand bouton relance l'écoute. */
  canRetry: boolean;
  onSend: () => void;
  onRetry: () => void;
  onPause: () => void;
  onClose: () => void;
}

export function VoiceControls({ isPaused, canSend, canRetry, onSend, onRetry, onPause, onClose }: Props) {
  return (
    <Box sx={{ width: 1, maxWidth: 360, display: "flex", justifyContent: "space-between", alignItems: "center" }}>
      <RoundButton label={isPaused ? TEXTS.resume : TEXTS.pause} onClick={onPause}>
        {isPaused ? <PlayArrowRounded /> : <PauseRounded />}
      </RoundButton>
      <ButtonBase aria-label={canRetry ? TEXTS.voiceRetry : TEXTS.voiceSend} disabled={!canSend && !canRetry}
        onClick={canRetry ? onRetry : onSend}
        sx={{ width: 88, height: 88, borderRadius: "50%", bgcolor: "primary.main", color: "primary.contrastText",
          boxShadow: "0 10px 24px -10px rgba(196,67,43,.6)", transition: "transform .2s",
          "&:active": { transform: "scale(.94)" }, "&.Mui-disabled": { opacity: 0.4 },
          "&.Mui-focusVisible": { outline: "3px solid var(--palette-text-primary)", outlineOffset: 3 } }}>
        {canRetry ? <MicRounded fontSize="large" /> : <SendRounded fontSize="large" />}
      </ButtonBase>
      <RoundButton label={TEXTS.close} onClick={onClose}>
        <CloseRounded />
      </RoundButton>
    </Box>
  );
}
