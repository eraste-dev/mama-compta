/** Colonnes de la grille d'activité : une ligne par appel à un modèle (FR-044). */
import Chip from "@mui/material/Chip";
import type { GridColDef } from "@mui/x-data-grid";
import { ADMIN } from "../../constants/texts";
import { formatDateTime } from "../../services/format";
import type { ActivityEvent, ActivityResult } from "../../types/admin";
import { formatDuration } from "./activityFormat";

export type ActivityRow = ActivityEvent & { id: string };

const COLOR: Record<ActivityResult, "success" | "error" | "warning" | "default"> = {
  ok: "success", failed: "error", timeout: "warning", bad_format: "warning", canceled: "default",
};

/** Un relais est un appel réussi sur un modèle qui n'est pas le premier de la liste. */
const rankLabel = (rank: number): string => (rank === 0 ? ADMIN.rankMain : `${ADMIN.rankRelay} ${rank}`);

/** Colonnes de la grille. Action, fournisseur et résultat sont des listes : leur filtre propose les valeurs à cocher. */
export const activityColumns = (providers: string[]): GridColDef<ActivityRow>[] => [
  { field: "at", headerName: ADMIN.colWhen, width: 190, type: "dateTime", valueGetter: (_, row) => new Date(row.at),
    valueFormatter: (value: Date) => formatDateTime(value.toISOString()) },
  { field: "action", headerName: ADMIN.colAiAction, width: 170, type: "singleSelect",
    valueOptions: Object.entries(ADMIN.activityActions).map(([value, label]) => ({ value, label })) },
  { field: "provider", headerName: ADMIN.colProvider, width: 150, type: "singleSelect", valueOptions: providers },
  { field: "model", headerName: ADMIN.colModel, flex: 1, minWidth: 160 },
  { field: "rank", headerName: ADMIN.colRank, width: 120, valueGetter: (_, row) => rankLabel(row.rank) },
  { field: "durationMs", headerName: ADMIN.colDuration, width: 110, type: "number",
    valueFormatter: (value: number) => formatDuration(value) },
  { field: "result", headerName: ADMIN.colResult, width: 180, type: "singleSelect",
    valueOptions: Object.entries(ADMIN.activityResults).map(([value, label]) => ({ value, label })),
    renderCell: ({ row }) => <Chip size="small" variant="outlined" color={COLOR[row.result]} label={ADMIN.activityResults[row.result]} /> },
  { field: "intent", headerName: ADMIN.colIntent, width: 160, valueGetter: (_, row) => row.intent ?? "" },
];
