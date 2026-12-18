/**
 * Cache des données de l'API (TanStack Query). Il évite de rappeler le serveur à chaque écran, sur
 * des données précises : le journal d'une commerçante. La vérité reste dans la base ; le cache est
 * une copie jetable, invalidée après chaque message (voir hooks/useConversation).
 */
import { QueryClient } from "@tanstack/react-query";

/** Une copie reste fraîche 30 s, puis est rafraîchie au prochain usage ; gardée 5 min sans usage. */
const FRESH_FOR_MS = 30_000;
const KEPT_FOR_MS = 5 * 60_000;

export function createQueryClient(): QueryClient {
  return new QueryClient({
    defaultOptions: { queries: { staleTime: FRESH_FOR_MS, gcTime: KEPT_FOR_MS, retry: 1, refetchOnWindowFocus: false } },
  });
}
