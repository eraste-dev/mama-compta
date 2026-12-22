/**
 * Avatar de l'assistant, au centre de l'accueil (FR-001, FR-010) : le nom « Maman Compta » prend
 * vie. Il suit le regard, cligne des yeux, écoute avec le volume réel du micro, réfléchit, parle
 * quand la voix sort et sourit quand on le touche. Chargé à la demande ; sans WebGL ou en cas
 * d'erreur, l'orbe prend sa place : l'accueil ne casse jamais.
 * Pattern : Proxy (charge la scène 3D à la demande) + State (pose selon l'état).
 */
import Box from "@mui/material/Box";
import { Component, Suspense, lazy, useEffect, useState, type ReactNode, type RefObject } from "react";
import type { AvatarState } from "../../types/ui";
import { AssistantOrb } from "../AssistantOrb";
import { PhotoAvatar } from "./PhotoAvatar";
import { MODEL_URL, PHOTO_URL } from "./modelUrl";

const AvatarScene = lazy(() => import("./AvatarScene"));
const HAPPY_MS = 1600;

/** Vrai si le navigateur sait dessiner en 3D. */
const hasWebGL = (): boolean => {
  try {
    return !!document.createElement("canvas").getContext("webgl2") || !!document.createElement("canvas").getContext("webgl");
  } catch {
    return false;
  }
};

/**
 * Vrai si le fichier du modèle existe. Le serveur de développement répond « 200 » avec la page
 * d'accueil pour un fichier absent : on exige donc que ce ne soit pas du HTML.
 */
function useFileExists(url: string): boolean {
  const [found, setFound] = useState(false);
  useEffect(() => {
    let isCurrent = true;
    fetch(url, { method: "HEAD" })
      .then((response) => isCurrent && setFound(response.ok && !(response.headers.get("content-type") ?? "").includes("text/html")))
      .catch(() => isCurrent && setFound(false));
    return () => { isCurrent = false; };
  }, [url]);
  return found;
}

/** Garde-fou : une erreur 3D (pilote, mémoire) laisse l'orbe à la place, sans casser la page. */
class Fallback extends Component<{ children: ReactNode; size: number }, { failed: boolean }> {
  state = { failed: false };
  static getDerivedStateFromError() {
    return { failed: true };
  }
  componentDidCatch(error: unknown) {
    console.warn("Avatar 3D indisponible", error);
  }
  render() {
    return this.state.failed ? <AssistantOrb size={this.props.size * 0.85} /> : this.props.children;
  }
}

interface Props {
  state: AvatarState;
  level: RefObject<() => number>;
  size?: number;
}

export function Avatar({ state, level, size = 280 }: Props) {
  const [isHappy, setHappy] = useState(false);
  const [canDraw] = useState(hasWebGL);
  const hasModel = useFileExists(MODEL_URL);
  const hasPhoto = useFileExists(PHOTO_URL);
  useEffect(() => {
    if (!isHappy) return;
    const timer = window.setTimeout(() => setHappy(false), HAPPY_MS);
    return () => window.clearTimeout(timer);
  }, [isHappy]);

  const shownState = isHappy && state === "idle" ? "happy" : state;
  // Le modèle 3D passe avant l'image ; l'image sert de secours.
  if (hasPhoto && !hasModel) {
    return (
      <Box onPointerDown={() => setHappy(true)} sx={{ width: 1, maxWidth: 620, cursor: "pointer" }}>
        <PhotoAvatar state={shownState} level={level} />
      </Box>
    );
  }
  // Sans WebGL, l'orbe tient la place. Avec un .glb déposé, il remplace le personnage dessiné en code.
  if (!canDraw) return <AssistantOrb size={size * 0.85} />;
  // Un toucher fait sourire, sauf pendant l'écoute ou la parole, qui gardent la main.
  const shown = isHappy && state === "idle" ? "happy" : state;
  return (
    <Box onPointerDown={() => setHappy(true)} sx={{ width: 1, maxWidth: 520, aspectRatio: "1 / 1", cursor: "pointer" }}>
      <Fallback size={size}>
        <Suspense fallback={<AssistantOrb size={size * 0.85} />}>
          <AvatarScene state={shown} level={level} hasModel={hasModel} />
        </Suspense>
      </Fallback>
    </Box>
  );
}
