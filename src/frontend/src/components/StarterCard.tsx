/**
 * Raccourci d'exemple : pastille ronde neutre (une seule couleur dans l'écran : le micro), icône, nom dessous (style « actions rapides »).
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

const ICONS = {
  sale: SellRounded,
  purchase: ShoppingBagRounded,
  expense: PaymentsRounded,
  gain: TrendingUpRounded,
} as const;

interface Props {
  starter: (typeof STARTERS)[number];
  onStart: (phrase: string) => void;
}

const SIZE = 68; // bien au-dessus des 48 px exigés pour les gros boutons

export function StarterCard({ starter: { name, phrase, icon }, onStart }: Props) {
  const Icon = ICONS[icon];
  return (
    <Box data-reveal component="li" sx={{ display: "flex", justifyContent: "center" }}>
      <ButtonBase aria-label={`${TEXTS.tryIt} : ${name}`} onClick={() => onStart(phrase)}
        sx={{ flexDirection: "column", gap: 1, width: 1, font: "inherit", borderRadius: "20px", alignItems: "center",
          "&:focus-visible": { outline: "3px solid var(--palette-text-primary)", outlineOffset: 2 },
          "&:active .starter-disc": { transform: "scale(.94)" } }}>
        <Box className="starter-disc" sx={{ width: SIZE, height: SIZE, borderRadius: "50%", display: "grid",
          placeItems: "center", transition: "transform .15s", bgcolor: "background.neutral",
          color: "text.primary" }}>
          <Icon />
        </Box>
        <Box component="span" sx={{ fontWeight: 700, fontSize: "0.85rem", lineHeight: 1.2, color: "text.primary" }}>
          {name}
        </Box>
      </ButtonBase>
    </Box>
  );
}
