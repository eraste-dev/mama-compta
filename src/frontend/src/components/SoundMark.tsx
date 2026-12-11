/**
 * Signature sonore de l'accueil : sept barres d'onde, la centrale en corail (la voix).
 * Pourquoi : dit « ici on parle » sans mot, et reprend le dessin du logo. Elle respire
 * lentement ; rien ne bouge si l'appareil demande moins d'animations.
 */
import { useGSAP } from "@gsap/react";
import Box from "@mui/material/Box";
import gsap from "gsap";
import { useRef } from "react";
import { canAnimate } from "../hooks/useReveal";

const HEIGHTS = [26, 46, 70, 96, 62, 40, 22] as const;
const CENTER = 3;

export function SoundMark({ scale = 1 }: { scale?: number }) {
  const scope = useRef<HTMLDivElement>(null);
  useGSAP(
    () => {
      if (!canAnimate()) return;
      gsap.to("[data-bar]", { scaleY: 0.72, duration: 1.4, ease: "sine.inOut", yoyo: true, repeat: -1,
        stagger: { each: 0.12, repeat: -1, yoyo: true } });
    },
    { scope },
  );
  return (
    <Box ref={scope} aria-hidden sx={{ display: "flex", alignItems: "center", gap: `${9 * scale}px`, height: 100 * scale }}>
      {HEIGHTS.map((height, index) => (
        <Box key={index} data-bar sx={{ width: 13 * scale, height: height * scale, borderRadius: 99,
          bgcolor: index === CENTER ? "primary.main" : "text.primary",
          boxShadow: "0 8px 16px -6px rgba(34,26,24,.35)" }} />
      ))}
    </Box>
  );
}
