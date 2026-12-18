# Avatar de l'assistant : état, fonctionnement et comment le modifier

Version 0.2 — 2026-12-18. **À lire avant de toucher à l'avatar** (code, modèle 3D, image ou script Blender).

## 1. En bref
L'accueil affiche un avatar de « Maman Compta » (FR-001, FR-010) qui **suit le doigt, cligne des yeux, écoute (selon le volume réel du micro), parle (bouche) et sourit au toucher**. Règle imposée par l'équipe : **rien ne bouge sous l'effet du son sauf si l'utilisatrice parle réellement** (sinon l'application a l'air d'écouter en continu).

Le modèle actuel est **un buste 3D simplifié** (comptable à son bureau, avec un mug), généré **par script Blender**. Il est volontairement simple : le visage « Pixar » demande un artiste (voir §6).

## 2. Ordre de repli (du meilleur au plus simple)
`Avatar.tsx` choisit, au chargement, la première option disponible :

1. **Modèle 3D** `src/frontend/public/models/avatar.glb` (actuel, 2 Mo).
2. **Image réaliste animée en 2,5D** `public/models/avatar-photo.png` via `PhotoAvatar.tsx` (respiration, tête inclinée, mâchoire selon le micro). **Provenance de l'image à confirmer (fictive ou libre de droits) avant toute mise en ligne** ; sans accord, ne pas publier.
3. **Personnage dessiné en code** (`Character.tsx`, `Desk.tsx`, `Room.tsx`, `Arms.tsx`, `Blob.tsx`) quand aucun fichier n'existe mais que WebGL fonctionne : prototype de secours.
4. **Orbe** (`AssistantOrb.tsx`) sans WebGL ou en cas d'erreur.

Le fichier est détecté par une requête `HEAD` (le serveur de développement répond 200 avec la page d'accueil pour un fichier absent : on exige un type qui n'est pas `text/html`).

## 3. Code côté application (`src/frontend/src/components/avatar/`)
| Fichier | Rôle |
|---|---|
| `Avatar.tsx` | Choisit le repli, gère le clic (état « happy » 1,6 s si l'assistante est au repos), garde-fou d'erreur. |
| `AvatarScene.tsx` | Canvas Three.js (react-three-fiber), lumières, suivi du pointeur ; choisit modèle `.glb` ou personnage en code. |
| `AvatarModel.tsx` | Charge le `.glb`, le centre et le met à l'échelle (`FIT_HEIGHT`), applique la pose : tête (nœud `Head`), expressions, objets `prop_*`. |
| `avatarPose.ts` | **Fonction pure** `poseFor(état, volume, temps)` : bouche, sourire, regard, inclinaison, sourcils, saut. Testable sans 3D. |
| `avatarRig.ts` | Adapter : trouve les formes du visage par leurs noms (ARKit/RPM/VRM), le nœud `Head`, les `prop_*`. |
| `PhotoAvatar.tsx` | Variante image 2,5D. |
| `modelUrl.ts` | Chemins `MODEL_URL` et `PHOTO_URL`. |
| `SceneEnvironment.tsx` | Mini studio de lumière généré en code (aucun fichier). |

États : `idle | listening | thinking | speaking | happy` (`TalkView` les déduit de l'écoute, de l'envoi et de la lecture vocale). Le volume du micro est partagé par une seule référence (`useMicrophone`). Patterns : State, Adapter, Proxy (chargement à la demande).

## 4. Le modèle 3D est fabriqué par script (`tools/avatar/`)
**Prérequis :** Blender 5.3 (gratuit ; installé sur le poste de dev avec `winget install --id BlenderFoundation.Blender -e`).

**Reconstruire le modèle :**
```
"C:\Program Files\Blender Foundation\Blender 5.3\blender.exe" -b --python tools/avatar/build.py -- --glb src/frontend/public/models/avatar.glb --png tools/avatar/out/preview.png
```
(`--png` produit un aperçu de contrôle, `--glb` le fichier livré ; les chemins doivent être **absolus, avec `/` ou `\\`**, sinon Blender les résout depuis `C:\`.)

| Module | Contenu |
|---|---|
| `build.py` | Chef d'orchestre : construit la scène, aperçu, export. Position et taille de la tête : `HEAD_POS`, `HEAD_SCALE`. |
| `geometry.py` | Formes en listes de sommets : `blob` (sphère / boîte arrondie), `torus`, `tube`, `place`, `keep_faces`. Pas de `bpy.ops` : l'ordre des sommets est stable. |
| `meshing.py` | Fusionne les formes en un objet, UV par axe dominant, **expressions (shape keys)** : `add_key`, `set_basis`, `front_y`. |
| `face.py` | Tête, yeux, sourcils, lèvres, dents, narines, cheveux, lunettes, créoles + les 8 expressions. |
| `body.py` | Blazer, blouse, cou, bras, mains (4 doigts + pouce), bouton, poches. |
| `props.py` | Bureau et mug (le reste du décor a été retiré volontairement). |
| `materials.py` | Matières PBR (couleur, rugosité, métal, vernis, velours, lueur). |
| `textures.py` | Textures peintes par code : tissu en chevron, mèches, bois, peau. |

**Repère :** Blender Z vers le haut, visage vers **-Y** (devient +Z dans glTF). Tête en repère local de rayon 1, mise à l'échelle par le nœud `Head`.

**Contrat avec le code de l'application (à ne pas casser) :**
- Nœud nommé exactement **`Head`**, parent du visage, des cheveux et des lunettes.
- Expressions (noms ARKit) sur le maillage `Face` : `jawOpen`, `mouthSmileLeft/Right`, `eyeBlinkLeft/Right`, `eyeWideLeft/Right`, `browInnerUp`. **Toutes à 0 au repos** (Blender 5 les met à 1 par défaut : `add_key` les remet à 0).
- Objets qui sautillent : nommés `prop_*` (ici `prop_mug`), origine posée sur le bureau.
- Contraintes d'export : `.glb`, ≤ 3 Mo, **pas de Draco ni Meshopt** (la CSP bloque le WebAssembly), textures JPEG, aucune lumière ni caméra.

**Pièges déjà rencontrés (ne pas refaire) :**
- Les retouches successives sur les proportions, la teinte de peau et la taille des lunettes ont **dégradé** le rendu (lunettes invisibles, peau trop sombre, bois trop foncé) : toujours **comparer à l'aperçu précédent** et garder une sauvegarde (`tools/avatar/out/backup/`).
- Les teintes se lisent plus claires dans l'application que dans Blender (lumières Three.js) : juger sur la capture de l'application, pas seulement sur l'aperçu.
- Avant d'ajouter du détail, vérifier le **poids** (≤ 3 Mo) ; baisser la résolution des formes dans `geometry.py` si besoin.

## 5. Remplacer le modèle par celui d'un artiste
Déposer le `.glb` au même endroit (`public/models/avatar.glb`) : aucune modification du code. Le cahier des charges à lui remettre est **`cahier-des-charges-artiste-3d.md`** (même dossier) : contraintes techniques, noms des formes, droits, critères de réception. Les tests d'intégration à faire à la réception y sont listés.

## 6. Limites connues et pistes
- Le visage reste simple (formes lisses) ; l'écart avec l'illustration de référence ne se comble qu'avec un artiste 3D ou un outil image-vers-3D, puis retouche.
- La bouche suit le **volume**, pas les vrais phonèmes ; la synchronisation fine attend la vraie voix de l'assistante (TTS).
- Jamais essayé avec un vrai micro ni sur un vrai téléphone d'entrée de gamme (à faire).
- Les tests automatiques de l'accueil sont à mettre à jour (suspendus pendant les retouches d'interface).
- Le modèle ne contient pas le texte « Maman Compta » (retiré pour limiter la redondance) : à remettre sur une plaque ou une tasse si l'identité visuelle le demande.

## 7. Règles de conduite
- **Personnage inventé** : jamais le visage d'une personne réelle sans accord écrit ; aucune vraie photo envoyée à un service en ligne.
- Teint, tenue et coiffure à valider avec le Lead et quelques commerçantes.
- Tout service payant (modèle sur mesure, générateur) : **coût à faire valider** avant achat.
- Licences : CC0, ou CC-BY avec mention de l'auteur ; rien sans licence claire.
