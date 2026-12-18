/** Journal des modifications : qui, quoi, quand (FR-031). Lecture seule, triable et exportable. */
import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import Chip from "@mui/material/Chip";
import CircularProgress from "@mui/material/CircularProgress";
import Typography from "@mui/material/Typography";
import type { GridColDef } from "@mui/x-data-grid";
import { useQuery } from "@tanstack/react-query";
import { useMemo } from "react";
import { ADMIN } from "../../constants/texts";
import { fetchEvents } from "../../services/adminApi";
import { formatDateTime } from "../../services/format";
import type { AuditEvent } from "../../types/admin";
import { AdminGrid } from "../shared/AdminGrid";

type Row = AuditEvent & { id: string };

const COLOR = { ok: "success", failed: "error", refused: "warning" } as const;

/** « Activation · LLM · local → online » ou « Test · LOCAL ». */
const describe = (event: AuditEvent): string => {
  const target = event.from && event.to && event.from !== event.to ? `${event.from} → ${event.to}` : (event.to ?? "");
  return [ADMIN.actions[event.action], event.role?.toUpperCase(), target].filter(Boolean).join(" · ");
};

const COLUMNS: GridColDef<Row>[] = [
  { field: "at", headerName: ADMIN.colWhen, width: 200, type: "dateTime", valueGetter: (_, row) => new Date(row.at),
    valueFormatter: (value: Date) => formatDateTime(value.toISOString()) },
  { field: "actor", headerName: ADMIN.colWho, width: 160 },
  { field: "what", headerName: ADMIN.colWhat, flex: 1, minWidth: 240, valueGetter: (_, row) => describe(row) },
  { field: "result", headerName: ADMIN.colResult, width: 140, valueGetter: (_, row) => ADMIN.results[row.result],
    renderCell: ({ row, value }) => <Chip size="small" variant="outlined" color={COLOR[row.result]} label={value} /> },
];

export function AuditView({ onSessionLost }: { onSessionLost: () => void }) {
  const { data, isError } = useQuery({ queryKey: ["admin", "events"], queryFn: fetchEvents, retry: false });
  if (isError) onSessionLost();
  const rows = useMemo<Row[]>(() => (data ?? []).map((event, index) => ({ ...event, id: `${event.at}-${index}` })), [data]);

  return (
    <Box sx={{ display: "flex", flexDirection: "column", gap: 3, maxWidth: 1200 }}>
      <Box>
        <Typography component="h1" variant="h1">{ADMIN.auditTitle}</Typography>
        <Typography color="text.secondary" sx={{ mt: 0.5 }}>{ADMIN.auditHint}</Typography>
      </Box>
      {isError && <Alert severity="error">{ADMIN.errors.generic}</Alert>}
      {!data && !isError && <CircularProgress aria-label={ADMIN.loading} />}
      {data && (
        <AdminGrid rows={rows} columns={COLUMNS} aria-label={ADMIN.auditTitle}
          initialState={{ sorting: { sortModel: [{ field: "at", sort: "desc" }] }, pagination: { paginationModel: { pageSize: 25 } } }}
          localeText={{ noRowsLabel: ADMIN.auditEmpty }} />
      )}
    </Box>
  );
}
