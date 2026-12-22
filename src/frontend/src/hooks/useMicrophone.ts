/**
 * Micro d'un vocal (FR-001) : niveau sonore pour l'onde et enregistrement en mémoire.
 * L'enregistrement est confié à react-media-recorder (qui apporte aussi un enregistreur de
 * secours pour les navigateurs sans MediaRecorder). Rien n'est envoyé sans l'appui sur
 * « envoyer », et le micro est coupé dès que l'écran est quitté.
 * Pattern : Adapter (la bibliothèque est cachée derrière `Recording`).
 */
import { useEffect, useRef } from "react";
import { useReactMediaRecorder } from "react-media-recorder";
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
  return () => {
    read.current = () => 0;
    void context.close();
  };
}

/** L'API n'accepte que le type sans « ;codecs=… » (« audio/webm », pas « audio/webm;codecs=opus »). */
const withPlainType = (blob: Blob): Blob => new Blob([blob], { type: blob.type.split(";")[0] });

const LISTENING = new Set(["recording", "paused", "stopping", "stopped"]);

/**
 * @param shared lecture du volume à remplir, si un autre écran doit la voir aussi.
 * @returns `status` pour l'écran, `level` (volume de 0 à 1), `recording` (l'enregistrement en cours,
 * ou null une fois envoyé) et `restart` pour repartir après un vocal raté.
 */
export function useMicrophone(shared?: { current: () => number }) {
  const own = useRef<() => number>(() => 0);
  // Le volume peut être lu hors de l'écran d'écoute (l'avatar de l'accueil) : on partage la même lecture.
  const level = shared ?? own;
  const recording = useRef<Recording | null>(null);
  const isClosed = useRef(false);
  const hasStarted = useRef(false);
  const waiting = useRef<((blob: Blob) => void) | null>(null);
  const recorder = useReactMediaRecorder({
    audio: true,
    // Sans cela, la bibliothèque étiquette tout « audio/wav » alors que le son est du webm ou du mp4.
    blobPropertyBag: {},
    onStop: (_url, blob) => {
      waiting.current?.(withPlainType(blob));
      waiting.current = null;
    },
    // L'autorisation a pu arriver après la fermeture de l'écran : on coupe tout de suite.
    onStart: () => {
      if (isClosed.current) recorderRef.current.stopRecording();
    },
  });
  // Les fonctions de la bibliothèque changent à chaque rendu : on garde toujours les dernières.
  const recorderRef = useRef(recorder);
  recorderRef.current = recorder;

  const makeRecording = (): Recording => ({
    setPaused: (isPaused) => (isPaused ? recorderRef.current.pauseRecording() : recorderRef.current.resumeRecording()),
    finish: () =>
      new Promise((resolve) => {
        waiting.current = resolve;
        recorderRef.current.stopRecording();
      }),
  });

  /** Repart avec un nouvel enregistrement ; le navigateur ne redemande pas l'autorisation. */
  const restart = () => {
    recording.current = makeRecording();
    void recorderRef.current.startRecording();
  };

  useEffect(() => {
    isClosed.current = false;
    recording.current = makeRecording();
    // Le mode strict de React monte l'écran deux fois : un seul démarrage, sinon deux enregistreurs se mêlent.
    if (!hasStarted.current) {
      hasStarted.current = true;
      void recorderRef.current.startRecording();
    }
    return () => {
      isClosed.current = true;
      // La bibliothèque ne libère pas toujours le micro à la fermeture : on arrête les pistes soi-même.
      recorderRef.current.stopRecording();
      recorderRef.current.previewAudioStream?.getTracks().forEach((track) => track.stop());
      recording.current = null;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- à la seule ouverture de l'écran
  }, []);

  const trackId = recorder.previewAudioStream?.getAudioTracks()[0]?.id;
  useEffect(() => {
    const stream = recorderRef.current.previewAudioStream;
    return stream ? meter(stream, level) : undefined;
  }, [trackId]);

  const status: MicStatus = recorder.error
    ? "unavailable"
    : LISTENING.has(recorder.status) ? "listening" : "pending";
  return { status, level, recording, restart };
}
