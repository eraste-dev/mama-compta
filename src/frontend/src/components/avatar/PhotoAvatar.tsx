/**
 * Avatar « photo » (FR-001, FR-010) : une image réaliste de l'assistante, animée en 2,5D.
 * Respiration très douce, tête qui s'incline selon l'état, mâchoire qui bouge avec le volume du
 * micro (une copie floutée de la zone bouche/menton glisse vers le bas). Rien ne bouge sans
 * état ni son, sauf la respiration, et rien du tout si l'utilisateur réduit les animations.
 * Pattern : State (pose selon l'état) ; les styles sont écrits directement (pas de rendu React
 * à chaque image).
 */
import Box from "@mui/material/Box";
import { useEffect, useRef, type RefObject } from "react";
import { canAnimate } from "../../hooks/useReveal";
import type { AvatarState } from "../../types/ui";
import { poseFor } from "./avatarPose";
import { PHOTO_URL } from "./modelUrl";

const RATIO = "727 / 761"; // recadrage : 68 % de la largeur x 82 % de la hauteur, centré sur la comptable
const MOUTH = { x: 55, y: 50 }; // centre de la bouche, en % de l'image
const FADE = "linear-gradient(to right, transparent, #000 10%, #000 90%, transparent)";
const FADE_Y = "linear-gradient(to bottom, transparent, #000 10%, #000 88%, transparent)";
const JAW_MASK = `radial-gradient(ellipse 7% 5.5% at ${MOUTH.x}% ${MOUTH.y}%, #000 50%, transparent 100%)`;

interface Props {
  state: AvatarState;
  level: RefObject<() => number>;
}

export function PhotoAvatar({ state, level }: Props) {
  const wrap = useRef<HTMLDivElement>(null);
  const jaw = useRef<HTMLDivElement>(null);
  const stateRef = useRef(state);
  stateRef.current = state;

  useEffect(() => {
    let frame = 0;
    const start = performance.now();
    const cur = { open: 0, tilt: 0, x: 0 };
    const tick = (now: number) => {
      const t = (now - start) / 1000;
      const animate = canAnimate();
      const pose = poseFor(stateRef.current, level.current(), animate ? t : 0);
      const k = animate ? 0.18 : 1; // lissage ; sans animation : pose prise tout de suite
      cur.open += (pose.mouthOpen - cur.open) * Math.min(1, k * 1.6);
      cur.tilt += (pose.tilt - cur.tilt) * k;
      cur.x += (pose.lookX - cur.x) * k;
      const breath = animate ? 1 + 0.004 * Math.sin(t * 1.3) : 1;
      const glad = stateRef.current === "happy" ? 1.015 : 1;
      if (wrap.current) {
        wrap.current.style.transform =
          `translateX(${cur.x * 0.8}%) rotate(${cur.tilt * 22}deg) scale(${breath * glad})`;
      }
      if (jaw.current) {
        jaw.current.style.transform = `translateY(${cur.open * 1.4}%) scaleY(${1 + cur.open * 0.12})`;
      }
      frame = requestAnimationFrame(tick);
    };
    frame = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(frame);
  }, [level]);

  return (
    <Box sx={{ position: "relative", width: 1, aspectRatio: RATIO, overflow: "hidden",
      WebkitMaskImage: `${FADE}, ${FADE_Y}`, maskImage: `${FADE}, ${FADE_Y}`,
      WebkitMaskComposite: "source-in", maskComposite: "intersect" }}>
      <Box ref={wrap} role="img" aria-label="Votre comptable"
        sx={{ position: "absolute", width: "147%", height: "121.9%", left: "-32.3%", top: "-22%", transformOrigin: "55% 100%",
          willChange: "transform",
          backgroundImage: `url(${PHOTO_URL})`, backgroundSize: "100% 100%" }}>
        <Box ref={jaw} sx={{ position: "absolute", inset: 0, transformOrigin: `${MOUTH.x}% ${MOUTH.y - 3}%`,
          backgroundImage: `url(${PHOTO_URL})`, backgroundSize: "100% 100%",
          WebkitMaskImage: JAW_MASK, maskImage: JAW_MASK }} />
      </Box>
    </Box>
  );
}
