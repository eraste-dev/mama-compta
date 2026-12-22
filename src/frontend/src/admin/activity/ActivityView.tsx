/**
 * Logs : ce qui marche et ce qui ne marche pas dans les appels aux modèles (FR-044).
 * Des métadonnées seulement : jamais le texte d'une commerçante. Se remet à jour seule toutes les 15 secondes.
 */
import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import Button from "@mui/material/Button";
import CircularProgress from "@mui/material/CircularProgress";
import DeleteSweepOutlined from "@mui/icons-material/DeleteSweepOutlined";
import Typography from "@mui/material/Typography";
import { useQuery } from "@tanstack/react-query";
import { useMemo } from "react";;
import { ADMIN } from "../../constants/texts";
import { fetchActivity } from "../../services/adminApi";
import { AdminGrid } from "../shared/AdminGrid";
import { activityColumns, type ActivityRow } from "./activityColumns";
import { useClearLogs } from "./useClearLogs";

const REFRESH_MS = 15_000;

export function ActivityView({ onSessionLost }: { onSessionLost: () => void }) {
  const { data, isError } = useQuery({
    queryKey: ["admin", "activity"],
    queryFn: fetchActivity,
    refetchInterval: REFRESH_MS,
    retry: false,
  });
  const clearing = useClearLogs(onSessionLost);
  if (isError) onSessionLost();
  const rows = useMemo<ActivityRow[]>(
    () => (data?.events ?? []).map((event, index) => ({ ...event, id: `${event.at}-${index}` })), [data],
  );
  // Les filtres sont dans la grille (icône « filtres », ou le menu de chaque colonne) : ils s'appliquent aux appels lus
  // et survivent au rafraîchissement automatique. Les fournisseurs proposés sont ceux des appels lus.
  const columns = useMemo(() => activityColumns([...new Set(rows.map((row) => row.provider))].sort()), [rows]);

  return (
    <Box sx={{ display: "flex", flexDirection: "column", gap: 3, maxWidth: 1200 }}>
      <Box sx={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start", gap: 2 }}>
        <Box>
          <Typography component="h2" variant="h6">{ADMIN.activityTitle}</Typography>
          <Typography color="text.secondary" sx={{ mt: 0.5 }}>{ADMIN.activityHint}</Typography>
        </Box>
        <Button variant="outlined" color="error" startIcon={<DeleteSweepOutlined />} disabled={clearing.isBusy || !data}
          onClick={() => void clearing.ask()} sx={{ flexShrink: 0 }}>
          {ADMIN.clearLogs}
        </Button>
      </Box>
      {isError && <Alert severity="error">{ADMIN.errors.generic}</Alert>}
      {!data && !isError && <CircularProgress aria-label={ADMIN.loading} />}
      {data && (
        <>
          <AdminGrid rows={rows} columns={columns} aria-label={ADMIN.activityTitle}
            initialState={{ pagination: { paginationModel: { pageSize: 25 } } }}
            localeText={{ noRowsLabel: ADMIN.activityEmpty }} />
          <Typography variant="caption" color="text.secondary">{ADMIN.activityRefresh}</Typography>
        </>
      )}
    </Box>
  );
}
