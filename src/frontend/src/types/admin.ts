/** Contrats de l'API du back-office (/api/admin) : un schéma, un type dérivé (FR-028, FR-030, FR-031). */
import { z } from "zod";

const provider = z.object({
  name: z.string(),
  model: z.string(),
  host: z.string(),
  externalData: z.boolean(),
  keyMissing: z.boolean(),
  active: z.boolean(),
  testedAt: z.string().nullable(),
});
const role = z.object({ role: z.enum(["llm", "stt"]), active: z.string(), providers: z.array(provider) });
const event = z.object({
  at: z.string(),
  actor: z.string(),
  action: z.enum(["login", "logout", "test", "activate", "block", "unblock"]),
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

const account = z.object({ ref: z.string(), phoneHint: z.string(), createdAt: z.string(), blocked: z.boolean() });

export const sessionSchema = z.object({ actor: z.string() });
export const rolesSchema = z.array(role);
export const eventsSchema = z.array(event);
export const reviewsSchema = z.array(review);
export const accountsSchema = z.array(account);
export const testResultSchema = z.object({
  ok: z.boolean(),
  latencyMs: z.number().int(),
  detail: z.enum(["ok", "unreachable", "unexpected"]),
});

export type Provider = z.infer<typeof provider>;
export type RoleName = z.infer<typeof role>["role"];
export type RoleView = z.infer<typeof role>;
export type AuditEvent = z.infer<typeof event>;
/** Un vocal à vérifier : le texte entendu, jamais l'audio ni la commerçante (FR-016, FR-020). */
export type Review = z.infer<typeof review>;
/** Un compte vu par l'équipe : numéro masqué et référence opaque, jamais l'identifiant ni un montant (FR-038). */
export type Account = z.infer<typeof account>;
export type TestResult = z.infer<typeof testResultSchema>;

/** Une ligne du tableau : un fournisseur et le rôle qu'il pourrait tenir. */
export interface ProviderRow extends Provider {
  role: RoleName;
}

/** Ce que l'administrateur doit savoir après une action. */
export interface Notice {
  severity: "success" | "error" | "info";
  text: string;
}
