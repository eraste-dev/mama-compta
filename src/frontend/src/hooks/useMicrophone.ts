/**
 * Micro d'un vocal (FR-001) : niveau sonore pour l'onde et enregistrement en mémoire.
 * Rien n'est envoyé sans l'appui sur « envoyer », et le micro est coupé dès que
 * l'écran est quitté.
 */
import { useEffect, useRef, useState } from "react";
import { createRecording } from "../services/recording";
import type { MicStatus, Recording } from "../types/ui";

/** Écoute le volume du flux ; retourne la fonction qui libère l'analyse. */
function meter(stream: MediaStream, read: { current: () => number }) {
  if (!window.AudioContext) return () => {};
  const context = new AudioContext();
  const analyser = context.createAnalyser();
  context.createMediaStreamSource(stream).connect(analyser);
  const samples = new Uint8Array(analyser.fftSize);
  read.current = () => {
    analyser.getByteTimeDomainData(samples);
    return Math.max(...samples.map((value) => Math.abs(value - 128))) / 128;
  };
  return () => void context.close();
}

export function useMicrophone() {
  const [status, setStatus] = useState<MicStatus>("pending");
  const level = useRef<() => number>(() => 0);
  const recording = useRef<Recording | null>(null);
  const opened = useRef<MediaStream | null>(null);
  /** Repart sur le même flux : l'autorisation du micro n'est pas redemandée. */
  const restart = () => {
    if (opened.current) recording.current = createRecording(opened.current);
  };

  useEffect(() => {
    let isClosed = false;
    let release = () => {};
    async function open() {
      const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
      const stopMeter = meter(stream, level);
      release = () => {
        stream.getTracks().forEach((track) => track.stop());
        stopMeter();
      };
      // L'autorisation a pu arriver après la fermeture de l'écran.
      if (isClosed) return release();
      opened.current = stream;
      recording.current = createRecording(stream);
      setStatus("listening");
    }
    open().catch((error: unknown) => {
      console.warn("Micro indisponible", error);
      setStatus("unavailable");
    });
    return () => {
      isClosed = true;
      release();
    };
  }, []);

  return { status, level, recording, restart };
}
