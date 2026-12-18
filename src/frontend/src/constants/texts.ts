/**
 * Libellés de l'interface, lus dans locales/<langue>.json pour que la traduction ne
 * touche pas au code. Les phrases dites à la commerçante viennent de l'API.
 */
import fr from "../locales/fr.json";

export const TEXTS = fr.interface;
export const KIND_NAMES = fr.kinds;
/** Gestion des conversations (FR-039). */
export const CHATS = fr.chats;
/** Compte facultatif (FR-037). */
export const ACCOUNT = fr.account;
/** Libellés du back-office (FR-028). */
export const ADMIN = fr.admin;
/** Mots envoyés à l'API par les boutons : ceux que l'API comprend dans cette langue. */
export const ANSWERS = fr.answers;

export const PERIODS = (["day", "week", "month"] as const).map((key) => ({ key, name: fr.periods[key] }));

/** Commerçante fictive : aucune donnée de personne réelle. */
export const DEMO_MERCHANT = "demo-1";
