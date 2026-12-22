/** Enchaînements réutilisables : proposer une opération, la confirmer, vérifier le journal. */
import { digitsOf } from "./amounts.ts";
import type { Context } from "./context.ts";
import type { Intent, JournalEntry, Turn } from "../types.ts";

type Kind = JournalEntry["kind"];

/** Ce qu'on attend d'une opération dite. */
export interface Expected {
  kinds: readonly Kind[];
  amount: number;
}

/** La réponse relit-elle ce montant ? (« 75 000 francs » contient 75000 une fois les espaces ôtés.) */
export const rereads = (turn: Turn, amount: number): boolean => digitsOf(turn.reply).includes(String(amount));

/**
 * Dit une opération et vérifie qu'on demande confirmation sans rien écrire avant le « oui » (FR-006, FR-007).
 * Retourne l'échange de relecture, ou null si aucune confirmation n'a été demandée.
 */
export async function propose(ctx: Context, intent: Intent, expected: Expected, product?: string): Promise<Turn | null> {
  // Parfois on bavarde avant d'en venir au fait.
  await ctx.noise(0.3);
  const before = (await ctx.chat.journal()).length;
  let turn = await ctx.say(intent, { amount: expected.amount, product });
  ctx.check((await ctx.chat.journal()).length === before, "écriture au journal avant toute confirmation (FR-007)", "bug", turn);
  if (turn.expects === "scale") {
    ctx.check(false, "demande « mille ou francs ? » alors que le montant était clair", "warn", turn);
    turn = await ctx.press("Francs");
  }
  // « 75 000 francs en tout, ou chacun ? » est voulu (FR-005) : la commerçante répond par écrit, il n'y a pas de bouton.
  for (let tries = 0; tries < 2 && turn.expects === "" && /chacun/i.test(turn.reply); tries++) {
    turn = await ctx.sayExactly("en tout");
  }
  if (turn.expects !== "yes_no") {
    ctx.check(false, "aucune demande de confirmation : l'opération n'est ni relue ni proposée", "bug", turn);
    return null;
  }
  ctx.check(rereads(turn, expected.amount), `la relecture ne redit pas le montant ${expected.amount}`, "bug", turn);
  return turn;
}

/** Confirme une opération proposée et vérifie qu'une seule ligne juste est écrite. */
export async function confirm(ctx: Context, expected: Expected, extra?: (entry: JournalEntry) => void): Promise<JournalEntry | null> {
  const before = (await ctx.chat.journal()).length;
  const turn = await ctx.answer(true);
  const entries = await ctx.chat.journal();
  ctx.check(entries.length === before + 1, `après « oui », ${entries.length - before} ligne(s) écrite(s) au lieu d'une`, "bug", turn);
  const entry = entries[entries.length - 1];
  if (!entry || entries.length === before) return null;
  ctx.check(expected.kinds.includes(entry.kind), `type écrit « ${entry.kind} », attendu ${expected.kinds.join(" ou ")}`, "bug", turn);
  ctx.check(entry.amount === expected.amount, `montant écrit ${entry.amount}, attendu ${expected.amount}`, "bug", turn);
  extra?.(entry);
  return entry;
}
