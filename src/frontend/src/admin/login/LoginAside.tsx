/** Panneau photo de la page de connexion (FR-028) : l'image remplit toute la hauteur, la phrase
 * se lit sur un voile sombre neutre. Effets : zoom lent de la photo, phrase qui monte (GSAP),
 * coupés si l'appareil demande moins d'animations. Caché sur petit écran. */
import { useGSAP } from "@gsap/react";
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import gsap from "gsap";
import { useRef } from "react";
import { ADMIN } from "../../constants/texts";
import { canAnimate, useReveal } from "../../hooks/useReveal";

export function LoginAside() {
  const root = useRef<HTMLElement>(null);
  const photo = useRef<HTMLImageElement>(null);
  useReveal(root, { delay: 0.5 });
  useGSAP(
    () => {
      if (!photo.current || !canAnimate()) return;
      gsap.fromTo(photo.current, { scale: 1.12 }, { scale: 1, duration: 2.4, ease: "power2.out" });
    },
    { scope: root },
  );

  return (
    <Box component="aside" ref={root} sx={{
      display: { xs: "none", md: "block" }, position: "relative", overflow: "hidden", bgcolor: "action.hover",
    }}>
      <Box component="img" ref={photo} src="/images/admin/login.webp" alt="" sx={{
        position: "absolute", inset: 0, width: 1, height: 1, objectFit: "cover", objectPosition: "60% 40%",
      }} />
      <Box aria-hidden sx={{ position: "absolute", inset: 0, background: "linear-gradient(to top, rgba(0,0,0,0.72), rgba(0,0,0,0) 55%)" }} />
      <Box sx={{ position: "absolute", left: 0, right: 0, bottom: 0, p: 5, color: "#fff" }}>
        <Typography data-reveal sx={{ fontSize: 14, color: "rgba(255,255,255,0.8)", mb: 1 }}>{ADMIN.asideKicker}</Typography>
        <Typography data-reveal component="p" sx={{ fontSize: 32, lineHeight: 1.2, fontWeight: 500, letterSpacing: "-0.01em", maxWidth: 480 }}>
          {ADMIN.asideTitle}
        </Typography>
      </Box>
    </Box>
  );
}
