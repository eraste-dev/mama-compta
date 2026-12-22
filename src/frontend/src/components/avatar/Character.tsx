/**
 * Personnage 3D de l'assistante (dessiné en code, volumes simples) : chignon de tresses, lunettes,
 * créoles dorées, blazer marine. Sa pose vient de `poseFor` : bouche et sourire à la
 * parole, yeux qui clignent, tête qui suit le doigt, sourcils qui se lèvent à l'écoute.
 * Pattern : State (la pose découle de l'état de l'assistant).
 */
import { useFrame } from "@react-three/fiber";
import { useRef, type RefObject } from "react";
import { MathUtils, type Group } from "three";
import { canAnimate } from "../../hooks/useReveal";
import type { AvatarState, Pointer } from "../../types/ui";
import { poseFor } from "./avatarPose";
import { Arms } from "./Arms";
import { Blob, Slab } from "./Blob";

const SKIN = "#8A5638";
const SHADE = "#744530";
const HAIR = "#2A1712";
const NAVY = "#1F2A5A";
const SHIRT = "#FFFFFF";
const GOLD = "#E3B04B";
const DARK = "#1C1210";
const LIP = "#7A2E2B";
const BLUSH = "#E8806A";
const WHITE = "#FFF8F0";

interface Props {
  state: AvatarState;
  level: RefObject<() => number>;
  pointer: RefObject<Pointer>;
}

