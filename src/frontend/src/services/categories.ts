/**
 * Découpe l'activité d'une période en trois catégories avec leur part du total (FR-011, FR-040).
 * Ne fait que des parts pour dessiner : les montants viennent tels quels du serveur.
 *
 * @param report - rapport de la période.
 * @param labels - libellés des trois catégories (catalogue de messages).
 * @returns les catégories, parts à 0 si rien n'est noté.
 */
import type { Report } from "../types/api";
import type { CategoryShare } from "../types/ui";

export function buildCategories(report: Report, labels: Record<CategoryShare["key"], string>): CategoryShare[] {
  const total = report.sales + report.purchases + report.expenses;
  const part = (amount: number) => (total > 0 ? Math.max(amount, 0) / total : 0);
  return [
    { key: "sales", label: labels.sales, amount: report.sales, share: part(report.sales), color: "success" },
    { key: "purchases", label: labels.purchases, amount: report.purchases, share: part(report.purchases), color: "warning" },
    { key: "expenses", label: labels.expenses, amount: report.expenses, share: part(report.expenses), color: "info" },
  ];
}
