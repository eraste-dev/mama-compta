/** Appels à la gestion des conversations (FR-039) ; toute réponse est validée avant usage. */
import { chatLinesSchema, chatsSchema, type ChatSummary } from "../types/api";

const base = (merchantId: string) => `/api/merchants/${merchantId}/chats`;

async function check(response: Response): Promise<Response> {
  if (!response.ok) throw new Error(`Réponse ${response.status}`);
  return response;
}

/** Les conversations conservées : épinglées d'abord, puis les plus récentes. */
export async function fetchChats(merchantId: string): Promise<ChatSummary[]> {
  const response = await check(await fetch(base(merchantId)));
  return chatsSchema.parse(await response.json()).chats;
}

/** Les échanges d'une conversation, dans l'ordre. */
export async function fetchChat(merchantId: string, chatId: string) {
  const response = await check(await fetch(`${base(merchantId)}/${chatId}`));
  return chatLinesSchema.parse(await response.json()).lines;
}

/** Change le titre et/ou l'épinglage ; un champ absent n'est pas touché. */
export async function patchChat(
  merchantId: string,
  chatId: string,
  change: { title?: string; pinned?: boolean },
): Promise<void> {
  await check(
    await fetch(`${base(merchantId)}/${chatId}`, {
      method: "PATCH",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(change),
    }),
  );
}

/** Supprime la conversation ; le journal comptable n'est pas touché. */
export async function deleteChat(merchantId: string, chatId: string): Promise<void> {
  await check(await fetch(`${base(merchantId)}/${chatId}`, { method: "DELETE" }));
}
