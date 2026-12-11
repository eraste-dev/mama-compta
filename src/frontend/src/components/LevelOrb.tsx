/**
 * Indicateur d'écoute (FR-001) : un disque plein dont l'anneau s'élargit avec le volume de la voix.
 * Prouve à la commerçante qu'on l'entend, sans texte. Volontairement plat.
 */
import Box from "@mui/material/Box";
import gsap from "gsap";
import { useEffect, useRef, type RefObject } from "react";
import { canAnimate } from "../hooks/useReveal";

interface Props {
  level: RefObject<() => number>;
  isPaused: boolean;
}

export function LevelOrb({ level, isPaused }: Props) {
  const ring = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!canAnimate() || isPaused) return;
    let volume = 0;
    const frame = () => {
      volume += (level.current() - volume) * 0.18;
      gsap.set(ring.current, { scale: 1 + volume * 0.9, opacity: 0.25 + volume * 0.6 });
    };
    gsap.ticker.add(frame);
    return () => {
      gsap.ticker.remove(frame);
      gsap.set(ring.current, { clearProps: "all" });
    };
  }, [level, isPaused]);

  return (
    <Box sx={{ position: "relative", display: "grid", placeItems: "center", width: 120, height: 120, my: 1 }}>
      <Box ref={ring} aria-hidden sx={{ position: "absolute", width: 72, height: 72, borderRadius: "50%",
        border: "3px solid", borderColor: "primary.main", opacity: 0.25 }} />
      <Box aria-hidden sx={{ width: 72, height: 72, borderRadius: "50%", bgcolor: "primary.main",
        opacity: isPaused ? 0.45 : 1 }} />
    </Box>
  );
}
