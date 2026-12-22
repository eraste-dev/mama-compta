/** La liste des conversations et ses gestes : épingler, renommer, supprimer (FR-039). */
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { deleteChat, fetchChats, patchChat } from "../services/chatsApi";
import { useMerchantId } from "./useMerchantId";

export function useChats() {
  const merchantId = useMerchantId();
  const queryClient = useQueryClient();
  const key = ["chats", merchantId];
  const refresh = () => queryClient.invalidateQueries({ queryKey: key });
  const list = useQuery({ queryKey: key, queryFn: () => fetchChats(merchantId) });
  const change = useMutation({
    mutationFn: ({ id, ...fields }: { id: string; title?: string; pinned?: boolean }) =>
      patchChat(merchantId, id, fields),
    onSuccess: refresh,
  });
  const remove = useMutation({ mutationFn: (id: string) => deleteChat(merchantId, id), onSuccess: refresh });

  return { chats: list.data ?? [], isError: list.isError, change, remove };
}
