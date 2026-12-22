/** Barre du haut sans couleur : menu (téléphone), titre de l'écran, recherche, thème, cloche, compte. */
import MenuRounded from "@mui/icons-material/MenuRounded";
import Box from "@mui/material/Box";
import IconButton from "@mui/material/IconButton";
import Typography from "@mui/material/Typography";
import { useLocation } from "react-router";
import { ADMIN } from "../../constants/texts";
import { AccountMenu } from "./AccountMenu";
import { CommandSearch } from "./CommandSearch";
import { titleAt } from "./navItems";
import { NotificationsBell } from "./NotificationsBell";
import { ThemeToggle } from "./ThemeToggle";

interface Props {
  actor: string;
  onMenu: () => void;
  onLogout: () => void;
}

export function AdminTopBar({ actor, onMenu, onLogout }: Props) {
  const { pathname } = useLocation();
  return (
    <Box component="header" sx={{ position: "sticky", top: 0, zIndex: 10, height: 64, px: { xs: 2, md: 4 }, display: "flex",
      alignItems: "center", gap: 1, bgcolor: "background.default", borderBottom: 1, borderColor: "divider" }}>
      <IconButton aria-label={ADMIN.menuOpen} onClick={onMenu} sx={{ display: { md: "none" }, ml: -1 }}>
        <MenuRounded />
      </IconButton>
      <Typography component="p" variant="h2" sx={{ flex: 1, display: { xs: "none", sm: "block" } }}>
        {titleAt(pathname)}
      </Typography>
      <Box sx={{ flex: { xs: 1, sm: 0 } }} />
      <CommandSearch />
      <ThemeToggle />
      <NotificationsBell />
      <AccountMenu actor={actor} onLogout={onLogout} />
    </Box>
  );
}
