/** Appels à l'API ; toute réponse est validée avant usage. */
import { journalSchema, replySchema, transcriptionSchema, type Journal, type Reply } from "../types/api";

async function readJson(response: Response): Promise<unknown> {
  if (!response.ok) throw new Error(`Réponse ${response.status}`);
  return response.json();
}

/** Envoie une phrase ; retourne la réponse à dire et ce qui est attendu (FR-006). */
export async function sendMessage(merchantId: string, text: string): Promise<Reply> {
  const response = await fetch("/api/messages", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ merchantId, text, messageId: crypto.randomUUID() }),
  });
  return replySchema.parse(await readJson(response));
}

/** Lit les écritures en vigueur et les résultats. */
export async function fetchJournal(merchantId: string): Promise<Journal> {
  return journalSchema.parse(await readJson(await fetch(`/api/merchants/${merchantId}/journal`)));
}

/** Transcrit un vocal ; chaîne vide si rien n'est audible (FR-002). */
export async function transcribe(audio: Blob): Promise<string> {
  const response = await fetch("/api/transcriptions", {
    method: "POST",
    headers: { "Content-Type": audio.type },
    body: audio,
  });
  return transcriptionSchema.parse(await readJson(response)).text;
}
