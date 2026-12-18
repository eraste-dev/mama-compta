/** Création de compte, connexion et déconnexion : l'état d'envoi, l'erreur à dire et la suite (FR-037). */
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { AccountError, createAccount, signIn, type AccountErrorCode } from "../services/accountApi";
import { adoptMerchantId, forgetMerchantId, hasAccount, markAccount } from "../services/identity";
import { useMerchantId } from "./useMerchantId";

export interface AccountState {
  signedIn: boolean;
  justCreated: boolean;
  busy: boolean;
  error: AccountErrorCode | null;
  create: (phone: string, password: string) => Promise<void>;
  login: (phone: string, password: string) => Promise<void>;
  logout: () => void;
  clearError: () => void;
}

export function useAccount(): AccountState {
  const merchantId = useMerchantId();
  const queryClient = useQueryClient();
  const [signedIn, setSignedIn] = useState(hasAccount);
  const [justCreated, setJustCreated] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<AccountErrorCode | null>(null);

  /** Lance une demande ; une erreur connue est dite, une autre devient « unknown ». */
  const run = async (action: () => Promise<void>) => {
    setBusy(true);
    setError(null);
    try {
      await action();
    } catch (caught) {
      setError(caught instanceof AccountError ? caught.code : "unknown");
    } finally {
      setBusy(false);
    }
  };

  const create = (phone: string, password: string) =>
    run(async () => {
      await createAccount(merchantId, phone, password);
      markAccount();
      setSignedIn(true);
      setJustCreated(true);
    });

  const login = (phone: string, password: string) =>
    run(async () => {
      const id = await signIn(phone, password);
      if (!adoptMerchantId(id)) throw new AccountError("unknown");
      markAccount();
      queryClient.clear(); // le cache appartenait à l'ancien identifiant
      window.location.reload();
    });

  /** Quitte le compte sur cet appareil : l'identifiant est oublié, le suivant sera un nouveau départ. */
  const logout = () => {
    forgetMerchantId();
    queryClient.clear();
    window.location.reload();
  };

  return { signedIn, justCreated, busy, error, create, login, logout, clearError: () => setError(null) };
}
