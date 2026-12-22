/** Liens communs au tiroir déplié et à la barre d'icônes. */
import AutoAwesomeOutlined from "@mui/icons-material/AutoAwesomeOutlined";
import BarChartRounded from "@mui/icons-material/BarChartRounded";
import { TEXTS } from "../constants/texts";

export const NAV_LINKS = [
  { screen: "follow", name: TEXTS.follow, Icon: BarChartRounded },
  { screen: "pricing", name: TEXTS.pricing, Icon: AutoAwesomeOutlined },
] as const;
