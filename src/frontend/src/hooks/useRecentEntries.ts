/** Opérations notées, les plus récentes d'abord, filtrées par nom ou libellé. */
import { DEMO_MERCHANT, KIND_NAMES } from "../constants/texts";
import { useJournal } from "./useJournal";

export function useRecentEntries(query = "", limit = 12) {
  const { data, isError } = useJournal(DEMO_MERCHANT);
  const wanted = query.trim().toLowerCase();
  const entries = [...(data?.entries ?? [])]
    .reverse()
    .filter((entry) => `${KIND_NAMES[entry.kind]} ${entry.label}`.toLowerCase().includes(wanted))
    .slice(0, limit);
  return { entries, isError };
}
