/**
 * Parcours du MVP en texte, par trois personnes types. Chaque passage retire de nouvelles phrases au hasard
 * (graine dans le rapport, `E2E_SEED` pour rejouer) ; `E2E_ROUNDS` règle le nombre de reformulations par parcours.
 */
import { mkdirSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { test } from "@playwright/test";
import { Chat } from "../lib/chat.ts";
import { Context } from "../lib/context.ts";
import { hash, Rng, seedOf } from "../lib/random.ts";
import { SCENARIOS } from "../lib/scenarios.ts";
import { TALK_SCENARIOS } from "../lib/talkScenarios.ts";
import { PERSONAS } from "../personas/index.ts";

const ROUNDS = Number(process.env.E2E_ROUNDS ?? "1");
const ONLY = process.env.E2E_ONLY ? new RegExp(process.env.E2E_ONLY, "i") : null;
const seed = seedOf();
const outDir = join("reports", "runs", String(seed));

for (const persona of PERSONAS) {
  for (const scenario of [...SCENARIOS, ...TALK_SCENARIOS]) {
    for (let round = 1; round <= ROUNDS; round++) {
      const title = `${persona.id} · ${scenario.name} · #${round}`;
      if (ONLY && !ONLY.test(title)) continue;
      test(title, async ({ page }) => {
        const chat = await Chat.open(page);
        const ctx = new Context(chat, persona, new Rng(seed ^ hash(title)));
        // Consentement donné d'abord, comme une vraie première conversation.
        const hello = await chat.say("bonjour");
        if (hello.expects === "yes_no") await chat.press("Oui");
        try {
          await scenario.run(ctx);
        } finally {
          mkdirSync(outDir, { recursive: true });
          const record = await ctx.toRecord(seed, scenario.name, round);
          writeFileSync(join(outDir, `${hash(title)}.json`), JSON.stringify(record, null, 2));
        }
      });
    }
  }
}
