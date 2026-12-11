/** Barre du haut : menu ou retour à gauche, accès aux offres ou titre au centre, clair/sombre à droite. */
import ArrowBackIosNewRounded from "@mui/icons-material/ArrowBackIosNewRounded";
import DarkModeOutlined from "@mui/icons-material/DarkModeOutlined";
import AddCommentOutlined from "@mui/icons-material/AddCommentOutlined";
import MenuRounded from "@mui/icons-material/MenuRounded";
import LightModeOutlined from "@mui/icons-material/LightModeOutlined";
import Box from "@mui/material/Box";
import { useColorScheme } from "@mui/material/styles";
import Typography from "@mui/material/Typography";
import { TEXTS } from "../constants/texts";
import type { Screen, Sidebar } from "../types/ui";
import { RoundButton } from "./RoundButton";

interface Props {
  screen: Screen;
  onChange: (screen: Screen) => void;
  sidebar: Sidebar;
  onNewChat: () => void;
  /** Vrai quand la discussion a des messages : « Nouvelle conversation » a alors un sens. */
  canReset: boolean;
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

const TITLES = { follow: TEXTS.title, pricing: TEXTS.pricing } as const;

function Center({ screen }: Pick<Props, "screen">) {
  // Sur l'accueil, rien au centre : l'orbe est la seule action. Les offres sont dans le menu.
  if (screen === "talk") return null;
  return <Typography component="h1" variant="h6">{TITLES[screen]}</Typography>;
}

export function TopBar({ screen, onChange, sidebar, onNewChat, canReset }: Props) {
  return (
    <Box component="header" sx={{ display: "grid", gridTemplateColumns: "1fr auto 1fr", alignItems: "center",
      justifyItems: "center", px: { xs: 2, md: 4 }, py: 2 }}>
      <Box data-frame sx={{ display: "flex", justifySelf: "start" }}>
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
      <Box data-frame><Center screen={screen} /></Box>
      <Box data-frame sx={{ display: "flex", gap: 1, justifySelf: "end" }}>
        {screen === "talk" && canReset && (
          <RoundButton label={TEXTS.newChat} onClick={onNewChat}><AddCommentOutlined /></RoundButton>
        )}
        <ThemeToggle />
      </Box>
    </Box>
  );
}
