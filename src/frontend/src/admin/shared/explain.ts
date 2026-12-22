/** Phrase simple pour une erreur du serveur, partagée par les écrans du back-office (NFR-005). */
import { ADMIN } from "../../constants/texts";
import { AdminError } from "../../services/adminApi";

const errors: Record<string, string> = ADMIN.errors;

/**
 * Traduit une erreur en phrase compréhensible, sans détail technique.
 * Pourquoi : ni le code ni le message du serveur ne doivent s'afficher tels quels.
 * @param error erreur reçue (AdminError ou autre).
 * @returns la phrase à afficher ; la session expirée est dite à part.
 */
export const explain = (error: unknown): string => {
  if (error instanceof AdminError && error.status === 401) return ADMIN.errors.session;
  return (error instanceof AdminError && errors[error.code]) || ADMIN.errors.generic;
};
