/** État de la discussion ; aucune règle métier côté écran. */
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { ANSWERS } from "../constants/texts";
import { sendMessage } from "../services/api";
import type { Line, Reply } from "../types/api";

const line = (author: Line["author"], text: string): Line => ({
  id: crypto.randomUUID(),
  author,
  text,
});

export function useConversation(merchantId: string) {
  const [lines, setLines] = useState<Line[]>([]);
  const [last, setLast] = useState<Reply | null>(null);
  const queryClient = useQueryClient();
  const mutation = useMutation({
    mutationFn: (text: string) => sendMessage(merchantId, text),
    onSuccess: (reply, text) => {
      setLines((previous) => [...previous, line("merchant", text), line("assistant", reply.reply)]);
      setLast(reply);
      void queryClient.invalidateQueries({ queryKey: ["journal", merchantId] });
    },
    onError: (error) => console.error(error),
  });

  return {
    lines,
    expects: last?.expects ?? "",
    proposal: last?.proposal ?? null,
    isSending: mutation.isPending,
    hasFailed: mutation.isError,
    /** Vide l'écran ; une question en attente (montant, effacement) reçoit « non » (FR-007, FR-019). */
    reset: async () => {
      try {
        if (last?.expects) await mutation.mutateAsync(ANSWERS.no);
      } catch {
        return; // L'erreur est affichée et la question reste visible.
      }
      setLines([]);
      setLast(null);
    },
    /** Retourne false si l'envoi a échoué, pour ne pas effacer la saisie. */
    send: (text: string) => mutation.mutateAsync(text).then(() => true, () => false),
    /** Comme send, mais rend la réponse pour la dire ; null si l'envoi a échoué. */
    ask: (text: string) => mutation.mutateAsync(text).catch(() => null),
  };
}

export type Conversation = ReturnType<typeof useConversation>;
