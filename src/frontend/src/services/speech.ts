/**
 * Voix de démonstration par le navigateur (FR-010), en attendant le vrai TTS.
 * Seules les voix installées sur le poste servent : aucun texte ne part en ligne.
 */
import { plainText } from "./richText";

let voices: SpeechSynthesisVoice[] = [];

/** « L'assistant parle » : suivi pour que l'avatar bouge la bouche seulement quand la voix sort. */
const listeners = new Set<(isSpeaking: boolean) => void>();
let isSpeaking = false;
const setSpeaking = (value: boolean) => {
  isSpeaking = value;
  listeners.forEach((listener) => listener(value));
};
export const getSpeaking = (): boolean => isSpeaking;
export const subscribeSpeaking = (listener: (isSpeaking: boolean) => void): (() => void) => {
  listeners.add(listener);
  return () => void listeners.delete(listener);
};

const refresh = () => {
  voices = window.speechSynthesis?.getVoices() ?? [];
};

/**
 * À appeler au démarrage. Chrome et Edge chargent leurs voix en différé : le premier appel
 * à getVoices() rend une liste vide, et seul « voiceschanged » annonce la fin du chargement.
 * Sans cette préparation, la première réponse resterait muette à tort.
 */
export function prepareVoices(): void {
  refresh();
  window.speechSynthesis?.addEventListener?.("voiceschanged", refresh);
}

/** Retourne false si le poste n'a pas de voix française locale. */
export function speak(text: string): boolean {
  if (voices.length === 0) refresh();
  const voice = voices.find((v) => v.localService && v.lang.startsWith("fr"));
  if (!voice) return false;
  const utterance = new SpeechSynthesisUtterance(plainText(text));
  utterance.voice = voice;
  utterance.rate = 0.9;
  utterance.onstart = () => setSpeaking(true);
  utterance.onend = () => setSpeaking(false);
  utterance.onerror = () => setSpeaking(false);
  window.speechSynthesis.cancel();
  window.speechSynthesis.speak(utterance);
  return true;
}
