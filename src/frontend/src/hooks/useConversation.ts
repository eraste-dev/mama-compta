/** État de la discussion ; aucune règle métier côté écran. */
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { ANSWERS } from "../constants/texts";
import { sendMessage } from "../services/api";
import { fetchChat } from "../services/chatsApi";
import type { Line, Outgoing, Reply } from "../types/api";

const said = (text: string, doubtful = false): Outgoing => ({ text, doubtful });

const line = (author: Line["author"], text: string, extra: Partial<Line> = {}): Line => ({
  id: crypto.randomUUID(),
  author,
  text,
  at: Date.now(),
  ...extra,
});

/** Un envoi : le message et l'identifiant de sa ligne, affichée tout de suite. */
interface Sending {
  outgoing: Outgoing;
  lineId: string;
}

export function useConversation(merchantId: string) {
  const [lines, setLines] = useState<Line[]>([]);
  const [last, setLast] = useState<Reply | null>(null);
  // Chaque nouvelle discussion a son identifiant ; le serveur la range dès le premier échange (FR-039).
  const [chatId, setChatId] = useState<string>(() => crypto.randomUUID());
  const queryClient = useQueryClient();
  const sending = (text: string, doubtful = false): Sending => ({
    outgoing: said(text, doubtful),
    lineId: crypto.randomUUID(),
  });
  const mutation = useMutation({
    mutationFn: ({ outgoing }: Sending) => sendMessage(merchantId, outgoing, chatId),
    // Le message apparaît dans la discussion dès l'envoi : la saisie se vide, l'attente se voit dans la bulle.
    onMutate: ({ outgoing, lineId }) => {
      setLines((previous) => [...previous, line("merchant", outgoing.text, { id: lineId, pending: true })]);
    },
    onSuccess: (reply, { lineId }) => {
      setLines((previous) => [
        ...previous.map((item) => (item.id === lineId ? { ...item, pending: false } : item)),
        line("assistant", reply.reply),
      ]);
      setLast(reply);
      void queryClient.invalidateQueries({ queryKey: ["journal", merchantId] });
      void queryClient.invalidateQueries({ queryKey: ["chats", merchantId] });
    },
    // Échec : le message quitte la discussion (la saisie est rendue à l'utilisatrice par l'écran).
    onError: (error, { lineId }) => {
      console.error(error);
      setLines((previous) => previous.filter((item) => item.id !== lineId));
    },
  });

  return {
    lines,
    chatId,
    expects: last?.expects ?? "",
    proposal: last?.proposal ?? null,
    isSending: mutation.isPending,
    hasFailed: mutation.isError,
    /** Vide l'écran ; une question en attente (montant, effacement) reçoit « non » (FR-007, FR-019). */
    reset: async () => {
      try {
        if (last?.expects) await mutation.mutateAsync(sending(ANSWERS.no));
      } catch {
        return; // L'erreur est affichée et la question reste visible.
      }
      setLines([]);
      setLast(null);
      setChatId(crypto.randomUUID());
    },
    /** Reprend une conversation rangée : ses échanges reviennent à l'écran, on peut y continuer d'écrire. */
    open: async (id: string) => {
      const past = await fetchChat(merchantId, id);
      setLines(past.map(({ author, text }) => line(author, text)));
      setLast(null);
      setChatId(id);
    },
    /** Retourne false si l'envoi a échoué, pour ne pas effacer la saisie. */
    send: (text: string) => mutation.mutateAsync(sending(text)).then(() => true, () => false),
    /** Comme send, mais rend la réponse pour la dire ; null si l'envoi a échoué. */
    ask: (text: string, doubtful = false) => mutation.mutateAsync(sending(text, doubtful)).catch(() => null),
  };
}

export type Conversation = ReturnType<typeof useConversation>;
