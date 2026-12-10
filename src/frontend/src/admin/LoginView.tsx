/** Connexion de l'administrateur (FR-028). Le mot de passe n'est jamais gardé côté page. */
import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import Button from "@mui/material/Button";
import Paper from "@mui/material/Paper";
import TextField from "@mui/material/TextField";
import Typography from "@mui/material/Typography";
import { useMutation } from "@tanstack/react-query";
import { useState, type FormEvent } from "react";
import { ADMIN } from "../constants/texts";
import { AdminError, login } from "../services/adminApi";

const messageFor = (error: unknown) =>
  error instanceof AdminError && error.status === 401
    ? ADMIN.loginBad
    : error instanceof AdminError && error.status === 429
      ? ADMIN.loginLocked
      : ADMIN.loginError;

export function LoginView({ onSignedIn }: { onSignedIn: () => void }) {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const signIn = useMutation({
    mutationFn: () => login(username, password),
    onSuccess: onSignedIn,
    onSettled: () => setPassword(""), // le mot de passe ne reste pas en mémoire de la page
  });

  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (username && password) signIn.mutate();
  };

  return (
    <Box sx={{ minHeight: "100dvh", display: "grid", placeItems: "center", p: 2 }}>
      <Paper component="form" onSubmit={submit} variant="outlined"
        sx={{ width: 1, maxWidth: 380, p: 3, display: "flex", flexDirection: "column", gap: 2 }}>
        <Typography component="h1" variant="h1">{ADMIN.loginTitle}</Typography>
        {signIn.isError && <Alert severity="error" role="alert">{messageFor(signIn.error)}</Alert>}
        <TextField label={ADMIN.username} value={username} autoComplete="username" autoFocus required
          onChange={(event) => setUsername(event.target.value)} slotProps={{ htmlInput: { maxLength: 64 } }} />
        <TextField label={ADMIN.password} type="password" value={password} autoComplete="current-password" required
          onChange={(event) => setPassword(event.target.value)} slotProps={{ htmlInput: { maxLength: 72 } }} />
        <Button type="submit" variant="contained" size="large" disabled={signIn.isPending}>
          {signIn.isPending ? ADMIN.signingIn : ADMIN.signIn}
        </Button>
      </Paper>
    </Box>
  );
}
