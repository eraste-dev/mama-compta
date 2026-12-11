/** Actions de la file de revue : corriger ou rejeter un vocal, et le message qui en résulte (FR-016, FR-021). */
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { AdminError, rejectReview, resolveReview } from "../../services/adminApi";
import type { Notice } from "../../types/admin";
import { explain } from "../shared/explain";

export function useReviewActions(onSessionLost: () => void) {
  const queryClient = useQueryClient();
  const [notice, setNotice] = useState<Notice | null>(null);
  const settle = () => queryClient.invalidateQueries({ queryKey: ["admin", "reviews"] });
  const fail = (error: unknown) => {
    if (error instanceof AdminError && error.status === 401) onSessionLost();
    setNotice({ severity: "error", text: explain(error) });
    // Un vocal déjà traité ou disparu : la liste doit se remettre à jour.
    void settle();
  };
  const done = () => {
    setNotice(null);
    void settle();
  };

  const resolve = useMutation({
    mutationFn: ({ id, text }: { id: string; text: string }) => resolveReview(id, text),
    onSuccess: done,
    onError: fail,
  });
  const reject = useMutation({ mutationFn: (id: string) => rejectReview(id), onSuccess: done, onError: fail });

  return { notice, resolve, reject, isBusy: resolve.isPending || reject.isPending };
}
