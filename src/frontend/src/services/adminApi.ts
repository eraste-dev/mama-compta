/** Appels au back-office ; toute réponse est validée avant usage. Le cookie de session est
 * posé par le serveur (HttpOnly) : le script de la page ne voit jamais le jeton. */
import { z } from "zod";
import {
  accountsSchema,
  activitySchema,
  eventsSchema,
  reviewsSchema,
  aiSchema,
  availableModelsSchema,
  savedSchema,
  sessionSchema,
  testResultSchema,
  type Account,
  type ActivityView,
  type AuditEvent,
  type Review,
  type ActionName,
  type AiView,
  type ModelInput,
  type ProviderInput,
  type TestResult,
} from "../types/admin";

/** Refus du serveur : le code HTTP et le code court (ex. « not_tested »). */
export class AdminError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
  ) {
    super(`Réponse ${status}`);
  }
}

async function request<T>(path: string, schema: z.ZodType<T>, body?: unknown, method?: string): Promise<T> {
  const response = await fetch(`/api/admin${path}`, {
    method: method ?? (body === undefined ? "GET" : "POST"),
    headers: body === undefined ? undefined : { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const json: unknown = await response.json().catch(() => ({}));
  if (!response.ok) {
    const code = (json as { error?: unknown }).error;
    throw new AdminError(response.status, typeof code === "string" ? code : "");
  }
  return schema.parse(json);
}

const done = z.object({ ok: z.boolean() });

export const fetchSession = () => request("/session", sessionSchema);
export const login = (username: string, password: string) =>
  request("/login", sessionSchema, { username, password });
export const logout = () => request("/logout", done, {});
export const fetchAi = (): Promise<AiView> => request("/ai", aiSchema);
export const fetchEvents = (): Promise<AuditEvent[]> => request("/events", eventsSchema);
/** Les modèles que le fournisseur annonce, pour les choisir au lieu de les taper (FR-042). */
export const fetchAvailableModels = (providerId: string): Promise<string[]> =>
  request(`/ai/providers/${providerId}/available-models`, availableModelsSchema).then((r) => r.models);
export const testModel = (modelId: string): Promise<TestResult> =>
  request(`/ai/models/${modelId}/test`, testResultSchema, {});

/** Crée (sans id) ou modifie un fournisseur. */
export const saveProvider = (input: ProviderInput, id?: string) =>
  request(id ? `/ai/providers/${id}` : "/ai/providers", savedSchema, input, id ? "PUT" : "POST");
export const deleteProvider = (id: string) => request(`/ai/providers/${id}`, z.unknown(), undefined, "DELETE");

/** Crée un modèle chez un fournisseur, ou modifie un modèle existant. */
export const saveModel = (providerId: string, input: ModelInput, id?: string) =>
  id
    ? request(`/ai/models/${id}`, savedSchema, { ...input, providerId }, "PUT")
    : request(`/ai/providers/${providerId}/models`, savedSchema, input);
export const deleteModel = (id: string) => request(`/ai/models/${id}`, z.unknown(), undefined, "DELETE");

/** Remplace la liste ordonnée d'une action : le premier modèle est utilisé, les suivants prennent le relais (FR-043). */
export const setChain = (action: ActionName, modelIds: string[], acceptsExternalData: boolean): Promise<AiView> =>
  request(`/ai/actions/${action}`, aiSchema, { modelIds, acceptsExternalData }, "PUT");

/** Activité des appels à l'IA (FR-044) : les traces du filtre et les chiffres par modèle. */
export const fetchActivity = (): Promise<ActivityView> => request("/activity", activitySchema);
/** Vide les logs d'appels à l'IA ; le journal d'audit des modifications n'est jamais touché. */
export const clearActivity = () => request("/activity", done, undefined, "DELETE");
export const fetchReviews = (): Promise<Review[]> => request("/reviews", reviewsSchema);
/** Le texte corrigé ne crée aucune écriture : la commerçante confirmera elle-même (FR-007). */
export const resolveReview = (id: string, text: string): Promise<Review[]> =>
  request(`/reviews/${id}/resolve`, reviewsSchema, { text });
export const rejectReview = (id: string): Promise<Review[]> => request(`/reviews/${id}/reject`, reviewsSchema, {});

export const fetchAccounts = (): Promise<Account[]> => request("/accounts", accountsSchema);
/** Bloquer ne supprime rien : la commerçante garde ses données, seule la connexion est refusée (FR-038). */
export const setAccountBlocked = (ref: string, blocked: boolean): Promise<Account[]> =>
  request(`/accounts/${ref}/${blocked ? "block" : "unblock"}`, accountsSchema, {});
