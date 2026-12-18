/** Appels à l'API ; toute réponse est validée avant usage. */
import {
  journalSchema,
  reportSchema,
  replySchema,
  transcriptionSchema,
  type Journal,
  type Outgoing,
  type Reply,
  type Report,
  type ReportPeriod,
  type Transcription,
} from "../types/api";
import { forgetMerchantId } from "./identity";

/**
 * Un identifiant que le serveur ne connaît plus (base remise à zéro) ne servira plus jamais : on
 * l'oublie et on recharge pour en obtenir un nouveau (voir services/identity).
 */
function forgetIfUnknown(response: Response): void {
  if (response.status !== 404) return;
  forgetMerchantId();
  window.location.reload();
}

async function readJson(response: Response): Promise<unknown> {
  if (!response.ok) throw new Error(`Réponse ${response.status}`);
  return response.json();
}

/** Envoie une phrase, rangée dans la conversation `chatId` (FR-039) ; retourne la réponse à dire et ce qui est attendu (FR-006). */
export async function sendMessage(merchantId: string, { text, doubtful }: Outgoing, chatId: string): Promise<Reply> {
  const response = await fetch("/api/messages", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ merchantId, text, doubtful, chatId, messageId: crypto.randomUUID() }),
  });
  forgetIfUnknown(response);
  return replySchema.parse(await readJson(response));
}

/** Lit les écritures en vigueur et les résultats. */
export async function fetchJournal(merchantId: string): Promise<Journal> {
  const response = await fetch(`/api/merchants/${merchantId}/journal`);
  forgetIfUnknown(response);
  return journalSchema.parse(await readJson(response));
}

/** Lit le rapport d'activité de la période (FR-040). */
export async function fetchReport(merchantId: string, period: ReportPeriod): Promise<Report> {
  const response = await fetch(`/api/merchants/${merchantId}/report?period=${period}`);
  forgetIfUnknown(response);
  return reportSchema.parse(await readJson(response));
}

/** Adresse du fichier CSV de la période : un lien de téléchargement, le serveur ne garde rien (FR-022). */
export const exportCsvUrl = (merchantId: string, period: ReportPeriod): string =>
  `/api/merchants/${merchantId}/export.csv?period=${period}`;

/** Adresse du rapport PDF de la période, avec la mention « non audité » (FR-022). */
export const exportPdfUrl = (merchantId: string, period: ReportPeriod): string =>
  `/api/merchants/${merchantId}/export.pdf?period=${period}`;

/** Transcrit un vocal ; texte vide si rien n'est audible (FR-002), `doubtful` si le doute est fort (FR-016). */
export async function transcribe(audio: Blob): Promise<Transcription> {
  const response = await fetch("/api/transcriptions", {
    method: "POST",
    headers: { "Content-Type": audio.type },
    body: audio,
  });
  return transcriptionSchema.parse(await readJson(response));
}
