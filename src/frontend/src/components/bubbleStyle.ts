/** Style partagé des bulles de la discussion : forme à queue façon WhatsApp, couleurs du thème. */
const RADIUS = 12;
/** Rayon du coin de la queue, côté de l'auteur : presque un angle droit. */
const TAIL = 4;

/**
 * Couleurs du thème, inchangées : foncé pour la commerçante, surface claire pour l'assistante.
 * Le premier message d'une série a son coin haut plus carré, côté de l'auteur.
 */
export const bubbleSx = (isMerchant: boolean, hasTail: boolean) => ({
  color: isMerchant ? "background.default" : "text.primary",
  backgroundColor: isMerchant ? "text.primary" : "background.paper",
  borderRadius: `${RADIUS}px`,
  ...(hasTail && (isMerchant ? { borderTopRightRadius: `${TAIL}px` } : { borderTopLeftRadius: `${TAIL}px` })),
});
