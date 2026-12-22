/** Mise en forme des durées et des taux de l'écran d'activité (FR-044). */

/** « 850 ms » sous une seconde, « 4,3 s » au-delà ; « — » sans mesure. */
export const formatDuration = (ms: number): string => {
  if (ms <= 0) return "—";
  return ms < 1000 ? `${ms} ms` : `${(ms / 1000).toFixed(1).replace(".", ",")} s`;
};
