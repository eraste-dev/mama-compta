/** Appels à l'API ; toute réponse est validée avant usage. */
import {
  journalSchema,
  replySchema,
  transcriptionSchema,
  type Journal,
  type Outgoing,
  type Reply,
  type Transcription,
} from "../types/api";

async function readJson(response: Response): Promise<unknown> {
  if (!response.ok) throw new Error(`Réponse ${response.status}`);
  return response.json();
}

/** Envoie une phrase ; retourne la réponse à dire et ce qui est attendu (FR-006). */
export async function sendMessage(merchantId: string, { text, doubtful }: Outgoing): Promise<Reply> {
  const response = await fetch("/api/messages", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ merchantId, text, doubtful, messageId: crypto.randomUUID() }),
  });
  return replySchema.parse(await readJson(response));
}

/** Lit les écritures en vigueur et les résultats. */
export async function fetchJournal(merchantId: string): Promise<Journal> {
  return journalSchema.parse(await readJson(await fetch(`/api/merchants/${merchantId}/journal`)));
}

/** Transcrit un vocal ; texte vide si rien n'est audible (FR-002), `doubtful` si le doute est fort (FR-016). */
export async function transcribe(audio: Blob): Promise<Transcription> {
  const response = await fetch("/api/transcriptions", {
    method: "POST",
    headers: { "Content-Type": audio.type },
    body: audio,
  });
  return transcriptionSchema.parse(await readJson(response));
}
