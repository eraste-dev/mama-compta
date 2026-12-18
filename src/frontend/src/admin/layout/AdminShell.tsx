/** Coquille du back-office : barre bleue en haut, navigation à gauche, barre d'état en bas. */
import FactCheckOutlined from "@mui/icons-material/FactCheckOutlined";
import HistoryOutlined from "@mui/icons-material/HistoryOutlined";
import RecordVoiceOverOutlined from "@mui/icons-material/RecordVoiceOverOutlined";
import LogoutRounded from "@mui/icons-material/LogoutRounded";
import Box from "@mui/material/Box";
import Chip from "@mui/material/Chip";
import IconButton from "@mui/material/IconButton";
import List from "@mui/material/List";
import ListItemButton from "@mui/material/ListItemButton";
import ListItemIcon from "@mui/material/ListItemIcon";
import ListItemText from "@mui/material/ListItemText";
import Tooltip from "@mui/material/Tooltip";
import Typography from "@mui/material/Typography";
import type { ReactNode } from "react";
import { NavLink, useLocation } from "react-router";
import { ADMIN } from "../../constants/texts";
import { dockerBlue, surface } from "../theme/adminTheme";

interface Props {
  actor: string;
  onLogout: () => void;
  children: ReactNode;
}

/** Un écran = une adresse : le bouton « retour » et le rechargement gardent l'écran. */
export const NAV = [
  { path: "/fournisseurs", label: ADMIN.navProviders, Icon: FactCheckOutlined },
  { path: "/vocaux", label: ADMIN.navReviews, Icon: RecordVoiceOverOutlined },
  { path: "/journal", label: ADMIN.navAudit, Icon: HistoryOutlined },
] as const;

export function AdminShell({ actor, onLogout, children }: Props) {
  const { pathname } = useLocation();
  return (
    <Box sx={{ height: "100dvh", display: "flex", flexDirection: "column" }}>
      <Box component="header" sx={{ height: 56, px: 2, display: "flex", alignItems: "center", gap: 1.5, bgcolor: dockerBlue }}>
        <Typography sx={{ fontWeight: 700, fontSize: "1.125rem" }}>{ADMIN.brand}</Typography>
        <Chip size="small" label={ADMIN.badge} sx={{ bgcolor: "rgba(255,255,255,.16)", fontWeight: 600, fontSize: ".7rem" }} />
        <Box sx={{ flex: 1 }} />
        <Typography variant="body2">{actor}</Typography>
        <Tooltip title={ADMIN.logout}>
          <IconButton aria-label={ADMIN.logout} onClick={onLogout} color="inherit"><LogoutRounded /></IconButton>
        </Tooltip>
      </Box>
      <Box sx={{ flex: 1, minHeight: 0, display: "flex" }}>
        <Box component="nav" aria-label={ADMIN.navLabel}
          sx={{ width: 232, flexShrink: 0, bgcolor: surface.side, p: 1.5, display: { xs: "none", md: "block" } }}>
          <List disablePadding sx={{ display: "grid", gap: 0.25 }}>
            {NAV.map(({ path, label, Icon }) => (
              <ListItemButton key={path} component={NavLink} to={path} selected={pathname === path}
                aria-current={pathname === path ? "page" : undefined} sx={{ borderRadius: 1, py: 0.75 }}>
                <ListItemIcon sx={{ minWidth: 36 }}><Icon fontSize="small" /></ListItemIcon>
                <ListItemText primary={label} slotProps={{ primary: { fontSize: ".9rem" } }} />
              </ListItemButton>
            ))}
          </List>
        </Box>
        <Box component="main" sx={{ flex: 1, minWidth: 0, overflow: "auto", p: { xs: 2, md: 4 } }}>{children}</Box>
      </Box>
      <Box component="footer" sx={{ height: 32, px: 2, display: "flex", alignItems: "center", gap: 1, bgcolor: surface.side,
        borderTop: `1px solid ${surface.line}` }}>
        <Box aria-hidden sx={{ width: 8, height: 8, borderRadius: "50%", bgcolor: "success.main" }} />
        <Typography variant="caption" color="text.secondary">{ADMIN.connectedAs} {actor}</Typography>
      </Box>
    </Box>
  );
}
