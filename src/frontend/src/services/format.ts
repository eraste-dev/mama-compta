/** Montants affichés en grand avec séparateur de milliers. */
export const formatFrancs = (amount: number): string => `${amount.toLocaleString("fr-FR")} F`;

/** Jour AAAA-MM-JJ dit en français (« 9 décembre ») ; en UTC, comme l'API (heure d'Abidjan). */
export const formatDay = (day: string): string =>
  new Date(`${day}T00:00:00Z`).toLocaleDateString("fr-FR", { day: "numeric", month: "long", timeZone: "UTC" });
