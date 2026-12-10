/**
 * Voix de démonstration par le navigateur (FR-010), en attendant le vrai TTS.
 * Seules les voix installées sur le poste servent : aucun texte ne part en ligne.
 * Retourne false si le poste n'a pas de voix française locale.
 */
export function speak(text: string): boolean {
  const voice = window.speechSynthesis
    ?.getVoices()
    .find((v) => v.localService && v.lang.startsWith("fr"));
  if (!voice) return false;
  const utterance = new SpeechSynthesisUtterance(text);
  utterance.voice = voice;
  utterance.rate = 0.9;
  window.speechSynthesis.cancel();
  window.speechSynthesis.speak(utterance);
  return true;
}
