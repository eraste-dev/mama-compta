/**
 * Proportions des graphiques de la page Suivi (FR-011, FR-040). Ces fonctions ne font que des parts
 * (0 à 1) pour dessiner : tous les montants affichés viennent du serveur.
 */

/** Parts de l'anneau : ce qui est sorti, et ce qui reste. Si l'on a plus sorti qu'entré, l'anneau est plein de sorties. */
export function flowShares(sales: number, outflow: number): { out: number; kept: number } {
  const total = Math.max(sales, outflow);
  if (total <= 0) return { out: 0, kept: 0 };
  return { out: outflow / total, kept: Math.max(sales - outflow, 0) / total };
}

/** Largeur de chaque barre par rapport à la plus grande ; jamais négative. */
export function barShares(values: readonly number[]): number[] {
  const max = Math.max(0, ...values);
  return values.map((value) => (max > 0 ? Math.max(value, 0) / max : 0));
}
