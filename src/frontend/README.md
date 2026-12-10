# Interface de Maman Compta

React, Vite, TypeScript et MUI. Mobile d'abord, deux colonnes sur ordinateur, mode clair et sombre.
Accueil : grande question et cartes d'exemple ; saisie « voix d'abord » (le clavier sur demande). Un écran à la fois (conversation avec écoute intégrée, suivi), barre en haut, animations GSAP (coupées si l'appareil demande moins de mouvement).
Sur ordinateur, tiroir épinglé ou réduit en icônes (choix mémorisé) ; zones défilantes avec SimpleBar.
La voix n'est pas encore comprise : l'écran d'écoute lit seulement le volume du micro, sans rien
enregistrer ni envoyer. La saisie la remplace.

## Lancer
L'API doit tourner (`just up` à la racine). Puis, avec Bun :

```bash
cd src/frontend
bun install
bun run test      # types et tests
bun run dev       # http://127.0.0.1:5173
```

## Organisation
| Dossier de `src/` | Rôle |
|---|---|
| `views/` | Les écrans : conversation et suivi |
| `components/` | Affichage |
| `hooks/`, `services/` | État et appels à l'API |
| `types/`, `constants/` | Contrats et libellés |
| `theme/` | Thème repris de Minimal Free |

Règles : [recommandations d'interface](../../docs/06-regles-projet/recommandations-interface.md).

## Origine du thème
`src/theme/` vient de [Minimal Free](https://github.com/minimal-ui-kit/material-kit-react)
(commit `69e780a`), licence MIT conservée dans `LICENSE-minimal.md`. Changements : retrait de la
référence à `@mui/lab` et correction d'un type dans `core/components.tsx`. Les couleurs de Maman
Compta sont à part, dans `theme/app-theme.ts`.
