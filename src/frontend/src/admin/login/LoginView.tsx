/** Connexion de l'administrateur (FR-028). Le mot de passe n'est jamais gardé côté page.
 * Mise en page : carte claire en deux colonnes, formulaire à gauche, panneau bleu à droite. */
import Visibility from "@mui/icons-material/Visibility";
import VisibilityOff from "@mui/icons-material/VisibilityOff";
import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import Button from "@mui/material/Button";
import IconButton from "@mui/material/IconButton";
import InputAdornment from "@mui/material/InputAdornment";
import TextField from "@mui/material/TextField";
import Typography from "@mui/material/Typography";
import { ThemeProvider } from "@mui/material/styles";
import useMediaQuery from "@mui/material/useMediaQuery";
import { useMutation } from "@tanstack/react-query";
import { useMemo, useRef, useState, type FormEvent } from "react";
import { ADMIN } from "../../constants/texts";
import { useReveal } from "../../hooks/useReveal";
import { AdminError, login } from "../../services/adminApi";
import { LoginAside } from "./LoginAside";
import { makeLoginTheme } from "../theme/loginTheme";

const messageFor = (error: unknown) =>
  error instanceof AdminError && error.status === 401
    ? ADMIN.loginBad
    : error instanceof AdminError && error.status === 429
      ? ADMIN.loginLocked
      : ADMIN.loginError;

export function LoginView({ onSignedIn }: { onSignedIn: () => void }) {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [visible, setVisible] = useState(false);
  const form = useRef<HTMLFormElement>(null);
  useReveal(form);
  const light = useMediaQuery("(prefers-color-scheme: light)");
  const theme = useMemo(() => makeLoginTheme(light ? "light" : "dark"), [light]);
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
    <ThemeProvider theme={theme}>
      <Box sx={{ minHeight: "100dvh", bgcolor: "background.default", color: "text.primary" }}>
        <Box sx={{
          minHeight: "100dvh", bgcolor: "background.paper",
          display: "grid", gridTemplateColumns: { xs: "1fr", md: "5fr 7fr" },
        }}>
          <Box component="form" ref={form} onSubmit={submit} sx={{
            display: "flex", flexDirection: "column", justifyContent: "center", gap: 2.5, p: { xs: 2.5, md: 6 }, width: 1, maxWidth: 440, mx: "auto",
          }}>
            <Box data-reveal component="img" src="/brand/logo.svg" alt={ADMIN.brand} sx={{ width: 40, height: 40, mb: 3 }} />
            <Typography data-reveal component="h1" variant="h1">{ADMIN.loginTitle}</Typography>
            {signIn.isError && <Alert severity="error" role="alert">{messageFor(signIn.error)}</Alert>}
            <TextField data-reveal label={ADMIN.username} value={username} autoComplete="username" autoFocus required
              onChange={(event) => setUsername(event.target.value)} slotProps={{ htmlInput: { maxLength: 64 } }} />
            <TextField data-reveal label={ADMIN.password} type={visible ? "text" : "password"} value={password}
              autoComplete="current-password" required onChange={(event) => setPassword(event.target.value)}
              slotProps={{
                htmlInput: { maxLength: 72 },
                input: {
                  endAdornment: (
                    <InputAdornment position="end">
                      <IconButton edge="end" onClick={() => setVisible((v) => !v)}
                        aria-label={visible ? ADMIN.hidePassword : ADMIN.showPassword}>
                        {visible ? <VisibilityOff fontSize="small" /> : <Visibility fontSize="small" />}
                      </IconButton>
                    </InputAdornment>
                  ),
                },
              }} />
            <Button data-reveal type="submit" variant="contained" size="large" disabled={signIn.isPending}>
              {signIn.isPending ? ADMIN.signingIn : ADMIN.signIn}
            </Button>
          </Box>
          <LoginAside />
        </Box>
      </Box>
    </ThemeProvider>
  );
}
