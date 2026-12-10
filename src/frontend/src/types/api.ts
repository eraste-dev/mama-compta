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
});

export const replySchema = z.object({
  reply: z.string(),
  expects: z.enum(["", "yes_no", "scale"]),
  proposal: z.object({ kind, amount: z.number().int() }).nullable(),
});
export const transcriptionSchema = z.object({ text: z.string() });
export const journalSchema = z.object({
  entries: z.array(entry),
  day: result,
  week: result,
  month: result,
});

export type EntryKind = z.infer<typeof kind>;
export type Reply = z.infer<typeof replySchema>;
export type Expects = Reply["expects"];
export type Entry = z.infer<typeof entry>;
export type Journal = z.infer<typeof journalSchema>;

/** Une bulle de la discussion. */
export interface Line {
  id: string;
  author: "merchant" | "assistant";
  text: string;
}
