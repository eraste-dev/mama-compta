/** Montants affichés en grand avec séparateur de milliers. */
export const formatFrancs = (amount: number): string => `${amount.toLocaleString("fr-FR")} F`;
