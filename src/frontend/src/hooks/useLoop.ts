/** Mouvements continus (halo du micro de l'écran d'écoute), coupés si l'appareil demande moins d'animations. */
import { useGSAP } from "@gsap/react";
import gsap from "gsap";
import type { RefObject } from "react";
import { canAnimate } from "./useReveal";

function useLoop(target: RefObject<Element | null>, to: gsap.TweenVars) {
  useGSAP(() => {
    if (!canAnimate()) return;
    gsap.to(target.current, { ...to, ease: "sine.inOut", yoyo: true, repeat: -1 });
  });
}

export const useBreathing = (target: RefObject<Element | null>) =>
  useLoop(target, { scale: 1.2, opacity: 0.55, duration: 1.6 });
