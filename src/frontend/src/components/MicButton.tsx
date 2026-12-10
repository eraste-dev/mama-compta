/** Micro, action principale : gros bouton corail d'où partent des ondes. */
import { useGSAP } from "@gsap/react";
import MicRounded from "@mui/icons-material/MicRounded";
import Box from "@mui/material/Box";
import ButtonBase from "@mui/material/ButtonBase";
import gsap from "gsap";
import { useRef } from "react";
import { TEXTS } from "../constants/texts";
import { canAnimate } from "../hooks/useReveal";

const button = (size: number) => ({
  position: "relative",
  width: size,
  height: size,
  borderRadius: "50%",
  color: "primary.contrastText",
  background: "linear-gradient(150deg, var(--palette-primary-light), var(--palette-primary-main) 60%)",
  boxShadow: "0 14px 30px -8px rgba(196,67,43,.55)",
  transition: "transform .2s",
  "&:active": { transform: "scale(.94)" },
  "&:focus-visible": { outline: "3px solid var(--palette-text-primary)", outlineOffset: 3 },
});

export function MicButton({ onClick, size = 88 }: { onClick: () => void; size?: number }) {
  const scope = useRef<HTMLDivElement>(null);
  useGSAP(
    () => {
      if (!canAnimate()) return;
      gsap.fromTo("[data-ripple]", { scale: 1, opacity: 0.5 },
        { scale: 1.75, opacity: 0, duration: 2.4, ease: "power1.out", repeat: -1, stagger: { each: 0.8, repeat: -1 } });
    },
    { scope },
  );

  return (
    <Box ref={scope} sx={{ position: "relative", width: size, height: size }}>
      {[0, 1, 2].map((ripple) => (
        <Box key={ripple} data-ripple aria-hidden sx={{ position: "absolute", inset: 0, borderRadius: "50%",
          bgcolor: "primary.light", opacity: 0 }} />
      ))}
      <ButtonBase aria-label={TEXTS.talk} onClick={onClick} sx={button(size)}>
        <MicRounded sx={{ fontSize: size * 0.45 }} />
      </ButtonBase>
    </Box>
  );
}
