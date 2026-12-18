/**
 * Bras du personnage : manche du blazer de l'épaule au poignet, puis main posée sur le bureau.
 * Les bras sont continus avec les épaules (pas de formes flottantes) et attachés à la pose du buste.
 */
import { useMemo } from "react";
import { Quaternion, Vector3 } from "three";
import type { Vec3 } from "../../types/ui";
import { Blob } from "./Blob";

const NAVY = "#1F2A5A";
const SKIN = "#8A5638";
const UP = new Vector3(0, 1, 0);

/** Capsule tendue entre deux points : position au milieu, rotation vers la direction. */
function useLimb(from: Vec3, to: Vec3) {
  return useMemo(() => {
    const a = new Vector3(...from);
    const dir = new Vector3(...to).sub(a);
    const mid = a.clone().addScaledVector(dir, 0.5);
    return { length: dir.length(), position: mid.toArray() as Vec3, quaternion: new Quaternion().setFromUnitVectors(UP, dir.normalize()) };
  }, [from, to]);
}

function Arm({ side }: { side: -1 | 1 }) {
  const shoulder: Vec3 = [side * 0.78, -0.42, 0.05];
  const wrist: Vec3 = [side * 0.5, -0.74, 0.95];
  const limb = useLimb(shoulder, wrist);
  return (
    <group>
      <Blob r={0.3} s={[1, 1.1, 1]} p={shoulder} color={NAVY} kind="cloth" />
      <mesh castShadow receiveShadow position={limb.position} quaternion={limb.quaternion}>
        <capsuleGeometry args={[0.2, limb.length - 0.2, 8, 20]} />
        <meshPhysicalMaterial color={NAVY} roughness={0.8} sheen={0.4} sheenColor="#4a5aa9" />
      </mesh>
      <Blob r={0.14} s={[1.1, 0.55, 1.1]} p={[wrist[0], wrist[1] - 0.04, wrist[2] + 0.05]} color={SKIN} kind="skin" />
      {[-0.1, -0.034, 0.034, 0.1].map((dx) => (
        <Blob key={dx} r={0.045} s={[0.8, 0.7, 1.5]} p={[wrist[0] + dx, wrist[1] - 0.06, wrist[2] + 0.2 - Math.abs(dx) * 0.4]} color={SKIN} kind="skin" />
      ))}
    </group>
  );
}

export function Arms() {
  return (
    <group>
      <Arm side={-1} />
      <Arm side={1} />
    </group>
  );
}
