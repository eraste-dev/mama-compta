/** Petite carte carrée d'exemple : un pictogramme en haut, son nom en bas. */
import PaymentsRounded from "@mui/icons-material/PaymentsRounded";
import SellRounded from "@mui/icons-material/SellRounded";
import ShoppingBagRounded from "@mui/icons-material/ShoppingBagRounded";
import TrendingUpRounded from "@mui/icons-material/TrendingUpRounded";
import WavingHandRounded from "@mui/icons-material/WavingHandRounded";
import Box from "@mui/material/Box";
import ButtonBase from "@mui/material/ButtonBase";
import { STARTERS, TEXTS } from "../constants/texts";

const ICONS = {
  hello: WavingHandRounded,
  sale: SellRounded,
  purchase: ShoppingBagRounded,
  expense: PaymentsRounded,
  gain: TrendingUpRounded,
} as const;

interface Props {
  starter: (typeof STARTERS)[number];
  onStart: (phrase: string) => void;
}

const card = {
  flex: "0 0 auto",
  width: 132,
  height: 128,
  p: 1.75,
  borderRadius: "22px",
  display: "flex",
  flexDirection: "column",
  alignItems: "flex-start",
  justifyContent: "space-between",
  textAlign: "left",
  font: "inherit",
  fontWeight: 600,
  lineHeight: 1.25,
  bgcolor: "background.paper",
  scrollSnapAlign: "start",
  "&:focus-visible": { outline: "3px solid var(--palette-text-primary)", outlineOffset: -3 },
};

export function StarterCard({ starter: { name, phrase, icon }, onStart }: Props) {
  const Icon = ICONS[icon];
  return (
    <Box data-reveal component="li" sx={{ display: "flex" }}>
      <ButtonBase aria-label={`${TEXTS.tryIt} : ${name}`} onClick={() => onStart(phrase)} sx={card}>
        <Icon color="primary" />
        {name}
      </ButtonBase>
    </Box>
  );
}
