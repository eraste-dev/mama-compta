/**
 * Pied du tiroir, comme dans les assistants de discussion : l'accès au compte reste en bas, hors de la liste.
 * Il dit « Se connecter » tant que cet appareil n'a pas de compte, « Mon compte » ensuite (FR-037).
 */
import AccountCircleOutlined from "@mui/icons-material/AccountCircleOutlined";
import Avatar from "@mui/material/Avatar";
import ListItemButton from "@mui/material/ListItemButton";
import { ACCOUNT } from "../constants/texts";
import { hasAccount } from "../services/identity";

export function accountLabel(): string {
  return hasAccount() ? ACCOUNT.menu : ACCOUNT.signIn;
}

export function AccountFooter({ onClick }: { onClick: () => void }) {
  return (
    <ListItemButton onClick={onClick}
      sx={{ flexGrow: 0, flexShrink: 0, gap: 1.5, minHeight: 56, px: 1.5, borderRadius: "12px" }}>
      <Avatar sx={{ width: 32, height: 32, bgcolor: "background.neutral", color: "text.primary" }}>
        <AccountCircleOutlined fontSize="small" />
      </Avatar>
      {accountLabel()}
    </ListItemButton>
  );
}
