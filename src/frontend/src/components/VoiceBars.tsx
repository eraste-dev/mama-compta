/**
 * Onde de la voix (FR-001) : fines barres qui se dressent avec le volume réel du micro, du
 * lavande au corail. En silence, ou en pause, elles retombent en une ligne de points, immobile :
 * rien ne bouge si personne ne parle, sinon l'application aurait l'air d'écouter en continu.
 * Le mouvement est coupé si l'appareil demande moins d'animations.
 */
import Box from "@mui/material/Box";
import gsap from "gsap";
import { useEffect, useRef, type RefObject } from "react";
import { canAnimate } from "../hooks/useReveal";

interface Props {
  level: RefObject<() => number>;
  isPaused: boolean;
}

const BARS = 33;
const MIN = 4; // hauteur d'une barre au repos (un point)
const MAX = 72;
const FROM = [156, 147, 245]; // lavande
const TO = [233, 105, 75]; // corail

/** Teinte de la barre `index`, du lavande (gauche) au corail (droite). */
const colorAt = (index: number) => {
  const part = index / (BARS - 1);
  return `rgb(${FROM.map((from, channel) => Math.round(from + (TO[channel] - from) * part)).join(",")})`;
};

/** Poids de chaque barre : plus haut au centre, irrégulier. Fixe, sans aléa à chaque rendu. */
const WEIGHTS = Array.from({ length: BARS }, (_, index) => {
  const bell = Math.exp(-(((index - BARS / 2) / (BARS / 2.2)) ** 2));
  return bell * (0.6 + 0.4 * Math.abs(Math.sin(index * 1.7)));
});

export function VoiceBars({ level, isPaused }: Props) {
  const bars = useRef<Array<HTMLElement | null>>([]);

  useEffect(() => {
    if (!canAnimate() || isPaused) return;
    let volume = 0;
    const frame = (time: number) => {
      volume += (Math.min(level.current() * 1.8, 1) - volume) * 0.25;
      bars.current.forEach((bar, index) => {
        // Le « tremblement » ne vit que si la voix est là : à volume nul, chaque barre reste au repos.
        const wobble = 0.75 + 0.25 * Math.sin(time * 9 + index * 0.9);
        gsap.set(bar, { height: MIN + (MAX - MIN) * volume * WEIGHTS[index] * wobble });
      });
    };
    gsap.ticker.add(frame);
    return () => {
      gsap.ticker.remove(frame);
      bars.current.forEach((bar) => gsap.set(bar, { clearProps: "height" }));
    };
  }, [level, isPaused]);

  return (
    <Box aria-hidden sx={{ display: "flex", alignItems: "center", justifyContent: "center", gap: "5px", height: MAX,
      opacity: isPaused ? 0.45 : 1, transition: "opacity .2s" }}>
      {WEIGHTS.map((_, index) => (
        <Box key={index} ref={(node: HTMLElement | null) => { bars.current[index] = node; }}
          sx={{ width: 4, height: MIN, borderRadius: 99, bgcolor: colorAt(index) }} />
      ))}
    </Box>
  );
}
