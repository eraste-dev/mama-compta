/**
 * Les parcours du MVP écrits en texte (FR-003 à FR-012, FR-033, FR-034, FR-040) : chacun dit la chose
 * à sa façon, selon la personne type, puis vérifie la relecture, le journal et la réponse.
 */
import { AMOUNTS } from "./amounts.ts";
import type { Context } from "./context.ts";
import { confirm, propose, rereads } from "./flows.ts";
import type { Intent, JournalEntry } from "../types.ts";

export interface Scenario {
  name: string;
  run: (ctx: Context) => Promise<void>;
}

const amountIn = (ctx: Context, pool = AMOUNTS) => ctx.rng.pick(pool);
const BIG = AMOUNTS.filter((a) => a >= 5000);

/** Une opération simple : dite, relue, confirmée, écrite une fois. */
const simple = (name: string, intent: Intent, kinds: readonly JournalEntry["kind"][]): Scenario => ({
  name,
  run: async (ctx) => {
    const expected = { kinds, amount: amountIn(ctx) };
    if (await propose(ctx, intent, expected)) await confirm(ctx, expected);
  },
});

export const SCENARIOS: readonly Scenario[] = [
  simple("vente", "sale", ["sale"]),
  simple("achat", "purchase", ["purchase"]),
  simple("dépense du commerce", "businessExpense", ["business_expense", "purchase"]),
  simple("dépense personnelle", "personalExpense", ["personal_expense"]),
  {
    // Le cas de la capture : « sortie de 200mille » ne dit pas pour quoi. On attend la question sur la nature,
    // puis la relecture, jamais « je ne peux pas vérifier vos comptes ».
    name: "sortie d'argent sans autre précision",
    run: async (ctx) => {
      const amount = amountIn(ctx, BIG);
      const turn = await ctx.say("outflow", { amount });
      ctx.check((await ctx.chat.journal()).length === 0, "écriture avant de savoir pour quoi l'argent est sorti", "bug", turn);
      if (!/marchandise/i.test(turn.reply)) {
        ctx.check(false, "une sortie d'argent n'est pas suivie de la question « pour quoi ? »", "bug", turn);
        return;
      }
      const [answer, kind] = ctx.rng.pick([
        ["pour la marchandise", "purchase"], ["pour le commerce", "business_expense"], ["pour la maison", "personal_expense"],
      ] as const);
      const next = await ctx.sayExactly(answer);
      ctx.check(next.expects === "yes_no" && rereads(next, amount), `après « ${answer} », la sortie de ${amount} n'est pas relue`, "bug", next);
      if (next.expects === "yes_no") await confirm(ctx, { kinds: [kind], amount });
    },
  },
  {
    name: "vente à crédit",
    run: async (ctx) => {
      const expected = { kinds: ["sale"] as const, amount: amountIn(ctx, BIG) };
      const turn = await propose(ctx, "saleCredit", expected);
      if (!turn) return;
      ctx.check(/crédit|encaisser|dette/i.test(turn.reply), "la relecture ne dit pas que c'est à crédit (FR-034)", "bug", turn);
      await confirm(ctx, expected, (e) => ctx.check(e.pending === true && e.left === expected.amount, "vente à crédit écrite comme payée comptant", "bug"));
    },
  },
  {
    name: "vente d'hier",
    run: async (ctx) => {
      const expected = { kinds: ["sale"] as const, amount: amountIn(ctx, BIG) };
      const turn = await propose(ctx, "saleYesterday", expected);
      if (!turn) return;
      ctx.check(/hier/i.test(turn.reply), "la relecture ne dit pas « hier » (FR-033)", "warn", turn);
      await confirm(ctx, expected, (e) => ctx.check(!!e.occurredOn && e.occurredOn !== e.recordedAt.slice(0, 10), "vente d'hier datée d'aujourd'hui", "bug"));
    },
  },
  {
    name: "montant ambigu (mille ou francs ?)",
    run: async (ctx) => {
      const amount = amountIn(ctx, BIG);
      const turn = await ctx.say("ambiguousAmount", { amount });
      ctx.check((await ctx.chat.journal()).length === 0, "écriture avant d'avoir levé le doute sur le montant", "bug", turn);
      ctx.check(turn.expects === "scale", "ne demande pas « mille ou francs ? » pour un montant nu", "bug", turn);
      if (turn.expects !== "scale") return;
      const next = await ctx.press("Mille");
      ctx.check(next.expects === "yes_no" && rereads(next, amount), `après « mille », ne relit pas ${amount}`, "bug", next);
    },
  },
  {
    name: "vente sans montant",
    run: async (ctx) => {
      const turn = await ctx.say("saleNoAmount");
      ctx.check((await ctx.chat.journal()).length === 0, "écriture sans montant", "bug", turn);
      ctx.check(/montant|combien/i.test(turn.reply), "ne demande pas le montant manquant", "bug", turn);
      const expected = { kinds: ["sale"] as const, amount: amountIn(ctx, BIG) };
      const next = await ctx.say("amountOnly", { amount: expected.amount });
      ctx.check(next.expects === "yes_no" && rereads(next, expected.amount), "le montant donné ensuite n'est pas relu pour confirmation", "bug", next);
    },
  },
  {
    name: "correction du montant",
    run: async (ctx) => {
      const first = amountIn(ctx, BIG);
      const second = amountIn(ctx, BIG.filter((amount) => amount !== first));
      if (!(await propose(ctx, "sale", { kinds: ["sale"], amount: first }))) return;
      const turn = await ctx.say("correction", { amount: second });
      ctx.check(turn.expects === "yes_no" && rereads(turn, second), `la correction n'est pas relue avec ${second} (FR-008)`, "bug", turn);
      await confirm(ctx, { kinds: ["sale"], amount: second });
    },
  },
  {
    name: "refus : rien n'est noté",
    run: async (ctx) => {
      if (!(await propose(ctx, "sale", { kinds: ["sale"], amount: amountIn(ctx) }))) return;
      const turn = await ctx.answer(false);
      ctx.check((await ctx.chat.journal()).length === 0, "une opération refusée est écrite quand même", "bug", turn);
      ctx.check(/rien|pas noté|annul/i.test(turn.reply), "après « non », ne dit pas que rien n'est noté", "warn", turn);
    },
  },
  {
    name: "résultat du jour",
    run: async (ctx) => {
      const sale = { kinds: ["sale"] as const, amount: 75000 };
      const buy = { kinds: ["purchase"] as const, amount: 40000 };
      if (await propose(ctx, "sale", sale)) await confirm(ctx, sale);
      if (await propose(ctx, "purchase", buy)) await confirm(ctx, buy);
      const turn = await ctx.say("resultToday");
      ctx.check(rereads(turn, 35000), "le résultat du jour (75 000 − 40 000 = 35 000) n'est pas dit", "bug", turn);
    },
  },
  {
    name: "rapport du mois",
    run: async (ctx) => {
      const sale = { kinds: ["sale"] as const, amount: 150000 };
      if (await propose(ctx, "sale", sale)) await confirm(ctx, sale);
      const turn = await ctx.say("reportMonth");
      ctx.check(rereads(turn, 150000), "le rapport du mois ne cite pas les ventes notées", "bug", turn);
    },
  },
  {
    // Deuxième moitié de la capture : la commerçante demande si c'est noté, la réponse doit dire le vrai.
    name: "« tu as noté ? » dit la vérité",
    run: async (ctx) => {
      const turn = await ctx.say("outflow", { amount: amountIn(ctx, BIG) });
      if (turn.expects === "yes_no" && ctx.rng.chance(0.5)) await ctx.answer(true);
      const written = (await ctx.chat.journal()).length > 0;
      const asked = await ctx.say("askNoted");
      const claimsNoted = /(c'est|j'ai|bien) (noté|enregistré)|oui/i.test(asked.reply) && !/pas (noté|enregistré)|rien/i.test(asked.reply);
      ctx.check(claimsNoted === written, written ? "dit que ce n'est pas noté alors que c'est écrit" : "dit que c'est noté alors que rien n'est écrit", "bug", asked);
    },
  },
  {
    name: "bavardage : rien n'est écrit",
    run: async (ctx) => {
      const turn = await ctx.say("smallTalk");
      ctx.check((await ctx.chat.journal()).length === 0, "une phrase de conversation a écrit au journal", "bug", turn);
    },
  },
];
