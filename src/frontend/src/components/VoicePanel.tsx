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
import { VoiceBars } from "./VoiceBars";

/** Aucun cadre : l'orbe, une ligne d'état, le temps et trois ronds, posés sur le fond. */
const panel = {
  width: 1,
  mb: { xs: 2, md: 3 },
  display: "flex",
  flexDirection: "column",
  alignItems: "center",
  gap: 0.5,
  textAlign: "center",
};

const messages = {
  recording: TEXTS.voiceInvite,
  sending: TEXTS.voiceSending,
  nothingHeard: TEXTS.voiceNothing,
  failed: TEXTS.voiceFailed,
};

interface Props {
  onSend: (text: string, doubtful: boolean) => Promise<Reply | null>;
  onClose: () => void;
  onMute: () => void;
  /** Volume du micro, partagé avec l'avatar de l'accueil. */
  level: { current: () => number };
  /** Faux sur l'accueil : l'avatar y remplace l'onde. */
  showWave: boolean;
}

export function VoicePanel({ onSend, onClose, onMute, level, showWave }: Props) {
  const view = useRef<HTMLDivElement>(null);
  const [isPaused, setPaused] = useState(false);
  const { status, recording, restart } = useMicrophone(level);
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
        <Typography role="status" sx={{ fontWeight: 700 }}>
          {status === "unavailable" ? TEXTS.voiceNoMic : messages[step]}
        </Typography>
        {showWave ? <Box sx={{ my: 2, width: 1 }}><VoiceBars level={level} isPaused={isPaused} /></Box> : <Box sx={{ height: 16 }} />}
        <Typography color="text.secondary" sx={{ mb: 1.5, fontVariantNumeric: "tabular-nums" }}>
          {time}
        </Typography>
        <VoiceControls isPaused={isPaused} canSend={isRecording} canRetry={canRetry} onSend={submit} onRetry={retry}
          onPause={togglePause} onClose={onClose} />
      </Box>
    </Box>
  );
}
