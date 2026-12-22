/** Comptes : qui a créé un compte, numéro masqué, et de quoi bloquer ou débloquer (FR-038). */
import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import CircularProgress from "@mui/material/CircularProgress";
import Typography from "@mui/material/Typography";
import { useQuery } from "@tanstack/react-query";
import { useConfirm } from "material-ui-confirm";
import { useMemo } from "react";
import { ADMIN } from "../../constants/texts";
import { fetchAccounts } from "../../services/adminApi";
import type { Account } from "../../types/admin";
import { AdminGrid } from "../shared/AdminGrid";
import { accountColumns } from "./accountColumns";
import { useAccountActions } from "./useAccountActions";

export function AccountsView({ onSessionLost }: { onSessionLost: () => void }) {
  const { data, isError } = useQuery({ queryKey: ["admin", "accounts"], queryFn: fetchAccounts, retry: false });
  const actions = useAccountActions(onSessionLost);
  const confirm = useConfirm();
  if (isError) onSessionLost();

  /** Bloquer coupe l'accès d'une personne : on demande d'abord. Débloquer ne risque rien. */
  const toggle = async (account: Account) => {
    if (!account.blocked) {
      const { confirmed } = await confirm({
        title: ADMIN.blockTitle, description: ADMIN.blockBody, confirmationText: ADMIN.block, cancellationText: ADMIN.cancel,
      });
      if (!confirmed) return;
    }
    actions.toggle.mutate({ ref: account.ref, blocked: !account.blocked });
  };
  const columns = useMemo(
    () => accountColumns({ disabled: actions.isBusy, onToggle: (account) => void toggle(account) }),
    // eslint-disable-next-line react-hooks/exhaustive-deps -- confirm et mutate sont stables à l'usage
    [actions.isBusy],
  );

  return (
    <Box sx={{ display: "flex", flexDirection: "column", gap: 3, maxWidth: 1000 }}>
      <Box>
        <Typography component="h1" variant="h1">{ADMIN.accountsTitle}</Typography>
        <Typography color="text.secondary" sx={{ mt: 0.5 }}>{ADMIN.accountsHint}</Typography>
      </Box>
      {isError && <Alert severity="error">{ADMIN.errors.generic}</Alert>}
      {!data && !isError && <CircularProgress aria-label={ADMIN.loading} />}
      {data && (
        <AdminGrid rows={data} columns={columns} getRowId={(row: Account) => row.ref} aria-label={ADMIN.accountsTitle}
          localeText={{ noRowsLabel: ADMIN.accountsEmpty }} />
      )}
    </Box>
  );
}
