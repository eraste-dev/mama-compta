/**
 * Nombre de vocaux qui attendent une vérification (FR-016), pour la cloche et le menu.
 * Même clé que l'écran « Vocaux à vérifier » : une seule lecture partagée, relue toutes les 30 s.
 * Une erreur ne cache rien ici : l'écran concerné affiche la sienne ; le compteur reste à zéro.
 */
import { useQuery } from "@tanstack/react-query";
import { fetchReviews } from "../../services/adminApi";

const REFRESH_MS = 30_000;

export function useReviewCount(): number {
  const { data } = useQuery({
    queryKey: ["admin", "reviews"], queryFn: fetchReviews, retry: false, refetchInterval: REFRESH_MS,
  });
  return data?.length ?? 0;
}
