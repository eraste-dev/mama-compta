/** La conversation de la commerçante (FR-003, FR-006, FR-007). */
import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import { useEffect, useRef, useState } from "react";
import { Answers } from "../components/Answers";
import { Bubble } from "../components/Bubble";
import { TypingBubble } from "../components/TypingBubble";
import { Composer } from "../components/Composer";
import { ProposalCard } from "../components/ProposalCard";
import { ScrollArea } from "../components/ScrollArea";
import { VoicePanel } from "../components/VoicePanel";
import { Welcome } from "../components/Welcome";
import { useSpeaking } from "../hooks/useSpeaking";
import type { AvatarState } from "../types/ui";
import { TEXTS } from "../constants/texts";
import { speak } from "../services/speech";
import type { Conversation } from "../hooks/useConversation";
import { useReveal } from "../hooks/useReveal";

interface Props {
  conversation: Conversation;
  active: boolean;
  isListening: boolean;
  onListen: (isListening: boolean) => void;
}

export function TalkView({ conversation, active, isListening, onListen }: Props) {
  const view = useRef<HTMLDivElement>(null);
  useReveal(view, { active, delay: 0.15 });
  const { lines, expects, proposal, isSending, hasFailed, send, ask } = conversation;
  const end = useRef<HTMLDivElement>(null);
  const [isMute, setMute] = useState(false);
  // Le volume du micro est lu par l'écoute et par l'avatar de l'accueil : une seule lecture partagée.
  const level = useRef<() => number>(() => 0);
  const isSpeaking = useSpeaking();
  const avatarState: AvatarState = isListening ? "listening" : isSending ? "thinking" : isSpeaking ? "speaking" : "idle";
  useEffect(() => {
    // Accolades obligatoires : scrollIntoView retourne une promesse dans les navigateurs récents.
    if (lines.length || isSending) end.current?.scrollIntoView?.({ block: "end" });
  }, [lines, isListening, isSending]);

  /** Relit la dernière réponse, ou la question de l'accueil ; une voix absente se dit par écrit. */
  const speakLast = () => {
    const reply = [...lines].reverse().find((line) => line.author === "assistant");
    setMute(!speak(reply ? reply.text : `${TEXTS.askLead} ${TEXTS.askAccent}`));
  };
  const startVoice = () => {
    setMute(false);
    onListen(true);
  };

  return (
    <Box ref={view}
      sx={{ flex: 1, minHeight: 0, width: 1, display: "flex", flexDirection: "column", gap: 1.5,
        // La zone défilante prend toute la largeur ; alertes et saisie restent dans une colonne étroite.
        "& > :not([aria-live])": { width: "calc(100% - 32px)", maxWidth: 600, mx: "auto" } }}>
      <ScrollArea aria-live="polite">
        {lines.length === 0 && !isSending ? (
          <Welcome state={avatarState} level={level} />
        ) : (
          <Box component="ul" sx={{ mt: "auto", width: "calc(100% - 32px)", maxWidth: 600, mx: "auto", pb: 1, display: "flex", flexDirection: "column", gap: 0.5 }}>
            {lines.map((line, index) => (
              <Bubble key={line.id} line={line} isFirstOfRun={lines[index - 1]?.author !== line.author} />
            ))}
            {isSending && <TypingBubble />}
          </Box>
        )}
        <div ref={end} />
      </ScrollArea>
      {hasFailed && <Alert severity="error">{TEXTS.sendError}</Alert>}
      {isMute && !isListening && <Alert severity="info">{TEXTS.noVoice}</Alert>}
      {proposal && <ProposalCard key={lines.length} proposal={proposal} />}
      <Answers key={`answers-${lines.length}`} expects={expects} disabled={isSending} onAnswer={(text) => void send(text)} />
      {isListening ? (
        <VoicePanel onSend={ask} onClose={() => onListen(false)} onMute={() => setMute(true)} level={level}
          showWave={lines.length > 0} />
      ) : (
        <Composer disabled={isSending} onSend={send} onVoice={startVoice} onSpeak={speakLast} />
      )}
    </Box>
  );
}
