/** Fournisseurs d'IA : voir, tester, activer (FR-028, FR-030). Présenté comme la liste de Docker. */
import SearchRounded from "@mui/icons-material/SearchRounded";
import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import CircularProgress from "@mui/material/CircularProgress";
import FormControlLabel from "@mui/material/FormControlLabel";
import InputAdornment from "@mui/material/InputAdornment";
import Paper from "@mui/material/Paper";
import Switch from "@mui/material/Switch";
import Table from "@mui/material/Table";
import TableBody from "@mui/material/TableBody";
import TableCell from "@mui/material/TableCell";
import TableContainer from "@mui/material/TableContainer";
import TableHead from "@mui/material/TableHead";
import TableRow from "@mui/material/TableRow";
import TextField from "@mui/material/TextField";
import Typography from "@mui/material/Typography";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { ADMIN } from "../../constants/texts";
import { fetchProviders } from "../../services/adminApi";
import type { ProviderRow, RoleView } from "../../types/admin";
import { ConfirmExternalDialog } from "./ConfirmExternalDialog";
import { ProviderRowView } from "./ProviderRowView";
import { useProviderActions } from "./useProviderActions";

const COLUMNS = ["", ADMIN.colName, ADMIN.colRole, ADMIN.colModel, ADMIN.colHost, ADMIN.colData, ADMIN.colTest, ADMIN.colActions];

const flatten = (roles: RoleView[]): ProviderRow[] =>
  roles.flatMap(({ role, providers }) => providers.map((provider) => ({ ...provider, role })));

/** Un encadré par rôle : qui est actif maintenant. */
function ActivePanel({ title, active }: { title: string; active: string }) {
  return (
    <Paper variant="outlined" sx={{ p: 2, flex: 1, minWidth: 220 }}>
      <Typography variant="body2" color="text.secondary">{title}</Typography>
      <Typography variant="h2" sx={{ mt: 0.5 }}>{active === "rules" ? ADMIN.rulesName : active}</Typography>
    </Paper>
  );
}

export function ProvidersView({ onSessionLost }: { onSessionLost: () => void }) {
  const { data, isError } = useQuery({ queryKey: ["admin", "providers"], queryFn: fetchProviders, retry: false });
  const actions = useProviderActions(onSessionLost);
  const [search, setSearch] = useState("");
  const [onlyActive, setOnlyActive] = useState(false);
  const [pending, setPending] = useState<ProviderRow | null>(null);

  if (isError) onSessionLost();
  const rows = flatten(data ?? []).filter(
    (row) => (!onlyActive || row.active) && `${row.name} ${row.model} ${row.host}`.toLowerCase().includes(search.trim().toLowerCase()),
  );
  const activate = (row: ProviderRow) => (row.externalData ? setPending(row) : actions.activate.mutate({ row, accepts: false }));

  return (
    <Box sx={{ display: "flex", flexDirection: "column", gap: 3, maxWidth: 1200 }}>
      <Box>
        <Typography component="h1" variant="h1">{ADMIN.providersTitle}</Typography>
        <Typography color="text.secondary" sx={{ mt: 0.5 }}>{ADMIN.providersHint}</Typography>
      </Box>
      <Box sx={{ display: "flex", gap: 2, flexWrap: "wrap" }}>
        {data?.map((role) => (
          <ActivePanel key={role.role} title={role.role === "llm" ? ADMIN.roleLlm : ADMIN.roleStt} active={role.active} />
        ))}
      </Box>
      <Box aria-live="polite">
        {actions.notice && (
          <Alert severity={actions.notice.severity} onClose={actions.dismiss}>{actions.notice.text}</Alert>
        )}
        {isError && <Alert severity="error">{ADMIN.errors.generic}</Alert>}
      </Box>
      <Box sx={{ display: "flex", alignItems: "center", gap: 2, flexWrap: "wrap" }}>
        <TextField size="small" value={search} onChange={(event) => setSearch(event.target.value)}
          placeholder={ADMIN.search} sx={{ minWidth: 280 }}
          slotProps={{ htmlInput: { "aria-label": ADMIN.searchLabel },
            input: { startAdornment: <InputAdornment position="start"><SearchRounded fontSize="small" /></InputAdornment> } }} />
        <FormControlLabel label={ADMIN.onlyActive} control={<Switch checked={onlyActive}
          onChange={(event) => setOnlyActive(event.target.checked)} />} />
      </Box>
      {!data && !isError && <CircularProgress aria-label={ADMIN.loading} />}
      {data && (
        <TableContainer>
          <Table size="medium">
            <TableHead>
              <TableRow>{COLUMNS.map((name, i) => <TableCell key={i} align={i === 7 ? "right" : "left"}>{name}</TableCell>)}</TableRow>
            </TableHead>
            <TableBody>
              {rows.map((row) => (
                <ProviderRowView key={`${row.role}/${row.name}`} row={row} isBusy={actions.isBusy}
                  onTest={() => actions.test.mutate(row)} onActivate={() => activate(row)} />
              ))}
              {rows.length === 0 && (
                <TableRow><TableCell colSpan={COLUMNS.length} align="center">{ADMIN.noMatch}</TableCell></TableRow>
              )}
            </TableBody>
          </Table>
        </TableContainer>
      )}
      <ConfirmExternalDialog isOpen={pending !== null} onCancel={() => setPending(null)}
        onConfirm={() => {
          if (pending) actions.activate.mutate({ row: pending, accepts: true });
          setPending(null);
        }} />
    </Box>
  );
}
