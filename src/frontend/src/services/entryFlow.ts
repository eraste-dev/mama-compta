/**
 * Sens des opérations et filtre de la liste (FR-009) : une vente entre, un achat ou une dépense sort,
 * l'épargne est mise de côté. Fonctions pures, sans calcul d'argent.
 */
import type { Entry, EntryKind } from "../types/api";
import type { EntryDirection, EntryFilter } from "../types/ui";

const DIRECTIONS: Record<EntryKind, EntryDirection> = {
  sale: "in",
  purchase: "out",
  business_expense: "out",
  personal_expense: "out",
  savings: "aside",
};

/** Sens d'un type d'opération. */
export const directionOf = (kind: EntryKind): EntryDirection => DIRECTIONS[kind];

/** Opérations gardées par le filtre ; « toutes » inclut l'épargne, que les deux autres filtres écartent. */
export function filterEntries(entries: readonly Entry[], filter: EntryFilter): Entry[] {
  if (filter === "all") return [...entries];
  return entries.filter((entry) => directionOf(entry.kind) === filter);
}
