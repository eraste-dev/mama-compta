/**
 * Rapport d'activité : chiffres du mois ou de la semaine, marge par produit, observations
 * et téléchargement du journal en CSV (FR-040, FR-041, FR-022). Tout est calculé par le serveur.
 */
import FileDownloadOutlined from "@mui/icons-material/FileDownloadOutlined";
import Box from "@mui/material/Box";
import Button from "@mui/material/Button";
import CircularProgress from "@mui/material/CircularProgress";
import ToggleButton from "@mui/material/ToggleButton";
import ToggleButtonGroup from "@mui/material/ToggleButtonGroup";
import Typography from "@mui/material/Typography";
import { useState } from "react";
import { TEXTS } from "../constants/texts";
import { useMerchantId } from "../hooks/useMerchantId";
import { useReport } from "../hooks/useReport";
import { exportCsvUrl, exportPdfUrl } from "../services/api";
import { formatFrancs } from "../services/format";
import type { Report, ReportPeriod } from "../types/api";

function Figure({ label, amount }: { label: string; amount: number }) {
  return (
    <Box sx={{ display: "flex", justifyContent: "space-between", gap: 2 }}>
      <Typography>{label}</Typography>
      <Typography sx={{ fontWeight: 700, fontVariantNumeric: "tabular-nums" }}>{formatFrancs(amount)}</Typography>
    </Box>
  );
}

function Products({ report }: { report: Report }) {
  return (
    <Box sx={{ display: "flex", flexDirection: "column", gap: 1 }}>
      <Typography component="h4" variant="subtitle1">{TEXTS.reportProducts}</Typography>
      {report.products.map((p) => (
        <Box key={p.label} sx={{ display: "flex", justifyContent: "space-between", gap: 2 }}>
          <Typography>{p.label}</Typography>
          <Typography color={p.marginKnown && p.margin < 0 ? "error" : "text.primary"} sx={{ fontVariantNumeric: "tabular-nums" }}>
            {p.marginKnown ? `${TEXTS.reportMargin} ${formatFrancs(p.margin)}` : `${formatFrancs(p.sales)} · ${TEXTS.reportMarginUnknown}`}
          </Typography>
        </Box>
      ))}
    </Box>
  );
}

export function ReportCard() {
  const merchantId = useMerchantId();
  const [period, setPeriod] = useState<ReportPeriod>("month");
  const { data, isError } = useReport(merchantId, period);

  return (
    <Box data-reveal sx={{ p: 2.5, borderRadius: "24px", bgcolor: "background.paper", display: "flex", flexDirection: "column", gap: 2 }}>
      <Box sx={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: 1, flexWrap: "wrap" }}>
        <Typography component="h3" variant="h6">{TEXTS.reportTitle}</Typography>
        <ToggleButtonGroup exclusive size="small" value={period} onChange={(_, next: ReportPeriod | null) => next && setPeriod(next)}>
          <ToggleButton value="month">{TEXTS.reportMonth}</ToggleButton>
          <ToggleButton value="week">{TEXTS.reportWeek}</ToggleButton>
        </ToggleButtonGroup>
      </Box>
      {!data && !isError && <CircularProgress size={28} aria-label={TEXTS.thinking} sx={{ alignSelf: "center" }} />}
      {isError && <Typography color="error">{TEXTS.reportError}</Typography>}
      {data && !data.hasData && <Typography color="text.secondary">{TEXTS.reportNothing}</Typography>}
      {data?.hasData && (
        <>
          <Figure label={TEXTS.reportSales} amount={data.sales} />
          <Figure label={TEXTS.reportPurchases} amount={data.purchases} />
          <Figure label={TEXTS.reportExpenses} amount={data.expenses} />
          <Figure label={TEXTS.reportResult} amount={data.result} />
          <Products report={data} />
          {data.observations.map((text) => <Typography key={text} variant="body2">{text}</Typography>)}
        </>
      )}
      <Box sx={{ display: "flex", gap: 1, flexWrap: "wrap" }}>
        <Button variant="outlined" startIcon={<FileDownloadOutlined />} href={exportPdfUrl(merchantId, period)} download="rapport.pdf"
          sx={{ minHeight: 48 }}>
          {TEXTS.reportExportPdf}
        </Button>
        <Button variant="outlined" startIcon={<FileDownloadOutlined />} href={exportCsvUrl(merchantId, period)} download="journal.csv"
          sx={{ minHeight: 48 }}>
          {TEXTS.reportExport}
        </Button>
      </Box>
      <Typography variant="caption" color="text.secondary">{TEXTS.reportNotice}</Typography>
    </Box>
  );
}
