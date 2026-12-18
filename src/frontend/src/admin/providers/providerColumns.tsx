/** Colonnes du tableau des fournisseurs (FR-028, FR-030) : définition seule, aucune donnée ici. */
import CheckRounded from "@mui/icons-material/CheckRounded";
import PlayArrowRounded from "@mui/icons-material/PlayArrowRounded";
import Box from "@mui/material/Box";
import Chip from "@mui/material/Chip";
import IconButton from "@mui/material/IconButton";
import Tooltip from "@mui/material/Tooltip";
import type { GridColDef } from "@mui/x-data-grid";
import { ADMIN } from "../../constants/texts";
import { formatTime } from "../../services/format";
import type { ProviderRow } from "../../types/admin";

const ROLE_NAMES = { llm: ADMIN.roleLlm, stt: ADMIN.roleStt };
const isRules = (row: ProviderRow) => row.name === "rules";
const displayName = (row: ProviderRow) => (isRules(row) ? ADMIN.rulesName : row.name);

/** Texte de la colonne « Dernier test » ; sert aussi au tri, au filtre et à l'export. */
const testLabel = (row: ProviderRow) =>
  row.keyMissing ? ADMIN.keyMissing : isRules(row) ? ADMIN.noTestNeeded : row.testedAt ? formatTime(row.testedAt) : ADMIN.notTested;

/** Pastille d'état comme dans Docker : pleine et verte quand le fournisseur est actif. */
function StatusDot({ row }: { row: ProviderRow }) {
  const color = row.keyMissing ? "warning.main" : "success.main";
  return (
    <Box role="img" aria-label={row.active ? ADMIN.activeNow : ""}
      sx={{ width: 12, height: 12, borderRadius: "50%", border: 2, borderColor: row.active ? color : "text.disabled",
        bgcolor: row.active ? color : "transparent" }} />
  );
}

interface Handlers {
  isBusy: boolean;
  onTest: (row: ProviderRow) => void;
  onActivate: (row: ProviderRow) => void;
}

/** Les deux actions d'une ligne ; « Activer » reste grisé tant que le test n'a pas réussi. */
function RowActions({ row, isBusy, onTest, onActivate }: Handlers & { row: ProviderRow }) {
  const canActivate = !row.active && !row.keyMissing && (isRules(row) || row.testedAt !== null);
  const hint = canActivate || row.active ? ADMIN.activate : row.keyMissing ? ADMIN.keyMissing : ADMIN.testFirst;
  return (
    <>
      {!isRules(row) && (
        <Tooltip title={row.keyMissing ? ADMIN.keyMissing : ADMIN.test}>
          <span>
            <IconButton color="primary" aria-label={`${ADMIN.test} ${row.name}`} disabled={isBusy || row.keyMissing}
              onClick={() => onTest(row)}><PlayArrowRounded /></IconButton>
          </span>
        </Tooltip>
      )}
      <Tooltip title={hint}>
        <span>
          <IconButton color="success" aria-label={`${ADMIN.activate} ${displayName(row)}`}
            disabled={isBusy || !canActivate} onClick={() => onActivate(row)}><CheckRounded /></IconButton>
        </span>
      </Tooltip>
    </>
  );
}

/** @param handlers actions et état « occupé » partagés par toutes les lignes. */
export function providerColumns(handlers: Handlers): GridColDef<ProviderRow>[] {
  return [
    { field: "active", headerName: ADMIN.status, width: 80, type: "boolean",
      renderCell: ({ row }) => <StatusDot row={row} /> },
    { field: "name", headerName: ADMIN.colName, flex: 1, minWidth: 140, valueGetter: (_, row) => displayName(row) },
    { field: "role", headerName: ADMIN.colRole, width: 150, valueGetter: (_, row) => ROLE_NAMES[row.role] },
    { field: "model", headerName: ADMIN.colModel, flex: 1, minWidth: 140, valueGetter: (_, row) => row.model || "—" },
    { field: "host", headerName: ADMIN.colHost, flex: 1, minWidth: 140, valueGetter: (_, row) => row.host || "—" },
    { field: "externalData", headerName: ADMIN.colData, width: 200,
      valueGetter: (_, row) => (row.externalData ? ADMIN.dataExternal : ADMIN.dataLocal),
      renderCell: ({ row, value }) => (
        <Chip size="small" variant="outlined" color={row.externalData ? "warning" : "default"} label={value} />
      ) },
    { field: "testedAt", headerName: ADMIN.colTest, width: 160, valueGetter: (_, row) => testLabel(row) },
    { field: "actions", headerName: ADMIN.colActions, width: 130, sortable: false, filterable: false, disableExport: true,
      align: "right", headerAlign: "right",
      renderCell: ({ row }) => <RowActions row={row} {...handlers} /> },
  ];
}
