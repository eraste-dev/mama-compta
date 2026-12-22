# Cahier des charges : avatar 3D de « Maman Compta »

Document à remettre à l'artiste 3D (freelance ou studio). Il décrit **ce qu'il faut livrer, comment le fichier sera utilisé et comment nous le recevrons**. Version du 18/12/2026.

## 1. Le projet en deux phrases

Maman Compta est une comptable vocale sur WhatsApp et sur le web, pour des commerçantes de marché peu lettrées. Son avatar apparaît au centre de l'écran d'accueil : il écoute, réfléchit, parle et sourit. Il doit rassurer au premier regard : chaleureux, sérieux, humain.

## 2. Ce que nous attendons

Un personnage 3D **stylisé semi-réaliste** (tendance « film d'animation soigné », ni caricature ni photo), un **buste assis à son bureau**, avec son décor, **animable en temps réel dans un navigateur de téléphone**.

Image de référence pour le ton et l'ambiance : fournie séparément avec ce document (illustration fictive). Elle donne la scène, les couleurs et la pose, **pas les traits d'un visage à copier** (voir §8).

### 2.1 Le personnage

- Femme noire d'une cinquantaine d'années, **personnage fictif** : le visage doit être inventé, sans ressembler à une personne réelle.
- Chignon haut, lunettes rondes fines à monture dorée, créoles dorées, léger sourire, regard direct vers l'écran.
- Blazer bleu nuit, blouse blanche avec nœud, poignets blancs.
- Mains posées sur le bureau, doigts articulés : l'une près d'une calculatrice, l'autre près de l'ordinateur.
- Peau, cheveux et tissus crédibles (matières PBR), sans effet « plastique ».

### 2.2 La scène

Posée sur le **fond de la page** : **pas de mur, pas de sol, pas de lumière ni de caméra dans le fichier.** Le fond reste transparent.

| Objet | Nom du nœud dans le fichier | Remarque |
|---|---|---|
| Fenêtre à moulure crème | `window` | statique, derrière le personnage |
| Bureau en bois | `desk` | grand plateau, sort légèrement du cadre à gauche et à droite |
| Ordinateur portable, de trois quarts, au premier plan | `prop_laptop` | dos de l'écran vers nous |
| Mug marron | `prop_mug` | |
| Calculatrice | `prop_calculator` | |
| Pot à crayons | `pencil_pot` | |
| Pile de livres (bleu, crème, rouge) | `books` | |
| Plante verte en pot blanc | `plant` | |

Les objets `prop_*` sautillent quand l'assistante est contente : **leur point d'origine doit être posé sur le bureau**, à la base de l'objet.

## 3. Animation : ce que le code attend

Nous animons le modèle **dans le code** (Three.js). Il n'y a **pas d'animation à livrer**, seulement une structure qui s'y prête.

### 3.1 Expressions du visage (blend shapes / morph targets)

Un ou plusieurs maillages du visage portent ces formes, **avec exactement ces noms** (convention ARKit) :

| Nom | Usage |
|---|---|
| `jawOpen` | bouche qui s'ouvre quand elle parle (déplacement de la mâchoire **et** intérieur de bouche visible) |
| `mouthSmileLeft`, `mouthSmileRight` | sourire |
| `eyeBlinkLeft`, `eyeBlinkRight` | clignement (paupières qui se ferment entièrement) |
| `eyeWideLeft`, `eyeWideRight` | yeux grands ouverts (attention) |
| `browInnerUp` | sourcils relevés |

Souhaités en plus (optionnels, à chiffrer à part) : `mouthFunnel`, `mouthPucker`, `mouthClose`, `cheekSquintLeft/Right`, `browDownLeft/Right`, `eyeLookInLeft/Right`, `eyeLookOutLeft/Right`.

**Au repos (tous les curseurs à 0), le visage est au repos avec un léger sourire.** Aucune forme ne doit être réglée à une valeur non nulle dans le fichier exporté.

Les dents et la langue doivent suivre `jawOpen` pour que la bouche ouverte soit crédible.

### 3.2 Tête

- Un nœud nommé exactement **`Head`**, à la base du crâne, qui **contient** visage, cheveux, lunettes et boucles d'oreilles. Le code le fait pivoter (regard qui suit le doigt, inclinaison à l'écoute).
- Le cou doit se déformer proprement jusqu'à ±15° de rotation sur chaque axe, sans trou ni étirement visible. Les cheveux et le chignon suivent la tête.
- Les yeux (globes) sont des objets à part, de préférence orientables.

