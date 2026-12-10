/** Journal d'une commerçante (FR-009, FR-011). */
import { useQuery } from "@tanstack/react-query";
import { fetchJournal } from "../services/api";

export function useJournal(merchantId: string) {
  return useQuery({ queryKey: ["journal", merchantId], queryFn: () => fetchJournal(merchantId) });
}
