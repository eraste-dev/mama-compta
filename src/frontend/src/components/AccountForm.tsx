/** Formulaire du compte : numéro et mot de passe, avec l'erreur dite en phrase simple (FR-037). */
import Visibility from "@mui/icons-material/Visibility";
import VisibilityOff from "@mui/icons-material/VisibilityOff";
import Alert from "@mui/material/Alert";
import Button from "@mui/material/Button";
import IconButton from "@mui/material/IconButton";
import InputAdornment from "@mui/material/InputAdornment";
import Stack from "@mui/material/Stack";
import TextField from "@mui/material/TextField";
import { useState, type FormEvent } from "react";
import { ACCOUNT } from "../constants/texts";
import type { AccountErrorCode } from "../services/accountApi";

interface Props {
  mode: "create" | "login";
  busy: boolean;
  error: AccountErrorCode | null;
  onSubmit: (phone: string, password: string) => void;
}

export function AccountForm({ mode, busy, error, onSubmit }: Props) {
  const [phone, setPhone] = useState("");
  const [password, setPassword] = useState("");
  const [visible, setVisible] = useState(false);
  const submit = (event: FormEvent) => {
    event.preventDefault();
    onSubmit(phone, password);
  };

  return (
    <Stack component="form" gap={3} onSubmit={submit} noValidate>
      <Stack gap={2}>
      <TextField label={ACCOUNT.phone} helperText={ACCOUNT.phoneHelp} value={phone} fullWidth
        onChange={(event) => setPhone(event.target.value)}
        slotProps={{ htmlInput: { name: "mc-phone", inputMode: "tel", autoComplete: "tel", maxLength: 32 } }} />
      <TextField label={ACCOUNT.password} type={visible ? "text" : "password"} value={password} fullWidth
        helperText={mode === "create" ? ACCOUNT.passwordHelp : undefined}
        onChange={(event) => setPassword(event.target.value)}
        slotProps={{
          htmlInput: { name: "mc-password", autoComplete: mode === "create" ? "new-password" : "current-password", maxLength: 128 },
          input: { endAdornment: (
            <InputAdornment position="end">
              <IconButton edge="end" onClick={() => setVisible(!visible)} aria-label={visible ? ACCOUNT.hide : ACCOUNT.show}>
                {visible ? <VisibilityOff /> : <Visibility />}
              </IconButton>
            </InputAdornment>
          ) },
        }} />
      </Stack>
      {error && <Alert severity="error">{ACCOUNT.errors[error]}</Alert>}
      <Button type="submit" variant="contained" size="large" disabled={busy || !phone || !password} sx={{ minHeight: 52 }}>
        {busy ? ACCOUNT.working : mode === "create" ? ACCOUNT.create : ACCOUNT.login}
      </Button>
    </Stack>
  );
}
