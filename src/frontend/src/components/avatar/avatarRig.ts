/**
 * Branchement d'un modèle 3D (.glb) aux poses de l'avatar : on cherche les formes du visage
 * (blendshapes) par leurs noms usuels (ARKit, Ready Player Me, VRM) et les os de la tête. Un
 * modèle qui n'a pas une forme est simplement ignoré pour celle-ci : rien ne casse.
 */
import type { Bone, Mesh, Object3D } from "three";

/** Noms acceptés pour chaque expression, du plus courant au plus rare. */
export const MORPHS = {
  jaw: ["jawOpen", "mouthOpen", "viseme_aa"],
  smileLeft: ["mouthSmileLeft", "mouthSmile"],
  smileRight: ["mouthSmileRight"],
  blinkLeft: ["eyeBlinkLeft", "eyesClosed", "blink"],
  blinkRight: ["eyeBlinkRight"],
  wideLeft: ["eyeWideLeft"],
  wideRight: ["eyeWideRight"],
  browUp: ["browInnerUp", "browUp"],
} as const;

export type MorphName = keyof typeof MORPHS;

/** Les maillages qui ont des formes de visage. */
export function findFaceMeshes(root: Object3D): Mesh[] {
  const found: Mesh[] = [];
  root.traverse((node) => {
    const mesh = node as Mesh;
    if (mesh.isMesh && mesh.morphTargetDictionary && mesh.morphTargetInfluences) found.push(mesh);
  });
  return found;
}

/** Fixe une expression, de 0 à 1, sur tous les maillages qui la connaissent. */
export function setMorph(meshes: Mesh[], name: MorphName, value: number): void {
  for (const mesh of meshes) {
    const dictionary = mesh.morphTargetDictionary;
    const key = MORPHS[name].find((alias) => dictionary && alias in dictionary);
    if (key && dictionary && mesh.morphTargetInfluences) mesh.morphTargetInfluences[dictionary[key]] = value;
  }
}

/** L'os de la tête (« Head », « mixamorigHead »…), pour tourner le regard ; null s'il n'y en a pas. */
export function findHead(root: Object3D): Bone | null {
  let head: Bone | null = null;
  root.traverse((node) => {
    if (!head && /^(mixamorig:?)?head$/i.test(node.name)) head = node as Bone;
  });
  return head;
}

/** Les objets de la scène qui sautillent quand on touche l'avatar : tout nœud nommé « prop_… ». */
export function findProps(root: Object3D): Object3D[] {
  const props: Object3D[] = [];
  root.traverse((node) => {
    if (node.name.startsWith("prop_")) props.push(node);
  });
  return props;
}
