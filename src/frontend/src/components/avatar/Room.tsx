/**
 * Le décor du fond (sans mur : le fond de la page fait office de mur) : fenêtre ensoleillée, plante et pile de livres. Il place l'assistante
 * dans un vrai bureau (comme une comptable à son poste), pas sur un présentoir.
 */
import type { Vec3 } from "../../types/ui";
import { Blob, Slab } from "./Blob";

const LEAVES: Array<{ p: Vec3; r: number; rot: number }> = [
  { p: [0, 0.35, 0], r: 0.0, rot: 0 }, { p: [-0.18, 0.2, 0], r: 0.0, rot: 0.6 }, { p: [0.18, 0.22, 0], r: 0.0, rot: -0.6 },
  { p: [-0.1, 0.5, 0], r: 0.0, rot: 0.25 }, { p: [0.12, 0.55, 0], r: 0.0, rot: -0.3 },
];
const BOOKS = [
  { w: 0.62, h: 0.1, c: "#C4432B" }, { w: 0.55, h: 0.12, c: "#F2E8D8" }, { w: 0.58, h: 0.1, c: "#2F4A8A" },
];

export function Room() {
  return (
    <group>
      {/* Fenêtre : ciel clair, croisillons. */}
      <group position={[-0.95, 0.65, -1.65]}>
        <Slab size={[1.7, 1.5, 0.05]} p={[0, 0, 0]} color="#C9BBA6" />
        <mesh position={[0, 0, 0.03]}>
          <planeGeometry args={[1.55, 1.35]} />
          <meshBasicMaterial color="#CFEBFF" toneMapped={false} />
        </mesh>
        <Slab size={[0.05, 1.4, 0.04]} p={[0, 0, 0.05]} color="#C9BBA6" />
        <Slab size={[1.6, 0.05, 0.04]} p={[0, 0.1, 0.05]} color="#C9BBA6" />
        <Slab size={[0.5, 0.5, 0.01]} p={[-0.4, -0.35, 0.04]} color="#E6F5FF" />
        <Slab size={[0.4, 0.75, 0.01]} p={[0.45, -0.25, 0.04]} color="#E6F5FF" />
      </group>
      {/* Plante en pot, à droite derrière l'épaule. */}
      <group position={[1.25, -0.4, -1.1]}>
        <mesh castShadow>
          <cylinderGeometry args={[0.17, 0.12, 0.3, 20]} />
          <meshStandardMaterial color="#E8E1D6" roughness={0.6} />
        </mesh>
        {LEAVES.map((leaf, i) => (
          <group key={i} position={[leaf.p[0], leaf.p[1], 0]} rotation={[0, 0, leaf.rot]}>
            <Blob r={0.17} s={[0.55, 1.9, 0.25]} p={[0, 0.2, 0]} color={i % 2 ? "#3F8F5A" : "#2F7A4C"} />
          </group>
        ))}
      </group>
      {/* Livres sur le bureau, à droite. */}
      <group position={[1.4, -0.8, 0.05]} rotation={[0, -0.25, 0]}>
        {BOOKS.map((book, i) => (
          <Slab key={i} size={[book.w, book.h, 0.4]} p={[0, 0.05 + BOOKS.slice(0, i).reduce((sum, b) => sum + b.h, 0), 0]} color={book.c} />
        ))}
      </group>
    </group>
  );
}
