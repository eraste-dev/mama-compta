/**
 * Le modèle 3D de l'assistant (fichier .glb), animé par la pose (`poseFor`) : bouche et sourire
 * selon la parole, yeux qui clignent, tête qui suit le doigt, objets de la scène qui sautillent
 * à la joie. Le modèle est centré et mis à l'échelle tout seul : il suffit de déposer le fichier.
 * Pattern : State (la pose découle de l'état) + Adapter (noms de formes du visage, voir avatarRig).
 */
import { useFrame, useLoader } from "@react-three/fiber";
import { useMemo, useRef, type RefObject } from "react";
import { Box3, MathUtils, Vector3 } from "three";
import { GLTFLoader } from "three/addons/loaders/GLTFLoader.js";
import { canAnimate } from "../../hooks/useReveal";
import type { AvatarState, Pointer } from "../../types/ui";
import { MODEL_URL } from "./modelUrl";
import { findFaceMeshes, findHead, findProps, setMorph } from "./avatarRig";
import { poseFor } from "./avatarPose";

const FIT_HEIGHT = 3.1; // hauteur de la scène une fois mise à l'échelle

interface Props {
  state: AvatarState;
  level: RefObject<() => number>;
  pointer: RefObject<Pointer>;
}

export function AvatarModel({ state, level, pointer }: Props) {
  const gltf = useLoader(GLTFLoader, MODEL_URL);
  const rig = useMemo(() => {
    gltf.scene.traverse((node) => { node.castShadow = true; node.receiveShadow = true; });
    const box = new Box3().setFromObject(gltf.scene);
    const size = box.getSize(new Vector3());
    const center = box.getCenter(new Vector3());
    const scale = FIT_HEIGHT / (size.y || 1);
    const head = findHead(gltf.scene);
    const props = findProps(gltf.scene);
    return {
      scale, offset: center.multiplyScalar(-scale), head,
      baseHead: head ? head.rotation.clone() : null,
      meshes: findFaceMeshes(gltf.scene),
      props: props.map((node) => ({ node, baseY: node.position.y })),
    };
  }, [gltf]);
  const cur = useRef({ rotY: 0, rotX: 0, tilt: 0, open: 0, smile: 0.45, wide: 1, brow: 0 });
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
    c.wide = go(c.wide, pose.eyeWide, 8);
    c.brow = go(c.brow, pose.browLift, 6);

    // Clignement : toutes les 3 à 6 s, 0,18 s ; yeux plissés quand l'assistant est content.
    const b = blink.current;
    if (animate && t > b.next) { b.start = t; b.next = t + 3 + Math.random() * 3; }
    const shut = b.start >= 0 && t - b.start < 0.18 ? Math.sin(((t - b.start) / 0.18) * Math.PI) : 0;
    const lid = MathUtils.clamp(shut + Math.max(0, 1 - pose.eyeWide) * 2, 0, 1);

    if (rig.head && rig.baseHead) {
      rig.head.rotation.set(rig.baseHead.x + c.rotX, rig.baseHead.y + c.rotY, rig.baseHead.z + c.tilt);
    }
    setMorph(rig.meshes, "jaw", c.open);
    setMorph(rig.meshes, "smileLeft", c.smile);
    setMorph(rig.meshes, "smileRight", c.smile);
    setMorph(rig.meshes, "blinkLeft", lid);
    setMorph(rig.meshes, "blinkRight", lid);
    setMorph(rig.meshes, "wideLeft", Math.max(0, c.wide - 1) * 3);
    setMorph(rig.meshes, "wideRight", Math.max(0, c.wide - 1) * 3);
    setMorph(rig.meshes, "browUp", c.brow);
    rig.props.forEach(({ node, baseY }) => { node.position.y = baseY + pose.bounce; });
  });

  return <primitive object={gltf.scene} scale={rig.scale} position={rig.offset} />;
}
