/** Vidage des logs d'appels à l'IA : confirmation d'abord, puis suppression et message (FR-044). */
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useConfirm } from "material-ui-confirm";
import { ADMIN } from "../../constants/texts";
import { AdminError, clearActivity } from "../../services/adminApi";
import { explain } from "../shared/explain";
import { useNotify } from "../shared/useNotify";

export function useClearLogs(onSessionLost: () => void) {
  const queryClient = useQueryClient();
  const notify = useNotify();
  const confirm = useConfirm();
  const clear = useMutation({
    mutationFn: clearActivity,
    onSuccess: () => {
      notify({ severity: "success", text: ADMIN.clearLogsDone });
      return queryClient.invalidateQueries({ queryKey: ["admin", "activity"] });
    },
    onError: (error) => {
      if (error instanceof AdminError && error.status === 401) onSessionLost();
      notify({ severity: "error", text: explain(error) });
    },
  });

  /** Un vidage ne se défait pas : on demande d'abord. */
  const ask = async () => {
    const { confirmed } = await confirm({
      title: ADMIN.clearLogsTitle, description: ADMIN.clearLogsBody,
      confirmationText: ADMIN.clearLogs, cancellationText: ADMIN.cancel,
    });
    if (confirmed) clear.mutate();
  };
  return { ask, isBusy: clear.isPending };
}
