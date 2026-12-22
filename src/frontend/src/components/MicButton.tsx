/**
 * Micro, action principale : gros rond foncé, contrasté en plein soleil. Immobile : aucune onde
 * ni anneau qui bouge, sinon l'application aurait l'air d'écouter en continu (vie privée).
 */
import MicRounded from "@mui/icons-material/MicRounded";
import ButtonBase from "@mui/material/ButtonBase";
import { TEXTS } from "../constants/texts";

const button = (size: number) => ({
  width: size,
  height: size,
  borderRadius: "50%",
  color: "background.default",
  bgcolor: "text.primary",
  boxShadow: "0 10px 24px -10px rgba(34,26,24,.45)",
  transition: "transform .2s",
  "&:active": { transform: "scale(.94)" },
  "&:focus-visible": { outline: "3px solid var(--palette-text-primary)", outlineOffset: 3 },
});

export function MicButton({ onClick, size = 88 }: { onClick: () => void; size?: number }) {
  return (
    <ButtonBase aria-label={TEXTS.talk} onClick={onClick} sx={button(size)}>
      <MicRounded sx={{ fontSize: size * 0.45 }} />
    </ButtonBase>
  );
}
