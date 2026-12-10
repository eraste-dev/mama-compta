/**
 * Écoute (FR-001) affichée sous la discussion, pour ne pas perdre le fil.
 * La compréhension de la voix n'est pas encore branchée, et c'est dit.
 */
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { useRef, useState } from "react";
import { TEXTS } from "../constants/texts";
import { useElapsed } from "../hooks/useElapsed";
import { useMicrophone } from "../hooks/useMicrophone";
import { useReveal } from "../hooks/useReveal";
import { VoiceControls } from "./VoiceControls";
import { Waveform } from "./Waveform";

const panel = {
  width: 1,
  px: 2.5,
  py: 2,
  mb: { xs: 2, md: 3 },
  borderRadius: "28px",
  bgcolor: "background.paper",
  boxShadow: "0 -8px 40px rgba(34,26,24,.12)",
  display: "flex",
  flexDirection: "column",
  alignItems: "center",
  textAlign: "center",
};

export function VoicePanel({ onClose }: { onClose: () => void }) {
  const view = useRef<HTMLDivElement>(null);
  const [isPaused, setPaused] = useState(false);
  const { status, level } = useMicrophone();
  const time = useElapsed(status === "listening" && !isPaused);
  useReveal(view);

  return (
    <Box ref={view} onKeyDown={(event) => event.key === "Escape" && onClose()}>
      <Box data-reveal sx={panel}>
        <Typography component="h2" sx={{ fontWeight: 700 }}>{TEXTS.voiceInvite}</Typography>
        <Typography role="status" variant="body2" color="text.secondary">
          {status === "unavailable" ? TEXTS.voiceNoMic : TEXTS.voiceSoon}
        </Typography>
        <Waveform level={level} isPaused={isPaused} />
        <Typography sx={{ fontSize: "1.5rem", fontWeight: 700, fontVariantNumeric: "tabular-nums" }}>
          {time}
        </Typography>
        <VoiceControls isPaused={isPaused} onPause={() => setPaused(!isPaused)} onClose={onClose} />
      </Box>
    </Box>
  );
}
