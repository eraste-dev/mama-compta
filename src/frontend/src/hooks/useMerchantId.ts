/** L'identifiant de la commerçante de cette session. */
import { useContext } from "react";
import { MerchantContext } from "../components/MerchantProvider";

export function useMerchantId(): string {
  return useContext(MerchantContext);
}
