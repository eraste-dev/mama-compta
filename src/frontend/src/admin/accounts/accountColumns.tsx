/** Colonnes de la liste des comptes : numéro masqué, date, état et le bouton qui bloque ou débloque (FR-038). */
import Button from "@mui/material/Button";
import Chip from "@mui/material/Chip";
import type { GridColDef } from "@mui/x-data-grid";
import { ADMIN } from "../../constants/texts";
import { formatDateTime } from "../../services/format";
import type { Account } from "../../types/admin";

interface Handlers {
  disabled: boolean;
  onToggle: (account: Account) => void;
}

/** @param handlers action partagée par toutes les lignes. */
export function accountColumns({ disabled, onToggle }: Handlers): GridColDef<Account>[] {
  return [
    { field: "phoneHint", headerName: ADMIN.colPhone, flex: 1, minWidth: 200 },
    { field: "createdAt", headerName: ADMIN.colCreated, width: 200, type: "dateTime", valueGetter: (_, row) => new Date(row.createdAt),
      valueFormatter: (value: Date) => formatDateTime(value.toISOString()) },
    { field: "blocked", headerName: ADMIN.colAccountState, width: 140,
      valueGetter: (_, row) => (row.blocked ? ADMIN.stateBlocked : ADMIN.stateActive),
      renderCell: ({ row, value }) => <Chip size="small" variant="outlined" color={row.blocked ? "error" : "default"} label={value} /> },
    { field: "actions", headerName: "", width: 140, sortable: false, filterable: false, disableExport: true,
      renderCell: ({ row }) => (
        <Button size="small" color="inherit" disabled={disabled} onClick={() => onToggle(row)}
          aria-label={`${row.blocked ? ADMIN.unblock : ADMIN.block} : ${row.phoneHint}`}>
          {row.blocked ? ADMIN.unblock : ADMIN.block}
        </Button>
      ) },
  ];
}
