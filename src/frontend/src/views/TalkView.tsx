/** La conversation de la commerçante (FR-003, FR-006, FR-007). */
import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import { useEffect, useRef, useState } from "react";
import { Answers } from "../components/Answers";
import { Bubble } from "../components/Bubble";
import { Composer } from "../components/Composer";
import { ProposalCard } from "../components/ProposalCard";
import { ScrollArea } from "../components/ScrollArea";
import { VoicePanel } from "../components/VoicePanel";
import { Welcome } from "../components/Welcome";
import { TEXTS } from "../constants/texts";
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
  useEffect(() => {
    // Accolades obligatoires : scrollIntoView retourne une promesse dans les navigateurs récents.
    if (lines.length) end.current?.scrollIntoView?.({ block: "end" });
  }, [lines, isListening]);

  return (
    <Box ref={view}
      sx={{ flex: 1, minHeight: 0, width: 1, maxWidth: 960, mx: "auto", display: "flex", flexDirection: "column", gap: 1.5,
        // Seul l'accueil prend toute la largeur ; la discussion et la saisie restent étroites.
        "& > :not([aria-live])": { width: 1, maxWidth: 600, mx: "auto" } }}>
      <ScrollArea aria-live="polite">
        {lines.length === 0 ? (
          <Welcome onStart={(phrase) => void send(phrase)} />
        ) : (
          <Box component="ul" sx={{ mt: "auto", width: 1, maxWidth: 600, mx: "auto", display: "flex", flexDirection: "column", gap: 1 }}>
            {lines.map((line) => (
              <Bubble key={line.id} line={line} />
            ))}
          </Box>
        )}
        <div ref={end} />
      </ScrollArea>
      {hasFailed && <Alert severity="error">{TEXTS.sendError}</Alert>}
      {isMute && !isListening && <Alert severity="info">{TEXTS.noVoice}</Alert>}
      {proposal && <ProposalCard key={lines.length} proposal={proposal} />}
      <Answers key={`answers-${lines.length}`} expects={expects} disabled={isSending} onAnswer={(text) => void send(text)} />
      {isListening ? (
        <VoicePanel onSend={ask} onClose={() => onListen(false)} onMute={() => setMute(true)} />
      ) : (
        <Composer disabled={isSending} onSend={send} onVoice={() => { setMute(false); onListen(true); }} />
      )}
    </Box>
  );
}
