/** Blocage et déblocage d'un compte, et le message qui en résulte (FR-038). */
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { AdminError, setAccountBlocked } from "../../services/adminApi";
import { ADMIN } from "../../constants/texts";
import { explain } from "../shared/explain";
import { useNotify } from "../shared/useNotify";

export function useAccountActions(onSessionLost: () => void) {
  const queryClient = useQueryClient();
  const notify = useNotify();
  const toggle = useMutation({
    mutationFn: ({ ref, blocked }: { ref: string; blocked: boolean }) => setAccountBlocked(ref, blocked),
    onSuccess: (accounts, { blocked }) => {
      queryClient.setQueryData(["admin", "accounts"], accounts);
      notify({ severity: "success", text: blocked ? ADMIN.blocked : ADMIN.unblocked });
    },
    onError: (error) => {
      if (error instanceof AdminError && error.status === 401) onSessionLost();
      notify({ severity: "error", text: explain(error) });
      void queryClient.invalidateQueries({ queryKey: ["admin", "accounts"] });
    },
  });
  return { toggle, isBusy: toggle.isPending };
}
