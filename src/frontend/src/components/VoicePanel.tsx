/** Écoute (FR-001) affichée sous la discussion, pour ne pas perdre le fil. */
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { useRef, useState } from "react";
import { TEXTS } from "../constants/texts";
import { useElapsed } from "../hooks/useElapsed";
import { useMicrophone } from "../hooks/useMicrophone";
import { useReveal } from "../hooks/useReveal";
import { useVoiceMessage } from "../hooks/useVoiceMessage";
import type { Reply } from "../types/api";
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

const messages = {
  recording: TEXTS.voiceHint,
  sending: TEXTS.voiceSending,
  nothingHeard: TEXTS.voiceNothing,
  failed: TEXTS.voiceFailed,
};

interface Props {
  onSend: (text: string, doubtful: boolean) => Promise<Reply | null>;
  onClose: () => void;
  onMute: () => void;
}

export function VoicePanel({ onSend, onClose, onMute }: Props) {
  const view = useRef<HTMLDivElement>(null);
  const [isPaused, setPaused] = useState(false);
  const { status, level, recording, restart } = useMicrophone();
  const { step, submit, retry } = useVoiceMessage({ recording, send: onSend, onDone: onClose, restart, onMute });
  const canRetry = step === "nothingHeard" || step === "failed";
  const isRecording = status === "listening" && step === "recording";
  const time = useElapsed(isRecording && !isPaused);
  const togglePause = () => {
    recording.current?.setPaused(!isPaused);
    setPaused(!isPaused);
  };
  useReveal(view);

  return (
    <Box ref={view} onKeyDown={(event) => event.key === "Escape" && onClose()}>
      <Box data-reveal sx={panel}>
        <Typography component="h2" sx={{ fontWeight: 700 }}>{TEXTS.voiceInvite}</Typography>
        <Typography role="status" variant="body2" color="text.secondary">
          {status === "unavailable" ? TEXTS.voiceNoMic : messages[step]}
        </Typography>
        <Waveform level={level} isPaused={isPaused} />
        <Typography sx={{ fontSize: "1.5rem", fontWeight: 700, fontVariantNumeric: "tabular-nums" }}>
          {time}
        </Typography>
        <VoiceControls isPaused={isPaused} canSend={isRecording} canRetry={canRetry} onSend={submit} onRetry={retry}
          onPause={togglePause} onClose={onClose} />
      </Box>
    </Box>
  );
}
