/** Écrans du back-office : une adresse, un libellé, une icône et un groupe (FR-028, FR-030, FR-031). */
import GroupOutlined from "@mui/icons-material/GroupOutlined";
import FactCheckOutlined from "@mui/icons-material/FactCheckOutlined";
import MonitorHeartOutlined from "@mui/icons-material/MonitorHeartOutlined";
import RecordVoiceOverOutlined from "@mui/icons-material/RecordVoiceOverOutlined";
import { ADMIN } from "../../constants/texts";
import type { NavGroup } from "../../types/ui";

export const NAV_GROUPS: NavGroup[] = [
  {
    label: ADMIN.navGroupManage,
    items: [
      { path: "/fournisseurs", label: ADMIN.navProviders, Icon: FactCheckOutlined },
      { path: "/vocaux", label: ADMIN.navReviews, Icon: RecordVoiceOverOutlined },
      { path: "/comptes", label: ADMIN.navAccounts, Icon: GroupOutlined },
    ],
  },
  { label: ADMIN.navGroupFollow, items: [{ path: "/logs", label: ADMIN.navLogs, Icon: MonitorHeartOutlined }] },
];

export const NAV = NAV_GROUPS.flatMap((group) => group.items);

/** Libellé de l'écran à cette adresse, pour le titre de la barre du haut. */
export const titleAt = (pathname: string): string => NAV.find((item) => pathname === item.path || pathname.startsWith(`${item.path}/`))?.label ?? ADMIN.brand;
