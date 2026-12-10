/**
 * Entrées coordonnées (GSAP) : les éléments marqués `data-reveal` arrivent l'un après l'autre.
 * Rien ne bouge si l'appareil demande moins d'animations.
 */
import { useGSAP } from "@gsap/react";
import gsap from "gsap";
import type { RefObject } from "react";
import type { RevealOptions } from "../types/ui";

gsap.registerPlugin(useGSAP);

export const canAnimate = () =>
  window.matchMedia?.("(prefers-reduced-motion: no-preference)").matches ?? false;

export function useReveal(scope: RefObject<Element | null>, options: RevealOptions = {}) {
  const { active = true, delay = 0, mark = "[data-reveal]" } = options;
  useGSAP(
    () => {
      const root = scope.current;
      if (!active || !root || !canAnimate()) return;
      const targets = root.matches(mark) ? [root] : Array.from(root.querySelectorAll(mark));
      if (!targets.length) return;
      gsap.from(targets, {
        y: 22,
        autoAlpha: 0,
        duration: 0.55,
        delay,
        ease: "power3.out",
        stagger: 0.07,
        clearProps: "all",
      });
    },
    { scope, dependencies: [active], revertOnUpdate: true },
  );
}
