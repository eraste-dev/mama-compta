/** Tiroir réduit sur ordinateur : une colonne d'icônes, nommées au survol. */
import AccountCircleOutlined from "@mui/icons-material/AccountCircleOutlined";
import EditSquare from "@mui/icons-material/EditSquare";
import SearchRounded from "@mui/icons-material/SearchRounded";
import Box from "@mui/material/Box";
import IconButton from "@mui/material/IconButton";
import Tooltip from "@mui/material/Tooltip";
import type { ReactNode } from "react";
import { TEXTS } from "../constants/texts";
import type { Screen } from "../types/ui";
import { accountLabel } from "./AccountFooter";
import { Logo } from "./Logo";
import { NAV_LINKS } from "./navLinks";

interface RailButtonProps {
  name: string;
  isSelected?: boolean;
  onClick: () => void;
  children: ReactNode;
}

function RailButton({ name, isSelected = false, onClick, children }: RailButtonProps) {
  return (
    <Tooltip title={name} placement="right">
      <IconButton aria-label={name} aria-current={isSelected ? "page" : undefined} onClick={onClick}
        sx={{ width: 44, height: 44, color: "text.primary",
          bgcolor: isSelected ? "background.neutral" : "transparent" }}>
        {children}
      </IconButton>
    </Tooltip>
  );
}

interface Props {
  screen: Screen;
  onExpand: () => void;
  onNewChat: () => void;
  onSearch: () => void;
  onChange: (screen: Screen) => void;
  onAccount?: () => void;
}

export function MiniRail({ screen, onExpand, onNewChat, onSearch, onChange, onAccount }: Props) {
  return (
    <Box component="aside" sx={{ width: 68, flexShrink: 0, height: "100dvh", py: 1.5, gap: 1, display: "flex",
      flexDirection: "column", alignItems: "center", borderRight: "1px solid", borderColor: "divider" }}>
      <RailButton name={TEXTS.openMenu} onClick={onExpand}>
        <Logo size={32} />
      </RailButton>
      <RailButton name={TEXTS.newChat} onClick={onNewChat}>
        <EditSquare fontSize="small" />
      </RailButton>
      <RailButton name={TEXTS.search} onClick={onSearch}>
        <SearchRounded />
      </RailButton>
      {NAV_LINKS.map(({ screen: target, name, Icon }) => (
        <RailButton key={target} name={name} isSelected={screen === target} onClick={() => onChange(target)}>
          <Icon />
        </RailButton>
      ))}
      {onAccount && (
        <Box sx={{ mt: "auto" }}>
          <RailButton name={accountLabel()} onClick={onAccount}>
            <AccountCircleOutlined />
          </RailButton>
        </Box>
      )}
    </Box>
  );
}
