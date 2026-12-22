/**
 * Suivi : l'anneau reste en haut, fixe ; seule la feuille dessous défile (opérations, catégories,
 * produits, rapport). Ainsi le résultat et le choix Semaine / Mois restent toujours visibles (FR-009, FR-011).
 */
import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import CircularProgress from "@mui/material/CircularProgress";
import Typography from "@mui/material/Typography";
import { useRef, useState } from "react";
import { ActivityRing } from "../components/ActivityRing";
import { CategoryTiles } from "../components/CategoryTiles";
import { EntryFeed } from "../components/EntryFeed";
import { ProductBars } from "../components/ProductBars";
import { ReportCard } from "../components/ReportCard";
import { Results } from "../components/Results";
import { ScrollArea } from "../components/ScrollArea";
import { TEXTS } from "../constants/texts";
import { useJournal } from "../hooks/useJournal";
import { useMerchantId } from "../hooks/useMerchantId";
import { useReport } from "../hooks/useReport";
import { useReveal } from "../hooks/useReveal";
import { buildCategories } from "../services/categories";
import type { ReportPeriod } from "../types/api";

const LABELS = { sales: TEXTS.reportSales, purchases: TEXTS.reportPurchases, expenses: TEXTS.reportExpenses };

export function FollowView({ active }: { active: boolean }) {
  const view = useRef<HTMLDivElement>(null);
  useReveal(view, { active });
  const merchantId = useMerchantId();
  const { data, isError } = useJournal(merchantId);
  const [period, setPeriod] = useState<ReportPeriod>("month");
  const report = useReport(merchantId, period).data;
  const categories = report?.hasData ? buildCategories(report, LABELS) : null;

  return (
    // Un seul écran à la fois, même sur ordinateur : une colonne étroite, comme sur un téléphone.
    <Box ref={view} sx={{ display: "flex", flexDirection: "column", flex: 1, minHeight: 0, gap: 2, width: 1, maxWidth: 600, mx: "auto" }}>
      {isError && <Alert severity="error">{TEXTS.loadError}</Alert>}
      {!data && !isError && <CircularProgress />}
      {data && (
        <>
          <Results journal={data} />
          {report && categories && (
            <Box sx={{ flexShrink: 0 }}>
              <ActivityRing categories={categories} result={report.result} period={period} onPeriod={setPeriod} />
            </Box>
          )}
          {/* Feuille arrondie en haut, comme un tiroir : elle occupe la place restante et défile seule. */}
          <Box sx={{ flex: 1, minHeight: 0, mx: { xs: -2, md: -4 }, display: "flex", flexDirection: "column", borderRadius: "24px 24px 0 0",
            bgcolor: "background.paper", boxShadow: "0 -8px 24px rgba(0,0,0,.06)", overflow: "hidden" }}>
            <Box aria-hidden sx={{ alignSelf: "center", flexShrink: 0, mt: 1.5, mb: 1, width: 36, height: 4, borderRadius: 99, bgcolor: "divider" }} />
            <ScrollArea>
              <Box sx={{ display: "flex", flexDirection: "column", gap: 3, px: { xs: 2, md: 4 }, pt: 1, pb: 3 }}>
                <EntryFeed entries={data.entries} />
                {categories && <CategoryTiles categories={categories} />}
                <ProductBars />
                <ReportCard />
                <Typography variant="body2" color="text.secondary">{TEXTS.demoData}</Typography>
              </Box>
            </ScrollArea>
          </Box>
        </>
      )}
    </Box>
  );
}
