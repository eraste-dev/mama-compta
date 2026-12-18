/**
 * Compte facultatif (FR-037) : créer un compte pour l'identifiant déjà délivré, ou se connecter pour
 * retrouver son identifiant depuis un autre appareil. Le mot de passe n'est ni gardé ni écrit nulle part
 * côté navigateur ; le numéro non plus.
 */
import { merchantSchema } from "../types/api";

/** Refus connus du serveur ; tout le reste est « unknown ». */
export type AccountErrorCode =
  | "invalid_phone" | "weak_password" | "taken" | "has_account" | "bad_credentials" | "locked" | "blocked" | "unknown";

const KNOWN: readonly AccountErrorCode[] = [
  "invalid_phone", "weak_password", "taken", "has_account", "bad_credentials", "locked", "blocked",
];

/** Refus du serveur, avec un code court que l'interface traduit en phrase. */
export class AccountError extends Error {
  constructor(readonly code: AccountErrorCode) {
    super(code);
  }
}

async function post(path: string, body: unknown): Promise<unknown> {
  const response = await fetch(path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  const json: unknown = await response.json().catch(() => ({}));
  if (response.ok) return json;
  const code = (json as { error?: unknown }).error;
  throw new AccountError(KNOWN.find((known) => known === code) ?? "unknown");
}

/** Crée le compte de cette commerçante. Erreur : AccountError. */
export async function createAccount(merchantId: string, phone: string, password: string): Promise<void> {
  await post("/api/accounts", { merchantId, phone, password });
}

/** Retourne l'identifiant lié au numéro et au mot de passe. Erreur : AccountError. */
export async function signIn(phone: string, password: string): Promise<string> {
  const { merchantId } = merchantSchema.parse(await post("/api/accounts/login", { phone, password }));
  return merchantId;
}
