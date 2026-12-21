/** Types partagés des parcours de bout en bout : personnes types, échanges, constats. */

/** Les trois façons d'écrire simulées. */
export type PersonaId = "illiterate" | "educated" | "advanced";

/** Ce que la personne veut dire ; chaque intention a plusieurs reformulations par personne type. */
export type Intent =
  | "sale" | "saleCredit" | "saleYesterday" | "purchase" | "businessExpense" | "personalExpense" | "outflow"
  | "ambiguousAmount" | "saleNoAmount" | "correction" | "resultToday" | "reportMonth" | "smallTalk"
  | "askNoted" | "amountOnly" | "confirm" | "refuse" | TalkIntent;

/** Ce que les gens disent sans demander d'action : saluer, s'informer, hésiter, se plaindre, remercier. */
export type TalkIntent = "greeting" | "aboutApp" | "privacy" | "emotion" | "hesitation" | "offTopic" | "thanks" | "askLast";

/** Une personne type : sa façon d'écrire les montants et ses phrases par intention. */
export interface Persona {
  id: PersonaId;
  label: string;
  /** Style des montants : écrits « comme ça se dit », en chiffres propres, ou en vocabulaire comptable. */
  style: "phonetic" | "plain" | "formal";
  products: readonly string[];
  /** Modèles de phrases : `{a}` montant, `{n}` montant nu en milliers, `{p}` produit, `{c}` client. */
  say: Record<Intent, readonly string[]>;
}

/** Un échange : ce qui est dit, la réponse lue à l'écran, et la question en attente (boutons). */
export interface Turn {
  said: string;
  reply: string;
  expects: "" | "yes_no" | "scale";
  ms: number;
  /** Vrai si l'écran a montré l'alerte d'erreur au lieu d'une réponse. */
  failed: boolean;
}

/** Gravité : « bug » fait échouer le parcours, « warn » est noté pour amélioration. */
export type Severity = "bug" | "warn";

/** Un écart entre ce qui est attendu et ce qui s'est passé, avec la phrase qui l'a provoqué. */
export interface Finding {
  severity: Severity;
  message: string;
  said: string;
  reply: string;
}

/** Une opération du journal (sous-ensemble utile de l'API). */
export interface JournalEntry {
  id: string;
  kind: "sale" | "purchase" | "business_expense" | "personal_expense" | "savings";
  amount: number;
  label: string;
  recordedAt: string;
  occurredOn?: string;
  pending?: boolean;
  left?: number;
}

/** Trace complète d'un parcours, écrite pour le rapport. */
export interface RunRecord {
  seed: number;
  persona: PersonaId;
  scenario: string;
  round: number;
  turns: Turn[];
  findings: Finding[];
  journal: JournalEntry[];
}
