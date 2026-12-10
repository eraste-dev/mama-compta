/** Gros bouton d'envoi au halo respirant, entouré de la pause et de la fermeture. */
import CloseRounded from "@mui/icons-material/CloseRounded";
import MicRounded from "@mui/icons-material/MicRounded";
import SendRounded from "@mui/icons-material/SendRounded";
import PauseRounded from "@mui/icons-material/PauseRounded";
import PlayArrowRounded from "@mui/icons-material/PlayArrowRounded";
import Box from "@mui/material/Box";
import ButtonBase from "@mui/material/ButtonBase";
import { useRef } from "react";
import { TEXTS } from "../constants/texts";
import { useBreathing } from "../hooks/useLoop";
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
  const halo = useRef<HTMLSpanElement>(null);
  useBreathing(halo);

  return (
    <Box sx={{ width: 1, maxWidth: 360, display: "flex", justifyContent: "space-between", alignItems: "center" }}>
      <RoundButton label={isPaused ? TEXTS.resume : TEXTS.pause} onClick={onPause}>
        {isPaused ? <PlayArrowRounded /> : <PauseRounded />}
      </RoundButton>
      <Box sx={{ position: "relative", display: "grid", placeItems: "center", width: 96, height: 96 }}>
        <Box component="span" ref={halo} aria-hidden sx={{ position: "absolute", inset: 0, borderRadius: "50%",
          background: "radial-gradient(circle, rgba(255,120,95,.75) 30%, transparent 72%)" }} />
        <ButtonBase aria-label={canRetry ? TEXTS.voiceRetry : TEXTS.voiceSend} disabled={!canSend && !canRetry}
          onClick={canRetry ? onRetry : onSend}
          sx={{ position: "relative", width: 72, height: 72, borderRadius: "50%", bgcolor: "primary.main",
            color: "primary.contrastText", "&.Mui-disabled": { opacity: 0.5 },
            "&.Mui-focusVisible": { outline: "3px solid", outlineColor: "text.primary" } }}>
          {canRetry ? <MicRounded fontSize="large" /> : <SendRounded fontSize="large" />}
        </ButtonBase>
      </Box>
      <RoundButton label={TEXTS.close} onClick={onClose}>
        <CloseRounded />
      </RoundButton>
    </Box>
  );
}
