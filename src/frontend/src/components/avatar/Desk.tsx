/**
 * Le bureau et les objets posés dessus : grand plan en bois qui sort du cadre, ordinateur de trois
 * quarts au premier plan, mug, pot à crayons, calculatrice. Les objets sautillent quand
 * l'assistante est contente (un toucher) ; la vapeur du mug monte doucement. Rien n'est lié au micro.
 */
import { useFrame } from "@react-three/fiber";
import { useRef } from "react";
import type { Group } from "three";
import { canAnimate } from "../../hooks/useReveal";
import type { AvatarState } from "../../types/ui";
import { poseFor } from "./avatarPose";
import { Blob, Slab } from "./Blob";
import { Room } from "./Room";

const TOP = -0.85; // dessus du bureau
const STEAM = [0, 1, 2];
const KEYS = Array.from({ length: 12 }, (_, i) => ({ x: ((i % 3) - 1) * 0.11, z: (Math.floor(i / 3) - 1.5) * 0.11 }));
const PENCILS = [{ x: -0.06, c: "#E8B04B", t: -0.2 }, { x: 0, c: "#F2E8D8", t: 0.05 }, { x: 0.06, c: "#E8694B", t: 0.25 }];

/** Ombre de contact : une tache sombre aplatie sous un objet. */
function Contact({ x, z, w, d }: { x: number; z: number; w: number; d: number }) {
  return <Blob r={0.5} s={[w, 0.01, d]} p={[x, TOP + 0.005, z]} color="#2A1A10" opacity={0.28} />;
}

export function Desk({ state }: { state: AvatarState }) {
  const props = useRef<Group>(null);
  const steam = useRef<Array<Group | null>>([]);
  const sparks = useRef<Group>(null);

  useFrame(({ clock }) => {
    const t = clock.elapsedTime;
    const animate = canAnimate();
    if (props.current) props.current.position.y = poseFor(state, 0, animate ? t : 0).bounce;
    if (animate) {
      steam.current.forEach((puff, i) => {
        const phase = (t * 0.35 + i / STEAM.length) % 1;
        puff?.position.set(Math.sin(phase * 6 + i) * 0.03, phase * 0.4, 0);
        puff?.scale.setScalar(0.4 + phase * 0.7);
      });
    }
    sparks.current?.scale.setScalar(state === "happy" ? 1 : 0.001);
  });

  return (
    <group>
      <Room />
      <Slab size={[3.6, 0.5, 2.6]} p={[0, TOP - 0.25, 0.5]} color="#C99356" />
      <Slab size={[3.6, 0.02, 2.6]} p={[0, TOP - 0.01, 0.5]} color="#D8A468" />
      <Slab size={[3.6, 0.04, 0.05]} p={[0, TOP - 0.02, 1.8]} color="#E9BC84" />
      <Contact x={-1.1} z={1.0} w={1.4} d={1.3} />
      <Contact x={1.0} z={0.95} w={0.4} d={0.45} />
      <Contact x={0.4} z={1.15} w={0.5} d={0.7} />
      <group ref={props}>
        {/* Ordinateur de trois quarts : dos de l'écran vers nous, comme sur la référence. */}
        <group position={[-0.9, TOP, 0.95]} rotation={[0, 0.5, 0]} scale={0.8}>
          <Slab size={[1.15, 0.05, 0.8]} p={[0, 0.025, 0]} color="#8E93A0" />
          <Slab size={[1.0, 0.012, 0.55]} p={[0, 0.045, 0.05]} color="#2B2F3A" />
          {KEYS.map((key, i) => (
            <Slab key={i} size={[0.07, 0.012, 0.07]} p={[key.x * 1.8, 0.055, key.z * 1.2 + 0.1]} color="#5A5F6E" />
          ))}
          <group position={[0, 0.04, -0.4]} rotation={[-0.3, 0, 0]}>
            <Slab size={[1.15, 0.78, 0.05]} p={[0, 0.39, 0]} color="#9AA0AD" />
            <Slab size={[1.19, 0.82, 0.02]} p={[0, 0.39, 0.03]} color="#2B2F3A" />
            <Blob r={0.07} s={[1, 1, 0.1]} p={[0, 0.4, -0.025]} color="#E3B04B" metal />
          </group>
        </group>
        {/* Pot à crayons, derrière l'ordinateur. */}
        <group position={[-1.6, TOP + 0.15, 0.35]}>
          <mesh castShadow>
            <cylinderGeometry args={[0.14, 0.13, 0.3, 20]} />
            <meshStandardMaterial color="#E86F2C" roughness={0.6} />
          </mesh>
          {PENCILS.map((pencil) => (
            <mesh key={pencil.x} position={[pencil.x, 0.28, 0]} rotation={[0, 0, pencil.t]} castShadow>
              <cylinderGeometry args={[0.014, 0.014, 0.32, 8]} />
              <meshStandardMaterial color={pencil.c} />
            </mesh>
          ))}
        </group>
        {/* Mug sombre avec vapeur. */}
        <group position={[1.0, TOP + 0.16, 0.95]}>
          <mesh castShadow>
            <cylinderGeometry args={[0.17, 0.15, 0.32, 28]} />
            <meshPhysicalMaterial color="#5B4238" roughness={0.3} clearcoat={0.8} clearcoatRoughness={0.15} />
          </mesh>
          <mesh position={[0.2, 0, 0]} castShadow>
            <torusGeometry args={[0.09, 0.025, 10, 20]} />
            <meshPhysicalMaterial color="#5B4238" roughness={0.3} clearcoat={0.8} />
          </mesh>
          {STEAM.map((i) => (
            <group key={i} ref={(node) => { steam.current[i] = node; }} position={[0, 0.2, 0]}>
              <Blob r={0.04} s={[1, 1.4, 1]} color="#FFFFFF" opacity={0.3} />
            </group>
          ))}
        </group>
        {/* Calculatrice. */}
        <group position={[0.4, TOP + 0.03, 1.15]} rotation={[0, 0.25, 0]}>
          <Slab size={[0.36, 0.06, 0.5]} p={[0, 0, 0]} color="#2B2F3A" />
          <Slab size={[0.26, 0.012, 0.1]} p={[0, 0.036, -0.17]} color="#C9D7C0" />
          {KEYS.map((key, i) => (
            <Slab key={i} size={[0.07, 0.016, 0.07]} p={[key.x * 0.85, 0.04, key.z * 0.85 + 0.1]} color={i === 11 ? "#E8694B" : "#5A5F6E"} />
          ))}
        </group>
      </group>
      <group ref={sparks} position={[-0.95, 0.85, 0.2]}>
        {[-0.5, 0, 0.5].map((angle) => (
          <mesh key={angle} position={[Math.sin(angle) * 0.18, Math.cos(angle) * 0.18, 0]} rotation={[0, 0, -angle]}>
            <capsuleGeometry args={[0.018, 0.1, 4, 8]} />
            <meshStandardMaterial color="#F2A93B" emissive="#F2A93B" emissiveIntensity={0.4} />
          </mesh>
        ))}
      </group>
    </group>
  );
}
