/**
 * Vue « compte connecté » de Mon compte : état du compte, apparence, déconnexion (FR-037).
 * Essai visuel : le choix clair/sombre reprend le mécanisme MUI déjà utilisé par la barre du haut.
 *
 * @param justCreated - vrai juste après la création : affiche le rappel de garder le mot de passe.
 * @param onLogout - déconnecte l'appareil.
 */
import CheckCircleOutline from "@mui/icons-material/CheckCircleOutline";
import DarkModeOutlined from "@mui/icons-material/DarkModeOutlined";
import LightModeOutlined from "@mui/icons-material/LightModeOutlined";
import SettingsBrightness from "@mui/icons-material/SettingsBrightness";
import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import Button from "@mui/material/Button";
import Divider from "@mui/material/Divider";
import Stack from "@mui/material/Stack";
import ToggleButton from "@mui/material/ToggleButton";
import ToggleButtonGroup from "@mui/material/ToggleButtonGroup";
import Typography from "@mui/material/Typography";
import { useColorScheme } from "@mui/material/styles";
import type { ReactNode } from "react";
import { ACCOUNT } from "../constants/texts";

type SchemeChoice = "light" | "dark" | "system";

const CHOICES: ReadonlyArray<{ value: SchemeChoice; label: string; icon: ReactNode }> = [
  { value: "light", label: ACCOUNT.themeLight, icon: <LightModeOutlined /> },
  { value: "dark", label: ACCOUNT.themeDark, icon: <DarkModeOutlined /> },
  { value: "system", label: ACCOUNT.themeAuto, icon: <SettingsBrightness /> },
];

const RADIUS = "10px"; // même arrondi sur le groupe et ses boutons

export function AccountSignedIn({ justCreated, onLogout }: { justCreated: boolean; onLogout: () => void }) {
  const { mode, setMode } = useColorScheme();
  return (
    <Stack gap={3}>
      <Stack direction="row" gap={1.5} alignItems="center">
        <Box sx={{ width: 44, height: 44, flexShrink: 0, borderRadius: "50%", display: "grid", placeItems: "center",
          bgcolor: "success.lighter", color: "success.dark" }}>
          <CheckCircleOutline />
        </Box>
        <Box>
          <Typography fontWeight={600}>{ACCOUNT.activeTitle}</Typography>
          <Typography variant="body2" color="text.secondary">{ACCOUNT.syncNote}</Typography>
        </Box>
      </Stack>
      {justCreated && <Alert severity="success">{ACCOUNT.created}</Alert>}
      <Divider />
      <Stack gap={1}>
        <Typography variant="subtitle2" color="text.secondary">{ACCOUNT.appearance}</Typography>
        <ToggleButtonGroup exclusive fullWidth size="small" value={mode ?? "system"} aria-label={ACCOUNT.appearance}
          sx={{ "& .MuiToggleButton-root": { borderRadius: RADIUS } }}
          onChange={(_, value: SchemeChoice | null) => value && setMode(value)}>
          {CHOICES.map((c) => (
            <ToggleButton key={c.value} value={c.value} aria-label={c.label} title={c.label} sx={{ minHeight: 44 }}>
              {c.icon}
            </ToggleButton>
          ))}
        </ToggleButtonGroup>
      </Stack>
      <Divider />
      <Typography variant="body2" color="text.secondary">{ACCOUNT.logoutHint}</Typography>
      <Button color="error" variant="outlined" size="large" onClick={onLogout} sx={{ minHeight: 52 }}>
        {ACCOUNT.logout}
      </Button>
    </Stack>
  );
}