export function Character({ state, level, pointer }: Props) {
  const head = useRef<Group>(null);
  const lids = useRef<Array<Group | null>>([]);
  const pupils = useRef<Array<Group | null>>([]);
  const brows = useRef<Array<Group | null>>([]);
  const smile = useRef<Group>(null);
  const mouth = useRef<Group>(null);
  const cur = useRef({ rotY: 0, rotX: 0, tilt: 0, open: 0, smile: 0.45, brow: 0, lookX: 0, lookY: 0 });
  const blink = useRef({ next: 2.5, start: -1 });

  useFrame(({ clock }, delta) => {
    const t = clock.elapsedTime;
    const animate = canAnimate();
    const pose = poseFor(state, level.current(), animate ? t : 0);
    const k = animate ? 1 : 100; // sans animation : la pose est prise tout de suite
    const c = cur.current;
    const go = (from: number, to: number, speed: number) => MathUtils.damp(from, to, speed * k, delta);
    c.rotY = go(c.rotY, pose.lookX * 0.3 + pointer.current.x * 0.35, 5);
    c.rotX = go(c.rotX, pose.lookY * 0.25 + pointer.current.y * 0.2, 5);
    c.tilt = go(c.tilt, pose.tilt, 4);
    c.open = go(c.open, pose.mouthOpen, 14);
    c.smile = go(c.smile, pose.smile, 6);
    c.brow = go(c.brow, pose.browLift, 6);
    c.lookX = go(c.lookX, pose.lookX * 0.5 + pointer.current.x * 0.6, 8);
    c.lookY = go(c.lookY, pose.lookY * 0.5 - pointer.current.y * 0.4, 8);

    // Clignement : toutes les 3 à 6 s, 0,18 s ; yeux plissés quand l'assistante est contente.
    const b = blink.current;
    if (animate && t > b.next) { b.start = t; b.next = t + 3 + Math.random() * 3; }
    const shut = b.start >= 0 && t - b.start < 0.18 ? Math.sin(((t - b.start) / 0.18) * Math.PI) : 0;
    const lid = MathUtils.clamp(shut + Math.max(0, 1 - pose.eyeWide) * 2, 0.02, 1);

    head.current?.rotation.set(c.rotX, c.rotY, c.tilt);
    lids.current.forEach((eyelid) => eyelid?.scale.set(1, lid, 1));
    pupils.current.forEach((pupil) => pupil?.position.set(c.lookX * 0.03, -c.lookY * 0.025, 0.035));
    brows.current.forEach((brow) => brow?.position.setY(0.17 + c.brow * 0.05));
    if (smile.current) {
      smile.current.visible = c.open < 0.16;
      smile.current.scale.set(1 + c.smile * 0.25, 0.15 + c.smile * 0.85, 1);
    }
    if (mouth.current) {
      mouth.current.visible = c.open >= 0.16;
      mouth.current.scale.set(1, 0.2 + c.open * 1.1, 1);
    }
  });

  return (
    <group>
      {/* Buste : épaules, blazer, chemise en V, écusson. */}
      <Blob r={0.7} s={[1.3, 1.05, 0.72]} p={[0, -0.85, 0]} color={NAVY} kind="cloth" />
      <Arms />
      <Blob r={0.3} s={[0.55, 1, 0.3]} p={[0, -0.5, 0.4]} color={SHIRT} />
      {[-1, 1].map((side) => (
        <Slab key={side} size={[0.17, 0.75, 0.05]} p={[side * 0.22, -0.52, 0.45]} color="#18214A" rotation={[0, 0, side * 0.32]} />
      ))}
      <mesh castShadow receiveShadow position={[0, -0.12, 0]}>
        <cylinderGeometry args={[0.17, 0.2, 0.4, 24]} />
        <meshPhysicalMaterial color={SHADE} roughness={0.42} sheen={0.6} sheenColor="#ff9a6b" />
      </mesh>
      <group ref={head} position={[0, 0.4, 0]} scale={0.88}>
        <Blob r={0.6} s={[1, 1.1, 0.95]} color={SKIN} kind="skin" />
        <Blob r={0.63} s={[1.03, 1.0, 1.0]} p={[0, 0.1, -0.13]} color={HAIR} kind="hair" />
        <Blob r={0.22} s={[1, 0.9, 1]} p={[0, 0.78, -0.12]} color={HAIR} kind="hair" />
        {[0, 1, 2].map((ring) => (
          <mesh castShadow receiveShadow key={ring} position={[0, 0.78, -0.12]} rotation={[Math.PI / 2 + ring * 0.5, ring * 0.9, 0]}>
            <torusGeometry args={[0.2, 0.03, 8, 24]} />
            <meshStandardMaterial color="#4A2A1E" roughness={0.8} />
          </mesh>
        ))}
        {[-1, 1].map((side) => (
          <group key={side}>
            <Blob r={0.09} s={[0.6, 1, 0.8]} p={[side * 0.6, -0.04, 0]} color={SHADE} kind="skin" />
            <mesh castShadow receiveShadow position={[side * 0.62, -0.16, 0.02]} rotation={[0, Math.PI / 2, 0]}>
              <torusGeometry args={[0.07, 0.011, 8, 24]} />
              <meshPhysicalMaterial color={GOLD} metalness={1} roughness={0.15} clearcoat={1} />
            </mesh>
            <Blob r={0.1} s={[1, 0.7, 0.3]} p={[side * 0.34, -0.19, 0.5]} color={BLUSH} opacity={0.7} />
          </group>
        ))}
        <Blob r={0.07} p={[0, -0.13, 0.6]} s={[1, 0.9, 0.8]} color={SHADE} kind="skin" />
        {[-1, 1].map((side, i) => (
          <group key={`eye${side}`} position={[side * 0.22, 0, 0.53]}>
            <Blob r={0.075} s={[1, 1.1, 0.6]} color={WHITE} kind="gloss" />
            <group ref={(node) => { pupils.current[i] = node; }}>
              <Blob r={0.058} s={[1, 1, 0.5]} color="#5A3320" kind="gloss" />
              <Blob r={0.032} s={[1, 1, 0.5]} p={[0, 0, 0.012]} color={DARK} />
              <Blob r={0.012} p={[0.02, 0.025, 0.03]} color="#FFFFFF" />
            </group>
            <group ref={(node) => { lids.current[i] = node; }} position={[0, 0.094, 0.01]}>
              <Blob r={0.095} s={[1, 1.05, 0.7]} p={[0, -0.094, 0]} color={SKIN} />
            </group>
            <group ref={(node) => { brows.current[i] = node; }} position={[0, 0.17, 0.03]} rotation={[0, 0, side * -0.12]}>
              <mesh castShadow receiveShadow rotation={[0, 0, Math.PI / 2]}>
                <capsuleGeometry args={[0.016, 0.13, 4, 8]} />
                <meshStandardMaterial color={DARK} roughness={0.8} />
              </mesh>
            </group>
            <mesh castShadow receiveShadow position={[0, 0, 0.05]}>
              <torusGeometry args={[0.115, 0.02, 12, 32]} />
              <meshPhysicalMaterial color="#E3B04B" metalness={1} roughness={0.15} clearcoat={1} />
            </mesh>
          </group>
        ))}
        <Slab size={[0.1, 0.022, 0.022]} p={[0, 0.02, 0.58]} color={GOLD} />
        <group ref={smile} position={[0, -0.22, 0.54]} rotation={[0, 0, Math.PI]}>
          <mesh>
            <torusGeometry args={[0.1, 0.017, 8, 24, Math.PI]} />
            <meshPhysicalMaterial color={LIP} roughness={0.25} clearcoat={1} clearcoatRoughness={0.1} />
          </mesh>
        </group>
        <group ref={mouth} position={[0, -0.27, 0.53]} visible={false}>
          <Blob r={0.085} s={[1.1, 1, 0.4]} color={LIP} kind="gloss" />
        </group>
      </group>
    </group>
  );
}
