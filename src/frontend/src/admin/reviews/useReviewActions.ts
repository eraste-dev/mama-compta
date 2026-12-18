/** Actions de la file de revue : corriger ou rejeter un vocal, et le message qui en résulte (FR-016, FR-021). */
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { AdminError, rejectReview, resolveReview } from "../../services/adminApi";
import { explain } from "../shared/explain";
import { useNotify } from "../shared/useNotify";

export function useReviewActions(onSessionLost: () => void) {
  const queryClient = useQueryClient();
  const notify = useNotify();
  const settle = () => queryClient.invalidateQueries({ queryKey: ["admin", "reviews"] });
  const fail = (error: unknown) => {
    if (error instanceof AdminError && error.status === 401) onSessionLost();
    notify({ severity: "error", text: explain(error) });
    // Un vocal déjà traité ou disparu : la liste doit se remettre à jour.
    void settle();
  };

  const resolve = useMutation({
    mutationFn: ({ id, text }: { id: string; text: string }) => resolveReview(id, text),
    onSuccess: settle,
    onError: fail,
  });
  const reject = useMutation({ mutationFn: (id: string) => rejectReview(id), onSuccess: settle, onError: fail });

  return { resolve, reject, isBusy: resolve.isPending || reject.isPending };
}
