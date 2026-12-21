/** Montants et dates affichés ; les dates passent par date-fns (langue française). */
import { format, parseISO } from "date-fns";
import { fr } from "date-fns/locale";

/** Montants affichés en grand avec séparateur de milliers. */
export const formatFrancs = (amount: number): string => `${amount.toLocaleString("fr-FR")} F`;

/** Jour AAAA-MM-JJ dit en français (« 9 décembre »). Sans heure : aucun décalage de fuseau possible. */
export const formatDay = (day: string): string => format(parseISO(day), "d MMMM", { locale: fr });

/** Instant ISO dit en français, à la seconde près (« 10 déc. 2026 à 09:00 »). */
export const formatDateTime = (instant: string): string =>
  format(parseISO(instant), "d MMM yyyy 'à' HH:mm", { locale: fr });

/** Heure d'un instant ISO (« 09:00:12 »), pour un dernier test. */
export const formatTime = (instant: string): string => format(parseISO(instant), "HH:mm:ss", { locale: fr });

/** Montant avec son signe écrit (« +45 000 F », « −12 000 F ») : le sens ne dépend jamais de la couleur seule. */
export const formatSigned = (amount: number, sign: "+" | "−" | ""): string => `${sign}${formatFrancs(amount)}`;
