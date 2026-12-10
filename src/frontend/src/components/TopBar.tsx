/** Barre du haut : menu ou retour à gauche, accès aux offres ou titre au centre, clair/sombre à droite. */
import ArrowBackIosNewRounded from "@mui/icons-material/ArrowBackIosNewRounded";
import AutoAwesomeRounded from "@mui/icons-material/AutoAwesomeRounded";
import DarkModeOutlined from "@mui/icons-material/DarkModeOutlined";
import MenuRounded from "@mui/icons-material/MenuRounded";
import LightModeOutlined from "@mui/icons-material/LightModeOutlined";
import Box from "@mui/material/Box";
import Button from "@mui/material/Button";
import { useColorScheme } from "@mui/material/styles";
import Typography from "@mui/material/Typography";
import { TEXTS } from "../constants/texts";
import type { Screen, Sidebar } from "../types/ui";
import { RoundButton } from "./RoundButton";

interface Props {
  screen: Screen;
  onChange: (screen: Screen) => void;
  sidebar: Sidebar;
}

function ThemeToggle() {
  const { mode, systemMode, setMode } = useColorScheme();
  const isDark = (mode === "system" ? systemMode : mode) === "dark";
  return (
    <RoundButton label={isDark ? TEXTS.light : TEXTS.dark} onClick={() => setMode(isDark ? "light" : "dark")}>
      {isDark ? <LightModeOutlined /> : <DarkModeOutlined />}
    </RoundButton>
  );
}

const TITLES = { follow: TEXTS.title, voice: TEXTS.voiceTitle, pricing: TEXTS.pricing } as const;

function Center({ screen, onChange }: Omit<Props, "sidebar">) {
  if (screen !== "talk") {
    return <Typography component="h1" variant="h6">{TITLES[screen]}</Typography>;
  }
  return (
    <Button color="inherit" startIcon={<AutoAwesomeRounded color="primary" />} onClick={() => onChange("pricing")}
      sx={{ borderRadius: 99, minHeight: 48, px: 3, bgcolor: "background.paper",
        boxShadow: "0 6px 20px rgba(34,26,24,.08)" }}>
      {TEXTS.pricing}
    </Button>
  );
}

export function TopBar({ screen, onChange, sidebar }: Props) {
  return (
    <Box component="header" sx={{ display: "grid", gridTemplateColumns: "52px 1fr 52px", alignItems: "center",
      justifyItems: "center", px: { xs: 2, md: 4 }, py: 2 }}>
      <Box data-frame sx={{ display: "flex" }}>
        {screen !== "talk" && (
          <RoundButton label={TEXTS.back} onClick={() => onChange("talk")}>
            <ArrowBackIosNewRounded fontSize="small" />
          </RoundButton>
        )}
        {screen === "talk" && !sidebar.isDocked && (
          <RoundButton label={TEXTS.openMenu} onClick={sidebar.open}>
            <MenuRounded />
          </RoundButton>
        )}
      </Box>
      <Box data-frame><Center screen={screen} onChange={onChange} /></Box>
      <Box data-frame><ThemeToggle /></Box>
    </Box>
  );
}
