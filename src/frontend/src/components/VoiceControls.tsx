/** Gros micro au halo respirant, entouré de la pause et de la fermeture. */
import CloseRounded from "@mui/icons-material/CloseRounded";
import MicRounded from "@mui/icons-material/MicRounded";
import PauseRounded from "@mui/icons-material/PauseRounded";
import PlayArrowRounded from "@mui/icons-material/PlayArrowRounded";
import Box from "@mui/material/Box";
import { useRef } from "react";
import { TEXTS } from "../constants/texts";
import { useBreathing } from "../hooks/useLoop";
import { RoundButton } from "./RoundButton";

interface Props {
  isPaused: boolean;
  onPause: () => void;
  onClose: () => void;
}

export function VoiceControls({ isPaused, onPause, onClose }: Props) {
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
        <Box aria-hidden sx={{ position: "relative", width: 64, height: 64, borderRadius: "50%", display: "grid",
          placeItems: "center", bgcolor: "primary.main", color: "primary.contrastText" }}>
          <MicRounded fontSize="large" />
        </Box>
      </Box>
      <RoundButton label={TEXTS.close} onClick={onClose}>
        <CloseRounded />
      </RoundButton>
    </Box>
  );
}
