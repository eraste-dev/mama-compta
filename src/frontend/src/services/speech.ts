/**
 * Voix de démonstration par le navigateur (FR-010), en attendant le vrai TTS.
 * Seules les voix installées sur le poste servent : aucun texte ne part en ligne.
 */
let voices: SpeechSynthesisVoice[] = [];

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
  const utterance = new SpeechSynthesisUtterance(text);
  utterance.voice = voice;
  utterance.rate = 0.9;
  window.speechSynthesis.cancel();
  window.speechSynthesis.speak(utterance);
  return true;
}
