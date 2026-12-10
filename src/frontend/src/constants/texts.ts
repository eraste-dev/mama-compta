/** Libellés de l'interface. Les phrases dites à la commerçante viennent de l'API. */
import type { EntryKind } from "../types/api";

export const TEXTS = {
  title: "Maman Compta",
  talk: "Parler",
  follow: "Mon suivi",
  askLead: "Qu'avez-vous vendu",
  askAccent: "aujourd'hui\u00a0?",
  followLead: "Mon",
  followAccent: "suivi.",
  input: "Écrivez la phrase",
  send: "Envoyer",
  conversation: "Conversation",
  pricing: "Nos offres",
  pricingSoon: "Les offres arrivent bientôt.",
  tryIt: "Essayer",
  newChat: "Nouvelle conversation",
  recent: "Récents",
  search: "Rechercher",
  noRecent: "Rien de noté pour l'instant.",
  closeMenu: "Fermer le menu",
  recentEntries: "Opérations récentes",
  noMatch: "Aucune opération trouvée.",
  closeSearch: "Fermer la recherche",
  write: "Écrire",
  tapToTalk: "Appuyez pour parler",
  openMenu: "Ouvrir le menu",
  voiceTitle: "Message vocal",
  voiceInvite: "Parlez normalement",
  voiceSoon: "La voix n'est pas encore comprise : rien n'est enregistré ni envoyé.",
  voiceNoMic: "Le micro n'est pas disponible. Écrivez la phrase.",
  pause: "Mettre en pause",
  resume: "Reprendre",
  close: "Fermer",
  back: "Retour",
  yes: "Oui",
  no: "Non",
  thousand: "Mille",
  francs: "Francs",
  listen: "Écouter",
  light: "Passer en mode clair",
  dark: "Passer en mode sombre",
  sendError: "Le message n'est pas parti. Vérifiez que l'application tourne, puis réessayez.",
  loadError: "Le journal est indisponible. Vérifiez que l'application tourne.",
  noEntry: "Rien de noté pour l'instant.",
  nothingNoted: "rien noté",
  entries: "Dernières opérations",
  demoData: "Démonstration avec une commerçante fictive.",
} as const;

export const STARTERS = [
  { name: "Dire bonjour", phrase: "bonjour", icon: "hello" },
  { name: "Une vente", phrase: "j'ai vendu 3 sacs de riz à 75 000", icon: "sale" },
  { name: "Un achat", phrase: "j'ai acheté du riz à 30 000", icon: "purchase" },
  { name: "Une dépense", phrase: "j'ai payé 2 000 de transport", icon: "expense" },
  { name: "Mon gain du jour", phrase: "j'ai gagné combien aujourd'hui ?", icon: "gain" },
] as const;

export const KIND_NAMES: Record<EntryKind, string> = {
  sale: "Vente",
  purchase: "Achat",
  business_expense: "Dépense du commerce",
  personal_expense: "Dépense personnelle",
  savings: "Épargne",
};

export const PERIODS = [
  { key: "day", name: "Aujourd'hui" },
  { key: "week", name: "Cette semaine" },
  { key: "month", name: "Ce mois" },
] as const;

/** Commerçante fictive : aucune donnée de personne réelle. */
export const DEMO_MERCHANT = "demo-1";
