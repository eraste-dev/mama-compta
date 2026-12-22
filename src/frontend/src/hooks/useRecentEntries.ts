/** Opérations notées, les plus récentes d'abord, filtrées par nom ou libellé. */
import { KIND_NAMES } from "../constants/texts";
import { useJournal } from "./useJournal";
import { useMerchantId } from "./useMerchantId";

export function useRecentEntries(query = "", limit = 12) {
  const { data, isError } = useJournal(useMerchantId());
  const wanted = query.trim().toLowerCase();
  const entries = [...(data?.entries ?? [])]
    .reverse()
    .filter((entry) => `${KIND_NAMES[entry.kind]} ${entry.label}`.toLowerCase().includes(wanted))
    .slice(0, limit);
  return { entries, isError };
}
