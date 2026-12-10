/** Actions du tableau des fournisseurs : tester, activer, et le message qui en résulte (FR-028, FR-030). */
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { ADMIN } from "../constants/texts";
import { activateProvider, AdminError, testProvider } from "../services/adminApi";
import type { Notice, ProviderRow } from "../types/admin";

const errors: Record<string, string> = ADMIN.errors;

/** Phrase simple pour une erreur du serveur ; la session expirée est dite à part. */
export const explain = (error: unknown): string => {
  if (error instanceof AdminError && error.status === 401) return ADMIN.errors.session;
  return (error instanceof AdminError && errors[error.code]) || ADMIN.errors.generic;
};

export function useProviderActions(onSessionLost: () => void) {
  const queryClient = useQueryClient();
  const [notice, setNotice] = useState<Notice | null>(null);
  const fail = (error: unknown) => {
    if (error instanceof AdminError && error.status === 401) onSessionLost();
    setNotice({ severity: "error", text: explain(error) });
  };
  const refresh = () => queryClient.invalidateQueries({ queryKey: ["admin"] });

  const test = useMutation({
    mutationFn: (row: ProviderRow) => testProvider(row.role, row.name),
    onSuccess: (result, row) => {
      const text = { ok: `${ADMIN.testOk} (${result.latencyMs} ms)`, unreachable: ADMIN.testUnreachable,
        unexpected: ADMIN.testUnexpected }[result.detail];
      setNotice({ severity: result.ok ? "success" : "error", text: `${row.name} : ${text}` });
      void refresh();
    },
    onError: fail,
  });
  const activate = useMutation({
    mutationFn: ({ row, accepts }: { row: ProviderRow; accepts: boolean }) =>
      activateProvider(row.role, row.name, accepts),
    onSuccess: (_, { row }) => {
      setNotice({ severity: "success", text: `${row.name} ${ADMIN.activated}` });
      void refresh();
    },
    onError: fail,
  });

  return { notice, dismiss: () => setNotice(null), test, activate, isBusy: test.isPending || activate.isPending };
}
