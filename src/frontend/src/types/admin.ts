/** Contrats de l'API du back-office (/api/admin) : un schéma, un type dérivé (FR-028, FR-030, FR-031). */
import { z } from "zod";

const kind = z.enum(["text", "embedding", "speech"]);
const model = z.object({
  id: z.string(),
  name: z.string(),
  kind,
  reasoningEffort: z.string(),
  testedAt: z.string().nullable(),
  /** Vitesse de réponse du dernier test réussi, en ms. */
  latencyMs: z.number().int().default(0),
  /** Test assez récent pour ajouter le modèle à une action. */
  testFresh: z.boolean().default(false),
  /** Quand le modèle a été ajouté ; nul pour un modèle ancien, dont la date n'est pas connue. */
  createdAt: z.string().nullable().default(null),
});
const provider = z.object({
  id: z.string(),
  name: z.string(),
  type: z.string(),
  baseUrl: z.string(),
  host: z.string(),
  apiKeyEnv: z.string(),
  /** Une clé est enregistrée ; sa valeur n'est jamais envoyée au navigateur. */
  hasKey: z.boolean(),
  keyMissing: z.boolean(),
  externalData: z.boolean(),
  models: z.array(model),
});
const providerType = z.object({
  id: z.string(),
  label: z.string(),
  baseUrl: z.string(),
  apiKeyEnv: z.string(),
  externalData: z.boolean(),
});
const chainItem = z.object({
  modelId: z.string(),
  modelName: z.string(),
  providerName: z.string(),
  externalData: z.boolean(),
});
const action = z.object({
  action: z.enum(["understanding", "chat", "help", "transcription"]),
  kind,
  localOnly: z.boolean(),
  chain: z.array(chainItem),
});
const event = z.object({
  at: z.string(),
  actor: z.string(),
  action: z.enum([
    "login", "logout", "test", "activate", "block", "unblock",
    "provider_save", "provider_delete", "model_save", "model_delete", "chain_set", "logs_clear",
  ]),
  role: z.string().optional(),
  from: z.string().optional(),
  to: z.string().optional(),
  result: z.enum(["ok", "failed", "refused"]),
  detail: z.string().optional(),
});

const review = z.object({
  id: z.string(),
  text: z.string(),
  reason: z.enum(["low_confidence", "unclear_twice"]),
  queuedAt: z.string(),
});

const activityAction = z.enum(["understanding", "chat", "help", "transcription", "test"]);
const activityResult = z.enum(["ok", "failed", "timeout", "bad_format", "canceled"]);
/** Une trace d'appel à un modèle : des métadonnées seulement, jamais un texte de commerçante (FR-044). */
const activityEvent = z.object({
  at: z.string(),
  action: activityAction,
  provider: z.string(),
  model: z.string(),
  /** 0 : premier de la liste ; 1 ou plus : un relais. */
  rank: z.number().int(),
  durationMs: z.number().int(),
  result: activityResult,
  intent: z.string().optional(),
});
const account = z.object({ ref: z.string(), phoneHint: z.string(), createdAt: z.string(), blocked: z.boolean() });

export const sessionSchema = z.object({ actor: z.string() });
/** La configuration des fournisseurs d'IA : fournisseurs avec leurs modèles, et la liste ordonnée de chaque action (FR-042, FR-043). */
export const aiSchema = z.object({ providers: z.array(provider), actions: z.array(action), types: z.array(providerType), keyStorage: z.boolean() });
export const availableModelsSchema = z.object({ models: z.array(z.string()) });
export const savedSchema = z.object({ id: z.string() });
export const eventsSchema = z.array(event);
export const activitySchema = z.object({ events: z.array(activityEvent) });
export const reviewsSchema = z.array(review);
export const accountsSchema = z.array(account);
export const testResultSchema = z.object({
  ok: z.boolean(),
  latencyMs: z.number().int(),
  detail: z.enum(["ok", "unreachable", "unexpected"]),
});

export type AiView = z.infer<typeof aiSchema>;
export type ActivityView = z.infer<typeof activitySchema>;
export type ActivityEvent = z.infer<typeof activityEvent>;
export type ActivityAction = z.infer<typeof activityAction>;
export type ActivityResult = z.infer<typeof activityResult>;
export type ProviderType = z.infer<typeof providerType>;
export type AiProvider = z.infer<typeof provider>;
export type AiModel = z.infer<typeof model>;
export type AiAction = z.infer<typeof action>;
export type ActionName = AiAction["action"];
export type ModelKind = z.infer<typeof kind>;
export type AuditEvent = z.infer<typeof event>;
/** Un vocal à vérifier : le texte entendu, jamais l'audio ni la commerçante (FR-016, FR-020). */
export type Review = z.infer<typeof review>;
/** Un compte vu par l'équipe : numéro masqué et référence opaque, jamais l'identifiant ni un montant (FR-038). */
export type Account = z.infer<typeof account>;
export type TestResult = z.infer<typeof testResultSchema>;

/** Réglages d'un fournisseur saisis dans le formulaire (FR-042). */
export interface ProviderInput {
  name: string;
  type: string;
  baseUrl: string;
  apiKeyEnv: string;
  externalData: boolean;
  /** Clé saisie, en écriture seule : absente pour garder celle qui existe. Jamais relue ni affichée (FR-042). */
  apiKey?: string;
  /** Retire la clé enregistrée. */
  clearKey?: boolean;
}

/** Réglages d'un modèle saisis dans le formulaire. */
export interface ModelInput {
  name: string;
  kind: ModelKind;
  reasoningEffort: string;
}

/** Ce que l'administrateur doit savoir après une action. */
export interface Notice {
  severity: "success" | "error" | "info";
  text: string;
}
