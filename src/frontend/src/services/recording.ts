/** Enregistrement d'un vocal en mémoire (adaptateur de MediaRecorder, FR-001). */
import type { Recording } from "../types/ui";

export function createRecording(stream: MediaStream): Recording | null {
  if (!window.MediaRecorder) return null;
  const recorder = new MediaRecorder(stream);
  const parts: Blob[] = [];
  recorder.ondataavailable = (event) => parts.push(event.data);
  recorder.start();
  return {
    setPaused: (isPaused) => (isPaused ? recorder.pause() : recorder.resume()),
    finish: () =>
      new Promise((resolve) => {
        // Le type sans « ;codecs=… » est celui que l'API accepte.
        recorder.onstop = () => resolve(new Blob(parts, { type: recorder.mimeType.split(";")[0] }));
        recorder.stop();
      }),
  };
}
