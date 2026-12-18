/** Contrats de l'API (../openapi.yaml) : un schéma, un type dérivé. */
import { z } from "zod";

const kind = z.enum(["sale", "purchase", "business_expense", "personal_expense", "savings"]);
const result = z.object({ net: z.number().int(), hasData: z.boolean() });
const entry = z.object({
  id: z.string(),
  kind,
  amount: z.number().int(),
  label: z.string(),
  recordedAt: z.string(),
  // Défauts tolérants : une API plus ancienne ne casse pas l'écran (FR-033, FR-034).
  occurredOn: z.string().default(""),
  estimated: z.boolean().default(false),
  pending: z.boolean().default(false),
  counterparty: z.string().default(""),
  left: z.number().int().default(0),
});

export const replySchema = z.object({
  reply: z.string(),
  expects: z.enum(["", "yes_no", "scale"]),
  proposal: z.object({ kind, amount: z.number().int() }).nullable(),
});
/** `doubtful` : la transcription doute d'elle-même ; la conversation décide de la revue (FR-016). */
export const transcriptionSchema = z.object({ text: z.string(), doubtful: z.boolean().default(false) });
export const journalSchema = z.object({
  entries: z.array(entry),
  day: result,
  week: result,
  month: result,
  toCollect: z.number().int().default(0),
  toPay: z.number().int().default(0),
});

/** Le rapport d'activité d'une période : chiffres, détail par produit, au plus trois observations (FR-040, FR-041). */
export const reportSchema = z.object({
  period: z.enum(["month", "week"]),
  hasData: z.boolean(),
  sales: z.number().int(),
  purchases: z.number().int(),
  expenses: z.number().int(),
  result: z.number().int(),
  products: z.array(
    z.object({ label: z.string(), sales: z.number().int(), purchases: z.number().int(), margin: z.number().int(), marginKnown: z.boolean() }),
  ),
  observations: z.array(z.string()),
});
export type Report = z.infer<typeof reportSchema>;
export type ReportPeriod = Report["period"];

export type EntryKind = z.infer<typeof kind>;
export type Reply = z.infer<typeof replySchema>;
export type Transcription = z.infer<typeof transcriptionSchema>;

/** Une phrase à envoyer ; `doubtful` vient d'un vocal mal transcrit (FR-016). */
export interface Outgoing {
  text: string;
  doubtful: boolean;
}
export type Expects = Reply["expects"];
export type Entry = z.infer<typeof entry>;
export type Journal = z.infer<typeof journalSchema>;

/** Une conversation de la liste (FR-039). */
export const chatsSchema = z.object({
  chats: z.array(z.object({ id: z.string(), title: z.string(), pinned: z.boolean(), updatedAt: z.string() })),
});
/** Les échanges d'une conversation, dans l'ordre. */
export const chatLinesSchema = z.object({
  lines: z.array(z.object({ author: z.enum(["merchant", "assistant"]), text: z.string() })),
});
export type ChatSummary = z.infer<typeof chatsSchema>["chats"][number];

/** Une bulle de la discussion. */
export interface Line {
  id: string;
  author: "merchant" | "assistant";
  text: string;
  /** Heure d'envoi (ms) ; absente pour une discussion rouvrie depuis l'historique. */
  at?: number;
  /** Vrai tant que le serveur n'a pas répondu : le message est déjà à l'écran (comme sur WhatsApp). */
  pending?: boolean;
}

/** Réponse de POST /api/merchants : l'identifiant aléatoire délivré sans compte (ADR-006). */
export const merchantSchema = z.object({ merchantId: z.string().regex(/^[a-z0-9-]{1,32}$/) });
