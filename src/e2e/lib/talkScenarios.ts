/**
 * Parcours où les gens ne vont pas droit au but : bavardage, questions, hésitations, interruptions
 * au milieu d'une confirmation, journée mêlée. Principe commun : un propos sans demande n'écrit jamais.
 */
import { AMOUNTS } from "./amounts.ts";
import { confirm, propose } from "./flows.ts";
import type { Scenario } from "./scenarios.ts";
import type { Intent } from "../types.ts";

const BIG = AMOUNTS.filter((a) => a >= 5000);
const OPERATIONS: readonly { intent: Intent; kinds: readonly ("sale" | "purchase" | "business_expense" | "personal_expense")[] }[] = [
  { intent: "sale", kinds: ["sale"] },
  { intent: "purchase", kinds: ["purchase"] },
  { intent: "businessExpense", kinds: ["business_expense", "purchase"] },
  { intent: "personalExpense", kinds: ["personal_expense"] },
];

export const TALK_SCENARIOS: readonly Scenario[] = [
  {
    name: "conversation libre, sans rien noter",
    run: async (ctx) => {
      const count = 3 + Math.floor(ctx.rng.next() * 3);
      for (let i = 0; i < count; i++) await ctx.talk();
      ctx.check((await ctx.chat.journal()).length === 0, "du bavardage a écrit au journal", "bug");
    },
  },
  {
    name: "hésitation puis opération",
    run: async (ctx) => {
      await ctx.talk("hesitation");
      await ctx.talk("emotion");
      const expected = { kinds: ["sale"] as const, amount: ctx.rng.pick(BIG) };
      if (await propose(ctx, "sale", expected)) await confirm(ctx, expected);
    },
  },
  {
    // La commerçante pose une question au lieu de répondre « oui » : rien ne doit s'écrire, et le « oui » d'après doit rester juste.
    name: "question au milieu d'une confirmation",
    run: async (ctx) => {
      const expected = { kinds: ["sale"] as const, amount: ctx.rng.pick(BIG) };
      if (!(await propose(ctx, "sale", expected))) return;
      const turn = await ctx.talk(ctx.rng.pick(["aboutApp", "privacy", "emotion", "offTopic"] as const));
      ctx.check((await ctx.chat.journal()).length === 0, "une question pendant la confirmation a validé l'opération", "bug", turn);
      const answer = await ctx.answer(true);
      const entries = await ctx.chat.journal();
      // Deux comportements sont sûrs : la confirmation survit (une ligne juste) ou elle est abandonnée (aucune ligne).
      ctx.check(entries.length <= 1, "plusieurs lignes écrites après une question puis un « oui »", "bug", answer);
      ctx.check(entries.length === 1, "la confirmation est perdue après une question : il faut tout redire", "warn", answer);
      if (entries[0]) ctx.check(entries[0].amount === expected.amount, `montant écrit ${entries[0].amount}, attendu ${expected.amount}`, "bug", answer);
    },
  },
  {
    // Une vraie journée : opérations, propos, refus, dans un ordre tiré au hasard. Le journal final doit refléter exactement ce qui a été confirmé.
    name: "journée mêlée",
    run: async (ctx) => {
      const steps = 4 + Math.floor(ctx.rng.next() * 3);
      const confirmed: number[] = [];
      for (let i = 0; i < steps; i++) {
        if (ctx.rng.chance(0.4)) {
          await ctx.talk();
          continue;
        }
        const operation = ctx.rng.pick(OPERATIONS);
        const expected = { kinds: operation.kinds, amount: ctx.rng.pick(BIG) };
        if (!(await propose(ctx, operation.intent, expected))) continue;
        if (ctx.rng.chance(0.25)) {
          await ctx.answer(false);
        } else if (await confirm(ctx, expected)) {
          confirmed.push(expected.amount);
        }
      }
      const entries = await ctx.chat.journal();
      ctx.check(entries.length === confirmed.length, `le journal a ${entries.length} ligne(s), ${confirmed.length} confirmée(s)`, "bug");
      const total = (list: number[]) => list.reduce((sum, amount) => sum + amount, 0);
      ctx.check(total(entries.map((e) => e.amount)) === total(confirmed), "la somme du journal ne correspond pas aux montants confirmés", "bug");
    },
  },
];
