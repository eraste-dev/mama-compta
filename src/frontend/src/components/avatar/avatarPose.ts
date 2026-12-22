/**
 * Pose cible de l'avatar selon ce que fait l'assistant (FR-001, FR-010). Fonction pure : mêmes
 * entrées, même pose, donc facile à tester. L'avatar n'invente aucun mouvement : à l'écoute il
 * ne réagit qu'au volume réel du micro, et la bouche ne bouge que quand la voix sort.
 */
import type { AvatarPose, AvatarState } from "../../types/ui";

const NEUTRAL: AvatarPose = { lookX: 0, lookY: 0, tilt: 0, mouthOpen: 0, smile: 0.45, eyeWide: 1, browLift: 0, bounce: 0 };

/**
 * @param state ce que fait l'assistant.
 * @param level volume du micro, de 0 à 1 (utile seulement à l'écoute).
 * @param time secondes écoulées, pour les mouvements périodiques (parole, réflexion).
 * @returns la pose vers laquelle l'avatar glisse.
 */
export function poseFor(state: AvatarState, level: number, time: number): AvatarPose {
  switch (state) {
    case "listening": // attentif : yeux grands, sourcils levés, hoche la tête avec la voix
      return { ...NEUTRAL, eyeWide: 1.12 + level * 0.18, browLift: 0.35, lookY: 0.08 + level * 0.12, tilt: 0.05 };
    case "thinking": // regarde en haut à gauche et se balance doucement
      return { ...NEUTRAL, lookX: -0.45, lookY: -0.4, tilt: Math.sin(time * 1.4) * 0.06, browLift: 0.5, smile: 0.2 };
    case "speaking": { // bouche ouverte par à-coups, comme des syllabes
      const syllable = Math.abs(Math.sin(time * 10)) * (0.6 + 0.4 * Math.sin(time * 3.7));
      return { ...NEUTRAL, mouthOpen: 0.12 + 0.6 * syllable, smile: 0.3, browLift: 0.15 };
    }
    case "happy": // grand sourire, sourcils levés, petit saut
      return { ...NEUTRAL, smile: 1, browLift: 0.5, eyeWide: 0.9, bounce: Math.abs(Math.sin(time * 9)) * 0.05 };
    default:
      return NEUTRAL;
  }
}
