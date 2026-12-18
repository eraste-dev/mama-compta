/**
 * « Mon compte » : se connecter (par défaut), créer un compte, ou se déconnecter (FR-037).
 * Sans compte tout fonctionne. Mise en page : une colonne, 24 px entre les groupes, une seule action
 * principale ; Google et Facebook sont grisés en attendant le SSO.
 */
import Close from "@mui/icons-material/Close";
import Alert from "@mui/material/Alert";
import Button from "@mui/material/Button";
import Dialog from "@mui/material/Dialog";
import DialogContent from "@mui/material/DialogContent";
import DialogTitle from "@mui/material/DialogTitle";
import IconButton from "@mui/material/IconButton";
import Stack from "@mui/material/Stack";
import Typography from "@mui/material/Typography";
import { useState } from "react";
import { ACCOUNT } from "../constants/texts";
import { useAccount } from "../hooks/useAccount";
import { AccountForm } from "./AccountForm";
import { SocialSignIn } from "./SocialSignIn";

type Mode = "create" | "login";

const padding = { xs: 3, sm: 4 }; // 24 px sur téléphone, 32 px ailleurs

export function AccountDialog({ isOpen, onClose }: { isOpen: boolean; onClose: () => void }) {
  const account = useAccount();
  const [mode, setMode] = useState<Mode>("login"); // la plupart reviennent : la connexion d'abord
  const other: Mode = mode === "login" ? "create" : "login";
  const switchMode = () => {
    setMode(other);
    account.clearError();
  };

  return (
    <Dialog open={isOpen} onClose={onClose} fullWidth maxWidth="xs" aria-labelledby="account-title"
      slotProps={{ paper: { sx: { borderRadius: 4 } } }}>
      <DialogTitle id="account-title" sx={{ px: padding, pt: padding, pb: 1, pr: 8 }}>{ACCOUNT.title}</DialogTitle>
      <IconButton onClick={onClose} aria-label={ACCOUNT.close} sx={{ position: "absolute", top: 12, right: 12 }}>
        <Close />
      </IconButton>
      <DialogContent sx={{ px: padding, pt: 1, pb: padding }}>
        {account.signedIn ? (
          <Stack gap={3}>
            <Alert severity="success">{account.justCreated ? ACCOUNT.created : ACCOUNT.active}</Alert>
            <Typography color="text.secondary">{ACCOUNT.logoutHint}</Typography>
            <Button color="inherit" variant="outlined" size="large" onClick={account.logout} sx={{ minHeight: 52 }}>
              {ACCOUNT.logout}
            </Button>
          </Stack>
        ) : (
          <Stack gap={3}>
            <Typography color="text.secondary">{mode === "create" ? ACCOUNT.createHint : ACCOUNT.loginHint}</Typography>
            <AccountForm key={mode} mode={mode} busy={account.busy} error={account.error}
              onSubmit={mode === "create" ? account.create : account.login} />
            <SocialSignIn />
            <Button color="inherit" onClick={switchMode} sx={{ minHeight: 48 }}>
              {mode === "login" ? ACCOUNT.switchToCreate : ACCOUNT.switchToLogin}
            </Button>
          </Stack>
        )}
      </DialogContent>
    </Dialog>
  );
}
