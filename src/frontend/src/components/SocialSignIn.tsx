/**
 * Connexion par Google ou Facebook : boutons visibles mais grisés, le temps de brancher le SSO (FR-037, plus tard).
 * Pourquoi les montrer déjà : la commerçante voit ce qui arrive, et l'écran ne changera pas de forme ensuite.
 */
import Facebook from "@mui/icons-material/Facebook";
import Google from "@mui/icons-material/Google";
import Button from "@mui/material/Button";
import Divider from "@mui/material/Divider";
import Stack from "@mui/material/Stack";
import Typography from "@mui/material/Typography";
import { ACCOUNT } from "../constants/texts";

const PROVIDERS = [
  { name: ACCOUNT.google, Icon: Google },
  { name: ACCOUNT.facebook, Icon: Facebook },
] as const;

export function SocialSignIn() {
  return (
    <Stack gap={2}>
      <Divider sx={{ color: "text.secondary", typography: "body2" }}>{ACCOUNT.or}</Divider>
      {PROVIDERS.map(({ name, Icon }) => (
        <Button key={name} variant="outlined" color="inherit" size="large" fullWidth disabled startIcon={<Icon />}
          sx={{ minHeight: 52 }}>
          {name}
        </Button>
      ))}
      <Typography variant="caption" color="text.secondary" sx={{ textAlign: "center" }}>{ACCOUNT.soon}</Typography>
    </Stack>
  );
}
