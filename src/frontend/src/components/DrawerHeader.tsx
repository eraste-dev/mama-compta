/** Tête du tiroir : nom de l'application, loupe de recherche, repli. */
import SearchRounded from "@mui/icons-material/SearchRounded";
import ViewSidebarOutlined from "@mui/icons-material/ViewSidebarOutlined";
import Box from "@mui/material/Box";
import IconButton from "@mui/material/IconButton";
import Typography from "@mui/material/Typography";
import { TEXTS } from "../constants/texts";
import { Logo } from "./Logo";

interface Props {
  onSearch: () => void;
  onClose: () => void;
}

export function DrawerHeader({ onSearch, onClose }: Props) {
  return (
    <Box sx={{ display: "flex", alignItems: "center", gap: 1.5, pl: 1.5, pr: 0.5, minHeight: 40 }}>
      <Logo size={28} />
      <Typography noWrap sx={{ flex: 1, fontWeight: 700, fontSize: "0.9375rem" }}>{TEXTS.title}</Typography>
      <IconButton size="small" aria-label={TEXTS.search} onClick={onSearch}>
        <SearchRounded />
      </IconButton>
      <IconButton size="small" aria-label={TEXTS.closeMenu} onClick={onClose}>
        <ViewSidebarOutlined />
      </IconButton>
    </Box>
  );
}
