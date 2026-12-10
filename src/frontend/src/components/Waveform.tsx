/** Onde en fils fins ; sa hauteur suit le volume du micro. */
import Box from "@mui/material/Box";
import gsap from "gsap";
import { useEffect, useRef, type RefObject } from "react";
import { canAnimate } from "../hooks/useReveal";

const WIDTH = 600;
const HEIGHT = 120;
const LINES = 26;

function draw(context: CanvasRenderingContext2D, time: number, volume: number) {
  context.clearRect(0, 0, WIDTH, HEIGHT);
  for (let line = 0; line < LINES; line += 1) {
    context.beginPath();
    for (let x = 0; x <= WIDTH; x += 6) {
      const envelope = Math.sin((Math.PI * x) / WIDTH) ** 2;
      const wave = Math.sin(x / 55 + time + line * 0.11) + 0.5 * Math.sin(x / 23 - time * 1.4 + line * 0.07);
      context.lineTo(x, HEIGHT / 2 + wave * envelope * (9 + volume * 18) * (0.4 + line / LINES));
    }
    context.strokeStyle = `hsla(${8 + line * 1.4}, 85%, 62%, 0.32)`;
    context.stroke();
  }
}

interface Props {
  level: RefObject<() => number>;
  isPaused: boolean;
}

export function Waveform({ level, isPaused }: Props) {
  const canvas = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    // Sans animation (réglage de l'appareil ou tests), l'onde n'est pas dessinée en continu.
    if (!canAnimate()) return;
    const context = canvas.current?.getContext("2d");
    if (!context) return;
    let volume = 0;
    const frame = (time: number) => {
      volume += (level.current() - volume) * 0.15;
      draw(context, time * 1.6, volume);
    };
    frame(gsap.ticker.time);
    if (isPaused) return;
    gsap.ticker.add(frame);
    return () => gsap.ticker.remove(frame);
  }, [level, isPaused]);

  // Balise simple : Box prendrait `width` et `height` pour du style.
  return (
    <Box sx={{ width: 1, maxWidth: 420 }}>
      <canvas ref={canvas} width={WIDTH} height={HEIGHT} aria-hidden style={{ width: "100%", height: "auto" }} />
    </Box>
  );
}
