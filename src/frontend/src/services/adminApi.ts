/** Appels au back-office ; toute réponse est validée avant usage. Le cookie de session est
 * posé par le serveur (HttpOnly) : le script de la page ne voit jamais le jeton. */
import { z } from "zod";
import {
  accountsSchema,
  eventsSchema,
  reviewsSchema,
  rolesSchema,
  sessionSchema,
  testResultSchema,
  type Account,
  type AuditEvent,
  type Review,
  type RoleName,
  type RoleView,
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

async function request<T>(path: string, schema: z.ZodType<T>, body?: unknown): Promise<T> {
  const response = await fetch(`/api/admin${path}`, {
    method: body === undefined ? "GET" : "POST",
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
export const fetchProviders = (): Promise<RoleView[]> => request("/providers", rolesSchema);
export const fetchEvents = (): Promise<AuditEvent[]> => request("/events", eventsSchema);
export const testProvider = (role: RoleName, name: string): Promise<TestResult> =>
  request("/providers/test", testResultSchema, { role, name });
export const activateProvider = (role: RoleName, name: string, acceptsExternalData: boolean) =>
  request("/providers/activate", rolesSchema, { role, name, acceptsExternalData });

export const fetchReviews = (): Promise<Review[]> => request("/reviews", reviewsSchema);
/** Le texte corrigé ne crée aucune écriture : la commerçante confirmera elle-même (FR-007). */
export const resolveReview = (id: string, text: string): Promise<Review[]> =>
  request(`/reviews/${id}/resolve`, reviewsSchema, { text });
export const rejectReview = (id: string): Promise<Review[]> => request(`/reviews/${id}/reject`, reviewsSchema, {});

export const fetchAccounts = (): Promise<Account[]> => request("/accounts", accountsSchema);
/** Bloquer ne supprime rien : la commerçante garde ses données, seule la connexion est refusée (FR-038). */
export const setAccountBlocked = (ref: string, blocked: boolean): Promise<Account[]> =>
  request(`/accounts/${ref}/${blocked ? "block" : "unblock"}`, accountsSchema, {});
