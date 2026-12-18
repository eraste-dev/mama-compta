/** Menu du compte : identifiant, rôle et déconnexion réunis au même endroit (FR-028). */
import KeyboardArrowDownRounded from "@mui/icons-material/KeyboardArrowDownRounded";
import LogoutRounded from "@mui/icons-material/LogoutRounded";
import Avatar from "@mui/material/Avatar";
import Box from "@mui/material/Box";
import ButtonBase from "@mui/material/ButtonBase";
import ListItemIcon from "@mui/material/ListItemIcon";
import Menu from "@mui/material/Menu";
import MenuItem from "@mui/material/MenuItem";
import Typography from "@mui/material/Typography";
import { useState } from "react";
import { ADMIN } from "../../constants/texts";

interface Props {
  actor: string;
  onLogout: () => void;
}

export function AccountMenu({ actor, onLogout }: Props) {
  const [anchor, setAnchor] = useState<HTMLElement | null>(null);
  return (
    <>
      <ButtonBase aria-label={`${ADMIN.account} : ${actor}`} aria-haspopup="menu" onClick={(event) => setAnchor(event.currentTarget)}
        sx={{ gap: 1, pl: 0.5, pr: 1, height: 40, transition: "background-color 150ms",
          "&:hover": { bgcolor: "action.hover" } }}>
        <Avatar sx={{ width: 28, height: 28, fontSize: ".8125rem", bgcolor: "action.selected", color: "text.primary" }}>
          {actor.charAt(0).toUpperCase()}
        </Avatar>
        <Box sx={{ display: { xs: "none", sm: "block" }, textAlign: "left", lineHeight: 1.2 }}>
          <Typography sx={{ fontSize: ".8125rem", fontWeight: 500 }}>{actor}</Typography>
          <Typography variant="caption" color="text.secondary">{ADMIN.badge}</Typography>
        </Box>
        <KeyboardArrowDownRounded fontSize="small" sx={{ color: "text.secondary" }} />
      </ButtonBase>
      <Menu anchorEl={anchor} open={anchor !== null} onClose={() => setAnchor(null)}
        slotProps={{ paper: { sx: { minWidth: 200, mt: 1 } } }}>
        <MenuItem onClick={() => { setAnchor(null); onLogout(); }}>
          <ListItemIcon><LogoutRounded fontSize="small" /></ListItemIcon>
          {ADMIN.logout}
        </MenuItem>
      </Menu>
    </>
  );
}