### 3.3 Axes et échelle

- Format glTF 2.0, **axe Y vers le haut**, unités en mètres, personnage tourné vers **+Z**, à l'échelle réelle (buste d'environ 0,6 m de large).
- Origine du fichier au sol, centrée sur le bureau.
- Transformations appliquées (échelle 1, rotation 0 sur chaque objet).

## 4. Contraintes techniques (strictes)

Le fichier s'ouvre sur des **téléphones d'entrée de gamme**, en 3G/4G, avec une politique de sécurité qui interdit certaines techniques.

| Contrainte | Valeur |
|---|---|
| Format | `.glb` (glTF 2.0 binaire) |
| **Poids total** | **≤ 3 Mo** (idéal : 2 Mo) |
| Triangles | ≤ 40 000 au total, dont ≤ 15 000 pour la tête |
| Textures | ≤ 1024 × 1024 chacune, **JPEG ou PNG**, ≤ 6 textures au total |
| Matières | PBR métal/rugosité (couleur, rugosité, métal, normale, vernis `KHR_materials_clearcoat` ou velours `KHR_materials_sheen` si utile) |
| **Compression** | **Interdit : Draco, Meshopt, KTX2/Basis.** Notre serveur bloque le WebAssembly. Le fichier doit s'ouvrir avec le chargeur glTF standard de Three.js |
| Morph targets | ≤ 20, stockés en « sparse » si possible pour économiser le poids |
| Lumières, caméras | **aucune** dans le fichier |
| Squelette | facultatif ; si présent, ≤ 60 os, et le nœud `Head` doit rester un nœud simple |

## 5. Ce que vous livrez

1. `avatar.glb` conforme à ce document.
2. Le **fichier source** (`.blend` ou équivalent) avec les textures, pour que nous puissions faire évoluer le personnage (autre tenue, autre expression).
3. Une **image de rendu** de contrôle (face, fond uni).
4. Une courte **note de licence** (voir §8).

## 6. Comment nous recevons le travail

**Test d'intégration** (nous le faisons) : le fichier est déposé dans l'application, ce qui suffit à le charger. Nous vérifions :

- [ ] le modèle s'affiche, **centré et entier**, sur un écran de téléphone de 360 px de large ;
- [ ] les 7 expressions obligatoires fonctionnent, curseur de 0 à 1, sans déformation laide ;
- [ ] la bouche ouverte montre une intérieur crédible (dents, langue) ;
- [ ] la tête tourne de ±15° sans défaut au cou ni aux cheveux ;
- [ ] les objets `prop_*` sautillent depuis leur base sans traverser le bureau ;
- [ ] poids ≤ 3 Mo, aucune extension de compression ;
- [ ] il se charge en moins de 3 s en 4G, et reste fluide (30 images par seconde) sur un téléphone d'entrée de gamme.

Nous vous renvoyons une liste de corrections si un critère n'est pas rempli. **Une série de retouches est incluse** dans le prix (à convenir ensemble).

## 7. Calendrier et prix

À convenir. Nous avons besoin d'un **devis détaillé** : visage + expressions, corps + mains, décor, textures, retouches incluses. Merci d'indiquer clairement ce qui est optionnel (§3.1, expressions supplémentaires).

## 8. Droits et conditions (obligatoires)

- **Cession complète** à notre équipe des droits sur le modèle, les textures et le fichier source, **sans limite de durée ni de territoire**, y compris l'usage commercial et la modification.
- **Aucune ressemblance avec une personne réelle.** Le visage est une création originale. Merci de **ne pas partir de la photo d'une personne réelle**, ni de scans ou de modèles dont la licence ne permet pas l'usage commercial.
- **Aucun élément sous licence tierce** non déclaré. Si vous utilisez des bibliothèques de modèles ou de textures, indiquez lesquelles et leur licence (CC0 ou équivalent commercial uniquement).
- Si vous utilisez des **outils d'IA générative** pour une partie du travail, dites-le et lesquels ; nous nous réservons de refuser ce qui n'est pas clair sur les droits.
- **Confidentialité** : le projet et les fichiers ne sont pas à publier avant notre accord.

## 9. Références techniques côté projet

- Contraintes détaillées et noms des formes : [`avatar-3d.md`](avatar-3d.md).
- Un **prototype de contrôle** (formes simples, sans finition) est disponible dans le dépôt : il montre la structure attendue (nœuds `Head`, `prop_*`, noms des expressions). Il sert d'illustration technique, **pas de modèle de style**.
- Contact : à renseigner par l'équipe avant envoi.
