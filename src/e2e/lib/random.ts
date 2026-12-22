/** Hasard reproductible : la graine du passage est notée dans le rapport, on peut rejouer les mêmes phrases. */

/** Graine du passage : `E2E_SEED` pour rejouer, sinon tirée une fois (la config la fixe pour tous les processus). */
export const seedOf = (): number => Number(process.env.E2E_SEED ?? "1");

/** Empreinte d'un texte, pour donner à chaque parcours sa propre suite à partir de la même graine. */
export function hash(text: string): number {
  let h = 2166136261;
  for (const ch of text) h = Math.imul(h ^ ch.charCodeAt(0), 16777619);
  return h >>> 0;
}

/** Générateur mulberry32. */
export class Rng {
  private state: number;
  constructor(seed: number) {
    this.state = seed >>> 0;
  }
  /** Nombre dans [0, 1). */
  next(): number {
    this.state = (this.state + 0x6d2b79f5) >>> 0;
    let t = this.state;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  }
  /** Un élément au hasard. */
  pick<T>(items: readonly T[]): T {
    return items[Math.floor(this.next() * items.length)];
  }
  /** Vrai avec la probabilité donnée. */
  chance(p: number): boolean {
    return this.next() < p;
  }
}
