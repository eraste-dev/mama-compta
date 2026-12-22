/**
 * Envoi d'un vocal : transcription, message ordinaire, puis réponse dite à voix
 * haute (FR-001, FR-002, FR-010). La confirmation reste celle du texte (FR-007).
 */
import { useState, type RefObject } from "react";
import { transcribe } from "../services/api";
import { speak } from "../services/speech";
import type { Reply } from "../types/api";
import type { Recording, VoiceStep } from "../types/ui";

interface Wiring {
  recording: RefObject<Recording | null>;
  send: (text: string, doubtful: boolean) => Promise<Reply | null>;
  onDone: () => void;
  /** Repart sur le même micro après un vocal raté. */
  restart: () => void;
  /** Appelé quand la réponse n'a pas pu être dite à voix haute. */
  onMute: () => void;
}

export function useVoiceMessage({ recording, send, onDone, restart, onMute }: Wiring) {
  const [step, setStep] = useState<VoiceStep>("recording");

  async function deliver(current: Recording) {
    const heard = await transcribe(await current.finish());
    if (!heard.text) return setStep("nothingHeard");
    const reply = await send(heard.text, heard.doubtful);
    if (reply && !speak(reply.reply)) onMute();
    onDone();
  }

  const submit = () => {
    const current = recording.current;
    if (!current) return;
    recording.current = null;
    setStep("sending");
    deliver(current).catch((error: unknown) => {
      console.error(error);
      setStep("failed");
    });
  };

  const retry = () => {
    restart();
    setStep("recording");
  };

  return { step, submit, retry };
}
