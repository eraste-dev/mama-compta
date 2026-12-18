/**
 * Identité sans compte (ADR-006) : le serveur délivre un identifiant aléatoire à la première visite,
 * le navigateur le garde. Perdre le stockage du navigateur fait perdre l'accès aux données : c'est
 * assumé, mais personne d'autre ne peut les lire.
 */
import { DEMO_MERCHANT } from "../constants/texts";
import { merchantSchema } from "../types/api";

const STORAGE_KEY = "mc.merchantId";
const ACCOUNT_KEY = "mc.account";
const WELL_FORMED = /^[a-z0-9-]{1,32}$/;

/** L'identifiant gardé, ou rien s'il manque ou s'il est mal formé (stockage altéré). */
export function storedMerchantId(): string | null {
  const stored = window.localStorage.getItem(STORAGE_KEY);
  return stored && WELL_FORMED.test(stored) ? stored : null;
}

/** Oublie l'identifiant (et le fait d'avoir un compte) : le prochain démarrage en demandera un nouveau. */
export function forgetMerchantId(): void {
  window.localStorage.removeItem(STORAGE_KEY);
  window.localStorage.removeItem(ACCOUNT_KEY);
}

/** Garde l'identifiant retrouvé par une connexion. Retourne faux s'il est mal formé (rien n'est gardé). */
export function adoptMerchantId(id: string): boolean {
  if (!WELL_FORMED.test(id)) return false;
  window.localStorage.setItem(STORAGE_KEY, id);
  return true;
}

/** Cet appareil est-il rattaché à un compte ? Simple repère d'affichage : le serveur seul fait foi. */
export function hasAccount(): boolean {
  return window.localStorage.getItem(ACCOUNT_KEY) === "1";
}

/** Note que cet appareil est rattaché à un compte (créé ou retrouvé). */
export function markAccount(): void {
  window.localStorage.setItem(ACCOUNT_KEY, "1");
}

/**
 * Retourne l'identifiant gardé, ou en demande un au serveur et le garde.
 * Si le serveur est injoignable, retombe sur la commerçante fictive de démonstration, sans rien garder.
 */
export async function ensureMerchantId(): Promise<string> {
  const stored = storedMerchantId();
  if (stored) return stored;
  try {
    // Le serveur exige un type de contenu sur tout POST (protection contre les requêtes d'autres sites).
    const response = await fetch("/api/merchants", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: "{}",
    });
    if (!response.ok) throw new Error(`Réponse ${response.status}`);
    const { merchantId } = merchantSchema.parse(await response.json());
    window.localStorage.setItem(STORAGE_KEY, merchantId);
    return merchantId;
  } catch {
    return DEMO_MERCHANT;
  }
}
