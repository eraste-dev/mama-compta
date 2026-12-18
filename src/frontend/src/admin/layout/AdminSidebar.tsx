/** Barre latérale claire : marque, écrans par groupes, pastille du nombre de vocaux à vérifier. */
import Box from "@mui/material/Box";
import List from "@mui/material/List";
import ListItemButton from "@mui/material/ListItemButton";
import ListItemIcon from "@mui/material/ListItemIcon";
import ListItemText from "@mui/material/ListItemText";
import Typography from "@mui/material/Typography";
import { NavLink, useLocation } from "react-router";
import { ADMIN } from "../../constants/texts";
import { NAV_GROUPS } from "./navItems";
import { useReviewCount } from "./useReviewCount";

export const SIDEBAR_WIDTH = 240;

/** Contenu de la barre, partagé par la version fixe (ordinateur) et le tiroir (téléphone). */
export function SidebarContent({ onNavigate }: { onNavigate?: () => void }) {
  const { pathname } = useLocation();
  const waiting = useReviewCount();

  return (
    <Box component="nav" aria-label={ADMIN.navLabel} sx={{ p: 2, display: "flex", flexDirection: "column", gap: 3 }}>
      <Box sx={{ display: "flex", alignItems: "center", gap: 1.5, px: 1, height: 40 }}>
        <Box component="img" src="/brand/logo.svg" alt="" sx={{ width: 28, height: 28 }} />
        <Typography sx={{ fontWeight: 500, fontSize: "1rem" }}>{ADMIN.brand}</Typography>
      </Box>
      {NAV_GROUPS.map((group) => (
        <Box key={group.label}>
          <Typography variant="caption" color="text.secondary" sx={{ px: 1, display: "block", mb: 1 }}>
            {group.label}
          </Typography>
          <List disablePadding sx={{ display: "grid", gap: 0.5 }}>
            {group.items.map(({ path, label, Icon }) => {
              const selected = pathname === path;
              return (
                <ListItemButton key={path} component={NavLink} to={path} selected={selected} onClick={onNavigate}
                  aria-current={selected ? "page" : undefined}
                  sx={{ height: 36, px: 1, transition: "background-color 150ms",
                    "&.Mui-selected": { bgcolor: "action.selected", color: "text.primary" },
                    "&.Mui-selected .MuiListItemIcon-root": { color: "primary.main" } }}>
                  <ListItemIcon sx={{ minWidth: 32, color: "text.secondary" }}><Icon sx={{ fontSize: 18 }} /></ListItemIcon>
                  <ListItemText primary={label} slotProps={{ primary: { fontSize: ".875rem" } }} />
                  {path === "/vocaux" && waiting > 0 && (
                    <Typography variant="caption" color="text.secondary" sx={{ fontVariantNumeric: "tabular-nums" }}>
                      {waiting}
                    </Typography>
                  )}
                </ListItemButton>
              );
            })}
          </List>
        </Box>
      ))}
    </Box>
  );
}
