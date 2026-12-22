/** Fournit l'identifiant de la commerçante à toute l'interface (voir services/identity). */
import { createContext, type ReactNode } from "react";
import { DEMO_MERCHANT } from "../constants/texts";

/** Sans fournisseur (tests), c'est la commerçante fictive de démonstration. */
export const MerchantContext = createContext<string>(DEMO_MERCHANT);

export function MerchantProvider({ merchantId, children }: { merchantId: string; children: ReactNode }) {
  return <MerchantContext.Provider value={merchantId}>{children}</MerchantContext.Provider>;
}
