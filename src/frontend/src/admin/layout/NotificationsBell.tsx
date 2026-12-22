/** Cloche : le nombre de vocaux à vérifier et un raccourci vers la liste (FR-016). */
import NotificationsNoneOutlined from "@mui/icons-material/NotificationsNoneOutlined";
import Badge from "@mui/material/Badge";
import IconButton from "@mui/material/IconButton";
import Menu from "@mui/material/Menu";
import MenuItem from "@mui/material/MenuItem";
import Tooltip from "@mui/material/Tooltip";
import { useState } from "react";
import { useNavigate } from "react-router";
import { ADMIN } from "../../constants/texts";
import { useReviewCount } from "./useReviewCount";

export function NotificationsBell() {
  const [anchor, setAnchor] = useState<HTMLElement | null>(null);
  const navigate = useNavigate();
  const waiting = useReviewCount();
  const summary = waiting === 1 ? ADMIN.reviewsOne : ADMIN.reviewsMany.replace("{count}", String(waiting));
  const see = () => {
    setAnchor(null);
    navigate("/vocaux");
  };

  return (
    <>
      <Tooltip title={ADMIN.notifications}>
        <IconButton aria-label={ADMIN.notifications} onClick={(event) => setAnchor(event.currentTarget)}>
          <Badge color="primary" badgeContent={waiting} max={99}><NotificationsNoneOutlined fontSize="small" /></Badge>
        </IconButton>
      </Tooltip>
      <Menu anchorEl={anchor} open={anchor !== null} onClose={() => setAnchor(null)}
        slotProps={{ paper: { sx: { minWidth: 240, mt: 1 } } }}>
        {waiting === 0
          ? <MenuItem disabled>{ADMIN.noNotification}</MenuItem>
          : <MenuItem onClick={see}>{summary} · {ADMIN.reviewsSee}</MenuItem>}
      </Menu>
    </>
  );
}
