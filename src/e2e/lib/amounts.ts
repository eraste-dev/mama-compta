/** Façons d'écrire un montant selon la personne type ; la valeur vraie reste connue du test. */
import type { Persona } from "../types.ts";
import type { Rng } from "./random.ts";

type Forms = Record<Persona["style"], readonly string[]>;

/** Montants usuels et leurs écritures. Les écritures « bancales » sont voulues : c'est ce que les gens tapent. */
const FORMS: Record<number, Forms> = {
  2500: { phonetic: ["2500", "2 mille 500", "deux mille cinq cent"], plain: ["2500 francs", "2 500 F"], formal: ["2 500 FCFA"] },
  5000: { phonetic: ["5000", "5mille", "cinq mille"], plain: ["5 000 francs", "5000 F"], formal: ["5 000 FCFA"] },
  10000: { phonetic: ["10000", "10 mille", "dix mille"], plain: ["10 000 francs", "10000 F"], formal: ["10 000 FCFA"] },
  25000: { phonetic: ["25mille", "25000", "vingt cinq mille"], plain: ["25 000 francs", "25000F"], formal: ["25 000 FCFA"] },
  40000: { phonetic: ["40mille", "quarante mille", "40000"], plain: ["40 000 francs", "40 000 F"], formal: ["40 000 FCFA"] },
  75000: { phonetic: ["75mille", "75000", "soixante quinze mille"], plain: ["75 000 francs", "75000 F"], formal: ["75 000 FCFA"] },
  150000: { phonetic: ["150mille", "cent cinquante mille", "150000"], plain: ["150 000 francs", "150 000 F"], formal: ["150 000 FCFA"] },
  200000: { phonetic: ["200mille", "200000", "deux cent mille"], plain: ["200 000 francs", "200 000 F"], formal: ["200 000 FCFA"] },
};

/** Les montants qu'un parcours peut tirer. */
export const AMOUNTS = Object.keys(FORMS).map(Number);

/** Écrit le montant à la façon de la personne ; échoue clairement si le montant n'est pas dans la table. */
export function writeAmount(rng: Rng, persona: Persona, value: number): string {
  const forms = FORMS[value];
  if (!forms) throw new Error(`montant sans écriture : ${value}`);
  return rng.pick(forms[persona.style]);
}

/** Le montant nu en milliers (« 75 » pour 75 000), volontairement ambigu : mille ou francs ? */
export const bareThousands = (value: number): string => String(value / 1000);

/** Ne garde que les chiffres d'un texte, espaces fines comprises : « 75 000 F » devient « 75000 ». */
export const digitsOf = (text: string): string => text.replace(/[\s\u00a0\u202f]/g, "");
