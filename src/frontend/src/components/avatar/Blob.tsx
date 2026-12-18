/** Brique de toute la scène 3D : une sphère aplatie, d'une couleur, avec un matériau doux. */
import type { Vec3 } from "../../types/ui";

/** Familles de matière : chacune règle brillance, velours et lueur interne (fausse transparence de la peau). */
export type Kind = "matte" | "skin" | "cloth" | "gloss" | "hair";

const KINDS: Record<Kind, Record<string, number | string>> = {
  matte: { roughness: 0.65 },
  skin: { roughness: 0.42, clearcoat: 0.25, clearcoatRoughness: 0.45, sheen: 0.25, sheenColor: "#ff9a6b", sheenRoughness: 0.5 },
  cloth: { roughness: 0.8, sheen: 0.4, sheenColor: "#4a5aa9", sheenRoughness: 0.6 },
  gloss: { roughness: 0.12, clearcoat: 1, clearcoatRoughness: 0.08 },
  hair: { roughness: 0.35, clearcoat: 0.6, clearcoatRoughness: 0.3, sheen: 1, sheenColor: "#7a4a3a", sheenRoughness: 0.4 },
};

interface Props {
  kind?: Kind;
  r: number;
  s?: Vec3;
  p?: Vec3;
  color: string;
  metal?: boolean;
  opacity?: number;
}

export function Blob({ r, s = [1, 1, 1], p = [0, 0, 0], color, metal = false, opacity = 1, kind = "matte" }: Props) {
  return (
    <mesh castShadow receiveShadow position={p} scale={s}>
      <sphereGeometry args={[r, 32, 24]} />
      <meshPhysicalMaterial color={color} metalness={metal ? 0.8 : 0} {...(metal ? { roughness: 0.25 } : KINDS[kind])}
        transparent={opacity < 1} opacity={opacity} />
    </mesh>
  );
}

/** Une boîte aux arêtes vives : bureau, ordinateur, calculatrice. */
export function Slab({ size, p, color, rotation = [0, 0, 0] }: { size: Vec3; p: Vec3; color: string; rotation?: Vec3 }) {
  return (
    <mesh castShadow receiveShadow position={p} rotation={rotation}>
      <boxGeometry args={size} />
      <meshStandardMaterial color={color} roughness={0.6} />
    </mesh>
  );
}
