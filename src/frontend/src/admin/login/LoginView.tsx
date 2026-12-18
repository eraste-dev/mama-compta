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
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation } from "@tanstack/react-query";
import { useMemo, useRef, useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { ADMIN } from "../../constants/texts";
import { useReveal } from "../../hooks/useReveal";
import { AdminError, login } from "../../services/adminApi";
import { LoginAside } from "./LoginAside";
import { makeLoginTheme } from "../theme/loginTheme";

/** Mêmes plafonds que le serveur (identifiant 64, mot de passe 72 octets pour bcrypt). */
const credentialsSchema = z.object({
  username: z.string().trim().min(1, ADMIN.required).max(64),
  password: z.string().min(1, ADMIN.required).max(72),
});
type Credentials = z.infer<typeof credentialsSchema>;

const messageFor = (error: unknown) =>
  error instanceof AdminError && error.status === 401
    ? ADMIN.loginBad
    : error instanceof AdminError && error.status === 429
      ? ADMIN.loginLocked
      : ADMIN.loginError;

export function LoginView({ onSignedIn }: { onSignedIn: () => void }) {
  const [visible, setVisible] = useState(false);
  const form = useRef<HTMLFormElement>(null);
  useReveal(form);
  const light = useMediaQuery("(prefers-color-scheme: light)");
  const theme = useMemo(() => makeLoginTheme(light ? "light" : "dark"), [light]);
  const { register, handleSubmit, resetField, formState: { errors } } = useForm<Credentials>({
    resolver: zodResolver(credentialsSchema), defaultValues: { username: "", password: "" },
  });
  const signIn = useMutation({
    mutationFn: ({ username, password }: Credentials) => login(username, password),
    onSuccess: onSignedIn,
    onSettled: () => resetField("password"), // le mot de passe ne reste pas en mémoire de la page
  });

  return (
    <ThemeProvider theme={theme}>
      <Box sx={{ minHeight: "100dvh", bgcolor: "background.default", color: "text.primary" }}>
        <Box sx={{
          minHeight: "100dvh", bgcolor: "background.paper",
          display: "grid", gridTemplateColumns: { xs: "1fr", md: "5fr 7fr" },
        }}>
          <Box component="form" ref={form} noValidate onSubmit={handleSubmit((values) => signIn.mutate(values))} sx={{
            display: "flex", flexDirection: "column", justifyContent: "center", gap: 2.5, p: { xs: 2.5, md: 6 }, width: 1, maxWidth: 440, mx: "auto",
          }}>
            <Box data-reveal component="img" src="/brand/logo.svg" alt={ADMIN.brand} sx={{ width: 40, height: 40, mb: 3 }} />
            <Typography data-reveal component="h1" variant="h1">{ADMIN.loginTitle}</Typography>
            {signIn.isError && <Alert severity="error" role="alert">{messageFor(signIn.error)}</Alert>}
            <TextField data-reveal label={ADMIN.username} autoComplete="username" autoFocus required
              error={!!errors.username} helperText={errors.username?.message} {...register("username")}
              slotProps={{ htmlInput: { maxLength: 64 } }} />
            <TextField data-reveal label={ADMIN.password} type={visible ? "text" : "password"} 
              autoComplete="current-password" required error={!!errors.password} helperText={errors.password?.message}
              {...register("password")}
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
