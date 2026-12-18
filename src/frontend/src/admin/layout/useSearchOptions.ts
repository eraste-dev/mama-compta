/**
 * Entrées de la recherche globale : les écrans, les fournisseurs et les vocaux à vérifier.
 * Les listes sont lues seulement quand la fenêtre est ouverte (cache partagé avec les écrans).
 */
import { useQuery } from "@tanstack/react-query";
import { ADMIN } from "../../constants/texts";
import { fetchProviders, fetchReviews } from "../../services/adminApi";
import { NAV } from "./navItems";

export interface SearchOption {
  group: string;
  label: string;
  path: string;
}

const MAX_TEXT = 60;

export function useSearchOptions(isOpen: boolean): SearchOption[] {
  const providers = useQuery({ queryKey: ["admin", "providers"], queryFn: fetchProviders, retry: false, enabled: isOpen });
  const reviews = useQuery({ queryKey: ["admin", "reviews"], queryFn: fetchReviews, retry: false, enabled: isOpen });
  return [
    ...NAV.map(({ label, path }) => ({ group: ADMIN.groupPages, label, path })),
    ...(providers.data ?? []).flatMap(({ role, providers: list }) =>
      list.map(({ name }) => ({
        group: ADMIN.groupProviders,
        label: `${name === "rules" ? ADMIN.rulesName : name} · ${role === "llm" ? ADMIN.roleLlm : ADMIN.roleStt}`,
        path: "/fournisseurs",
      }))),
    ...(reviews.data ?? []).map(({ text }) => ({
      group: ADMIN.groupReviews, label: text.length > MAX_TEXT ? `${text.slice(0, MAX_TEXT)}…` : text, path: "/vocaux",
    })),
  ];
}
