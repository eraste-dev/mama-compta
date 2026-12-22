/**
 * Faux `react-media-recorder` pour les tests : jsdom n'a ni micro ni MediaRecorder.
 * Il suit le même contrat (état, démarrage, arrêt qui rend le son) et compte les pistes coupées.
 */
import { useRef, useState } from "react";
import { vi } from "vitest";

export const fakeMic = { trackStop: vi.fn(), started: vi.fn(), blobType: "audio/webm;codecs=opus" };

type Status = "idle" | "recording" | "paused" | "stopped";
interface Options { onStop?: (url: string, blob: Blob) => void; onStart?: () => void }

export function useReactMediaRecorder({ onStop, onStart }: Options) {
  const [status, setStatus] = useState<Status>("idle");
  const track = useRef({ id: "piste-1", stop: () => fakeMic.trackStop() });
  const hasStream = useRef(false);
  return {
    error: "",
    status,
    previewAudioStream: hasStream.current
      ? { getAudioTracks: () => [track.current], getTracks: () => [track.current] }
      : null,
    startRecording: async () => {
      hasStream.current = true;
      fakeMic.started();
      setStatus("recording");
      onStart?.();
    },
    pauseRecording: () => setStatus("paused"),
    resumeRecording: () => setStatus("recording"),
    stopRecording: () => {
      if (!hasStream.current) return;
      hasStream.current = false;
      track.current.stop();
      setStatus("stopped");
      onStop?.("blob:x", new Blob(["son"], { type: fakeMic.blobType }));
    },
  };
}
