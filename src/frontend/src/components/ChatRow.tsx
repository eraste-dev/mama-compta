/** Une conversation dans le tiroir : titre, pastille d'épingle et menu « ⋮ » (FR-039). */
import DeleteOutline from "@mui/icons-material/DeleteOutline";
import EditOutlined from "@mui/icons-material/EditOutlined";
import MoreVert from "@mui/icons-material/MoreVert";
import PushPin from "@mui/icons-material/PushPin";
import PushPinOutlined from "@mui/icons-material/PushPinOutlined";
import IconButton from "@mui/material/IconButton";
import ListItemIcon from "@mui/material/ListItemIcon";
import ListItemText from "@mui/material/ListItemText";
import Menu from "@mui/material/Menu";
import MenuItem from "@mui/material/MenuItem";
import Typography from "@mui/material/Typography";
import { useState } from "react";
import { CHATS } from "../constants/texts";
import type { ChatSummary } from "../types/api";
import { DrawerRow } from "./DrawerRow";

interface Props {
  chat: ChatSummary;
  isSelected: boolean;
  onOpen: () => void;
  onPin: () => void;
  onRename: () => void;
  onDelete: () => void;
}

export function ChatRow({ chat, isSelected, onOpen, onPin, onRename, onDelete }: Props) {
  const [anchor, setAnchor] = useState<HTMLElement | null>(null);
  // Le menu se ferme avant d'agir : l'action peut ouvrir une fenêtre.
  const choose = (action: () => void) => () => {
    setAnchor(null);
    action();
  };

  return (
    <>
      <DrawerRow isSelected={isSelected} onClick={onOpen}>
        <Typography noWrap variant="body2" sx={{ flex: 1, minWidth: 0 }}>{chat.title}</Typography>
        {chat.pinned && <PushPin aria-label={CHATS.pinned} sx={{ fontSize: 16, color: "text.secondary" }} />}
        <IconButton size="small" aria-label={CHATS.menu} edge="end" sx={{ color: "text.secondary" }}
          onClick={(event) => {
            event.stopPropagation(); // ouvrir le menu n'ouvre pas la conversation
            setAnchor(event.currentTarget);
          }}>
          <MoreVert fontSize="small" />
        </IconButton>
      </DrawerRow>
      <Menu anchorEl={anchor} open={Boolean(anchor)} onClose={() => setAnchor(null)}
        slotProps={{ paper: { sx: { borderRadius: "12px", minWidth: 200 } } }}>
        <MenuItem onClick={choose(onPin)}>
          <ListItemIcon>{chat.pinned ? <PushPin fontSize="small" /> : <PushPinOutlined fontSize="small" />}</ListItemIcon>
          <ListItemText>{chat.pinned ? CHATS.unpin : CHATS.pin}</ListItemText>
        </MenuItem>
        <MenuItem onClick={choose(onRename)}>
          <ListItemIcon><EditOutlined fontSize="small" /></ListItemIcon>
          <ListItemText>{CHATS.rename}</ListItemText>
        </MenuItem>
        <MenuItem onClick={choose(onDelete)}>
          <ListItemIcon><DeleteOutline fontSize="small" /></ListItemIcon>
          <ListItemText>{CHATS.delete}</ListItemText>
        </MenuItem>
      </Menu>
    </>
  );
}
