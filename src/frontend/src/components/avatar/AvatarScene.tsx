/**
 * Scène 3D de l'avatar : un fond transparent, trois lumières chaudes et le modèle. Chargée à la
 * demande (voir Avatar) : Three.js ne pèse que si l'avatar s'affiche. Le regard suit le doigt ou
 * la souris, seulement quand ils bougent.
 */
import { Canvas } from "@react-three/fiber";
import { useEffect, useRef, type RefObject } from "react";
import type { AvatarState, Pointer } from "../../types/ui";
import { AvatarModel } from "./AvatarModel";
import { Character } from "./Character";
import { Desk } from "./Desk";
import { SceneEnvironment } from "./SceneEnvironment";

interface Props {
  state: AvatarState;
  level: RefObject<() => number>;
  /** Vrai si un modèle .glb est déposé : il remplace le personnage dessiné en code. */
  hasModel: boolean;
}

const clamp = (value: number) => Math.min(1, Math.max(-1, value));

export default function AvatarScene({ state, level, hasModel }: Props) {
  const pointer = useRef<Pointer>({ x: 0, y: 0 });

  useEffect(() => {
    const onMove = (event: PointerEvent) => {
      pointer.current = {
        x: clamp((event.clientX / window.innerWidth - 0.5) * 2),
        y: clamp((event.clientY / window.innerHeight - 0.5) * 2),
      };
    };
    window.addEventListener("pointermove", onMove);
    return () => window.removeEventListener("pointermove", onMove);
  }, []);

  return (
    <Canvas shadows="soft" dpr={[1, 1.5]} camera={{ position: [0, 0.3, 6.9], fov: 30 }} gl={{ alpha: true, antialias: true, powerPreference: "low-power" }}
      style={{ width: "100%", height: "100%", touchAction: "manipulation" }}>
      <hemisphereLight args={["#fff4e8", "#c9a98a", 0.45]} />
      <directionalLight position={[0, -1, 4]} intensity={0.3} color="#ffd9bf" />
      <SceneEnvironment />
      <directionalLight position={[2, 3, 4]} intensity={1.5} color="#fff1e6" castShadow shadow-mapSize={[1024, 1024]}
        shadow-camera-left={-3} shadow-camera-right={3} shadow-camera-top={3} shadow-camera-bottom={-3} shadow-bias={-0.0004} shadow-radius={6} />
      <directionalLight position={[-3, 2, -2]} intensity={1.6} color="#9ec5ff" />
      {hasModel ? (
        <AvatarModel state={state} level={level} pointer={pointer} />
      ) : (
        <group>
          <group position={[0, 0.05, -0.3]}><Character state={state} level={level} pointer={pointer} /></group>
          <Desk state={state} />
        </group>
      )}
    </Canvas>
  );
}
