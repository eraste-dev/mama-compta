/** Devine le genre d'un modèle d'après son nom (FR-042) : une aide à la saisie, corrigeable ensuite. */
import type { ModelKind } from "../../types/admin";

/** Vecteurs si le nom parle d'« embed », voix si « whisper », « stt » ou « transcribe », dialogue sinon. */
export function guessKind(name: string): ModelKind {
  const lower = name.toLowerCase();
  if (/embed/.test(lower)) return "embedding";
  if (/whisper|stt|transcri/.test(lower)) return "speech";
  return "text";
}
