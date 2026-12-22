/** Les personnes types disponibles et l'écriture d'une phrase à partir d'un modèle. */
import { bareThousands, writeAmount } from "../lib/amounts.ts";
import type { Rng } from "../lib/random.ts";
import type { Intent, Persona } from "../types.ts";
import { advanced } from "./advanced.ts";
import { educated } from "./educated.ts";
import { illiterate } from "./illiterate.ts";

export const PERSONAS: readonly Persona[] = [illiterate, educated, advanced];

/** Prénoms fictifs : aucun nom de personne réelle. */
const CUSTOMERS = ["Awa", "Mariam", "Koffi", "Salif"];

/** Valeurs à glisser dans un modèle ; ce qui manque est tiré au hasard. */
export interface Slots {
  amount?: number;
  product?: string;
}

/** Habitudes d'écriture sur téléphone : accents oubliés, majuscules ou non, « svp », emoji, ponctuation. Les chiffres ne changent jamais. */
const MUTATIONS: readonly ((text: string) => string)[] = [
  (t) => t.normalize("NFD").replace(/[\u0300-\u036f]/g, ""),
  (t) => t.toLowerCase(),
  (t) => t.replace(/[.!?]+$/, ""),
  (t) => `${t} svp`,
  (t) => `${t} 🙏`,
  (t) => `${t} !!`,
  (t) => t.replace(/ /, "  "),
  (t) => t.charAt(0).toLowerCase() + t.slice(1),
];

/** Écrit une phrase : tire un modèle de l'intention, puis y met le montant à la façon de la personne. */
export function phrase(rng: Rng, persona: Persona, intent: Intent, slots: Slots = {}): string {
  const template = rng.pick(persona.say[intent]);
  const text = template
    .replace("{a}", () => (slots.amount === undefined ? "" : writeAmount(rng, persona, slots.amount)))
    .replace("{n}", () => (slots.amount === undefined ? "" : bareThousands(slots.amount)))
    .replace("{p}", () => slots.product ?? rng.pick(persona.products))
    .replace("{c}", () => rng.pick(CUSTOMERS));
  // Un tiers des phrases porte une habitude d'écriture, pour ne jamais rejouer exactement le même texte.
  return rng.chance(0.33) ? rng.pick(MUTATIONS)(text) : text;
}
