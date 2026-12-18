/** Fournisseurs d'IA : voir, tester, activer (FR-028, FR-030). Présenté comme la liste de Docker. */
import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import CircularProgress from "@mui/material/CircularProgress";
import FormControlLabel from "@mui/material/FormControlLabel";
import Paper from "@mui/material/Paper";
import Switch from "@mui/material/Switch";
import Typography from "@mui/material/Typography";
import { useQuery } from "@tanstack/react-query";
import { useConfirm } from "material-ui-confirm";
import { useMemo, useState } from "react";
import { ADMIN } from "../../constants/texts";
import { fetchProviders } from "../../services/adminApi";
import type { ProviderRow, RoleView } from "../../types/admin";
import { AdminGrid } from "../shared/AdminGrid";
import { providerColumns } from "./providerColumns";
import { useProviderActions } from "./useProviderActions";

const flatten = (roles: RoleView[]): ProviderRow[] =>
  roles.flatMap(({ role, providers }) => providers.map((provider) => ({ ...provider, role })));

/** Une carte douce par rôle : qui est actif maintenant, avec le point d'état vert de la signature. */
function ActivePanel({ title, active }: { title: string; active: string }) {
  return (
    <Paper variant="outlined" sx={{ p: 2.5, flex: 1, minWidth: 220 }}>
      <Typography variant="body2" color="text.secondary">{title}</Typography>
      <Box sx={{ mt: 1, display: "flex", alignItems: "center", gap: 1 }}>
        <Box role="img" aria-label={ADMIN.activeLabel} sx={{ width: 8, height: 8, borderRadius: "50%", bgcolor: "success.main" }} />
        <Typography variant="h2">{active === "rules" ? ADMIN.rulesName : active}</Typography>
      </Box>
    </Paper>
  );
}

export function ProvidersView({ onSessionLost }: { onSessionLost: () => void }) {
  const { data, isError } = useQuery({ queryKey: ["admin", "providers"], queryFn: fetchProviders, retry: false });
  const actions = useProviderActions(onSessionLost);
  const confirm = useConfirm();
  const [onlyActive, setOnlyActive] = useState(false);

  if (isError) onSessionLost();
  const rows = useMemo(() => flatten(data ?? []).filter((row) => !onlyActive || row.active), [data, onlyActive]);

  /** Un fournisseur en ligne ne s'active qu'après un accord coché (NFR-007, FR-030). */
  const activate = async (row: ProviderRow) => {
    if (row.externalData) {
      const { confirmed } = await confirm({
        title: ADMIN.confirmTitle, description: ADMIN.confirmBody, acknowledgement: ADMIN.confirmCheck,
        confirmationText: ADMIN.confirm, cancellationText: ADMIN.cancel,
      });
      if (!confirmed) return;
    }
    actions.activate.mutate({ row, accepts: row.externalData });
  };
  const columns = useMemo(
    () => providerColumns({ isBusy: actions.isBusy, onTest: (row) => actions.test.mutate(row), onActivate: (row) => void activate(row) }),
    // eslint-disable-next-line react-hooks/exhaustive-deps -- activate/mutate sont stables à l'usage
    [actions.isBusy],
  );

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
      {isError && <Alert severity="error">{ADMIN.errors.generic}</Alert>}
      <FormControlLabel label={ADMIN.onlyActive} control={<Switch checked={onlyActive}
        onChange={(event) => setOnlyActive(event.target.checked)} />} />
      {!data && !isError && <CircularProgress aria-label={ADMIN.loading} />}
      {data && (
        <AdminGrid rows={rows} columns={columns} getRowId={(row: ProviderRow) => `${row.role}/${row.name}`}
          localeText={{ noRowsLabel: ADMIN.noMatch }} aria-label={ADMIN.providersTitle} />
      )}
    </Box>
  );
}
