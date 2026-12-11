/** Une ligne du tableau : état, identité du fournisseur et ses deux actions (FR-028, FR-030). */
import CheckRounded from "@mui/icons-material/CheckRounded";
import PlayArrowRounded from "@mui/icons-material/PlayArrowRounded";
import Box from "@mui/material/Box";
import Chip from "@mui/material/Chip";
import IconButton from "@mui/material/IconButton";
import TableCell from "@mui/material/TableCell";
import TableRow from "@mui/material/TableRow";
import Tooltip from "@mui/material/Tooltip";
import { ADMIN } from "../../constants/texts";
import type { ProviderRow } from "../../types/admin";

const ROLE_NAMES = { llm: ADMIN.roleLlm, stt: ADMIN.roleStt };
const isRules = (row: ProviderRow) => row.name === "rules";

interface Props {
  row: ProviderRow;
  isBusy: boolean;
  onTest: () => void;
  onActivate: () => void;
}

/** Pastille d'état comme dans Docker : pleine et verte quand le fournisseur est actif. */
function StatusDot({ row }: { row: ProviderRow }) {
  const color = row.keyMissing ? "warning.main" : "success.main";
  return (
    <Box role="img" aria-label={row.active ? ADMIN.activeNow : ""}
      sx={{ width: 12, height: 12, borderRadius: "50%", border: 2, borderColor: row.active ? color : "text.disabled",
        bgcolor: row.active ? color : "transparent" }} />
  );
}

export function ProviderRowView({ row, isBusy, onTest, onActivate }: Props) {
  const canActivate = !row.active && !row.keyMissing && (isRules(row) || row.testedAt !== null);
  const activateHint = canActivate || row.active ? ADMIN.activate : row.keyMissing ? ADMIN.keyMissing : ADMIN.testFirst;
  return (
    <TableRow hover>
      <TableCell padding="checkbox" sx={{ pl: 2 }}><StatusDot row={row} /></TableCell>
      <TableCell sx={{ fontWeight: 600 }}>{isRules(row) ? ADMIN.rulesName : row.name}</TableCell>
      <TableCell>{ROLE_NAMES[row.role]}</TableCell>
      <TableCell>{row.model || "—"}</TableCell>
      <TableCell>{row.host || "—"}</TableCell>
      <TableCell>
        <Chip size="small" variant="outlined" color={row.externalData ? "warning" : "default"}
          label={row.externalData ? ADMIN.dataExternal : ADMIN.dataLocal} />
      </TableCell>
      <TableCell>
        {row.keyMissing ? ADMIN.keyMissing : isRules(row) ? ADMIN.noTestNeeded : row.testedAt ? new Date(row.testedAt).toLocaleTimeString("fr-FR") : ADMIN.notTested}
      </TableCell>
      <TableCell align="right" sx={{ whiteSpace: "nowrap" }}>
        {!isRules(row) && (
          <Tooltip title={row.keyMissing ? ADMIN.keyMissing : ADMIN.test}>
            <span>
              <IconButton color="primary" aria-label={`${ADMIN.test} ${row.name}`} disabled={isBusy || row.keyMissing}
                onClick={onTest}><PlayArrowRounded /></IconButton>
            </span>
          </Tooltip>
        )}
        <Tooltip title={activateHint}>
          <span>
            <IconButton color="success" aria-label={`${ADMIN.activate} ${isRules(row) ? ADMIN.rulesName : row.name}`}
              disabled={isBusy || !canActivate} onClick={onActivate}><CheckRounded /></IconButton>
          </span>
        </Tooltip>
      </TableCell>
    </TableRow>
  );
}
