/** Rapport d'activité d'une période (FR-040). */
import { useQuery } from "@tanstack/react-query";
import { fetchReport } from "../services/api";
import type { ReportPeriod } from "../types/api";

export function useReport(merchantId: string, period: ReportPeriod) {
  return useQuery({ queryKey: ["report", merchantId, period], queryFn: () => fetchReport(merchantId, period) });
}
