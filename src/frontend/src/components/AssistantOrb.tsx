/**
 * Orbe de l'assistant (FR-010) : une bille de verre aux couleurs de la marque, posée au centre
 * de l'accueil. Dessinée en CSS, IMMOBILE : elle ne bouge jamais d'elle-même, sinon
 * l'application aurait l'air d'écouter en continu (vie privée). Décorative (cachée aux lecteurs
 * d'écran).
 */
import Box from "@mui/material/Box";

const sphere = {
  position: "absolute",
  inset: 0,
  borderRadius: "50%",
  background: [
    "radial-gradient(circle at 31% 24%, rgba(255,255,255,.95) 0 5%, rgba(255,255,255,0) 17%)", // reflet
    "radial-gradient(circle at 72% 78%, rgba(176,170,255,.9) 0, rgba(176,170,255,0) 46%)", // bord lavande
    "radial-gradient(circle at 50% 52%, #FFF4EA 0, #FFD3BB 28%, #F4906F 62%, #C4432B 100%)", // cœur pêche à corail
  ].join(", "),
  boxShadow: [
    "inset -14px -18px 34px rgba(110,40,70,.35)",
    "inset 10px 12px 26px rgba(255,255,255,.65)",
    "0 24px 48px -12px rgba(196,67,43,.45)",
  ].join(", "),
} as const;

export function AssistantOrb({ size = 220 }: { size?: number }) {
  return (
    <Box aria-hidden sx={{ position: "relative", width: size, height: size }}>
      <Box sx={{ position: "absolute", inset: "-28%", borderRadius: "50%", filter: "blur(18px)",
        background: "radial-gradient(closest-side, rgba(244,144,111,.5), rgba(244,144,111,0))" }} />
      <Box sx={sphere} />
    </Box>
  );
}
