/**
 * Carte d'exemple, façon « blog » : grands arrondis, dégradé pastel, titre en teinte foncée.
 * Un toucher envoie la phrase d'exemple (FR-001). La teinte aide à reconnaître l'opération
 * sans lire ; elle ne porte jamais seule le sens (icône et nom restent).
 */
import PaymentsRounded from "@mui/icons-material/PaymentsRounded";
import SellRounded from "@mui/icons-material/SellRounded";
import ShoppingBagRounded from "@mui/icons-material/ShoppingBagRounded";
import TrendingUpRounded from "@mui/icons-material/TrendingUpRounded";
import Box from "@mui/material/Box";
import ButtonBase from "@mui/material/ButtonBase";
import { STARTERS, TEXTS } from "../constants/texts";
import { CARD_TONES } from "./cardTones";

const ICONS = {
  sale: SellRounded,
  purchase: ShoppingBagRounded,
  expense: PaymentsRounded,
  gain: TrendingUpRounded,
} as const;

interface Props {
  starter: (typeof STARTERS)[number];
  onStart: (phrase: string) => void;
  /** Place dans la grille en croix : [colonne, ligne]. */
  cell: readonly [number, number];
}

export function StarterCard({ starter: { name, phrase, icon }, onStart, cell }: Props) {
  const Icon = ICONS[icon];
  const { light, dark } = CARD_TONES[icon];
  const paint = ({ from, to, ink }: typeof light) => ({
    background: `linear-gradient(160deg, ${from}, ${to})`,
    color: ink,
  });
  return (
    <Box data-reveal component="li" sx={{ display: "flex", gridColumn: cell[0], gridRow: cell[1] }}>
      <ButtonBase aria-label={`${TEXTS.tryIt} : ${name}`} onClick={() => onStart(phrase)}
        sx={{ width: 1, minHeight: 92, p: 1.5, borderRadius: "24px", flexDirection: "column",
          alignItems: "flex-start", justifyContent: "space-between", textAlign: "left", font: "inherit",
          fontWeight: 700, fontSize: "0.95rem", lineHeight: 1.2, transition: "transform .15s",
          ...paint(light), "[data-color-scheme='dark'] &": paint(dark),
          "&:active": { transform: "scale(.97)" },
          "&:focus-visible": { outline: "3px solid var(--palette-text-primary)", outlineOffset: 2 } }}>
        <Icon />
        {name}
      </ButtonBase>
    </Box>
  );
}
