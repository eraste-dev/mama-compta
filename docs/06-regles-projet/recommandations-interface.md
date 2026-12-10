# Recommandations pour l'interface

Version 0.1 — 2026-12-10. À lire avant tout travail sur le front.

## 1. Méthode (décision du 10/12)
- **Front écrit sur mesure**, sans template acheté.
- **Design par itérations** : une version, des captures, des retours, jusqu'à validation par Eraste puis par le Lead.
- **Bibliothèque éprouvée plutôt que code maison.**

## 2. Dépendances
Avant d'en ajouter une : elle remplace un vrai travail, licence MIT ou équivalente, entretenue, sans télémétrie ni appel externe, version figée, `npm audit` propre.

| Besoin | Candidat (versions et licences à vérifier à l'installation) |
|---|---|
| Base | React, Vite, TypeScript strict |
| Style et composants | MUI 7 avec le thème Minimal Free (choisi le 10/12) ; direction : très minimaliste, clair et sombre, mobile d'abord ; un écran à la fois, même sur PC ; animations GSAP coordonnées ; effets de texte sur les grands titres seulement ; jamais de montant animé chiffre par chiffre |
| Icônes | lucide-react |
| Données de l'API | TanStack Query, validation Zod |
| Tests | Vitest, Testing Library |

Polices et images servies par l'application, jamais depuis un site tiers.

## 3. Deux publics, deux écrans
| Écran | Public | Principe |
|---|---|---|
| Simulateur | Démo et équipe | Une **conversation** sur un téléphone : c'est ce que vivra la commerçante sur WhatsApp |
| Suivi coach | Coach lettré, sur ordinateur | Liste claire : activité, dernier échange, vocaux en erreur (FR-020) |

La commerçante n'installe aucune application (NFR-009). La maquette actuelle montre une application avec accueil et bilan : **ne pas la présenter comme le produit** ; en reprendre le style. Ne pas copier le logo ni la marque WhatsApp.

## 4. Pour des personnes qui lisent peu ou pas
- La voix d'abord : tout message important est audible (NFR-008).
- Peu de texte ; icône **et** couleur **et** voix, jamais la couleur seule.
- Une action principale par écran ; pas de menus ni de navigation profonde ; pas de saisie au clavier côté commerçante.
- Gros boutons (au moins 48 px), fort contraste, lisible au soleil.
- Montants en grand, avec séparateur de milliers et « F ».
- Retour immédiat après chaque action ; l'erreur propose de recommencer.
- Les icônes et les mots sont **à tester avec des commerçantes** : leur sens n'est pas universel.
- Vouvoiement.

Les études citées portent surtout sur l'Inde, les Philippines et l'Afrique du Sud : à vérifier pour la Côte d'Ivoire.

## 5. Références (consultées le 2026-12-10)
- [Medhi Thies, conception pour utilisateurs peu lettrés (2015)](https://courses.cs.washington.edu/courses/cse490c/18au/readings/medhi-thies-2015.pdf)
- [Medhi et al., interfaces mobiles pour novices peu lettrés](https://www.microsoft.com/en-us/research/wp-content/uploads/2016/02/ToCHI2711_Medhi.pdf)
- [Microsoft Research, interfaces pour utilisateurs peu lettrés](https://www.microsoft.com/en-us/research/project/uis-low-literate-users/)
- [Dukawalla, assistant vocal pour petits commerces à Nairobi](https://arxiv.org/abs/2505.05170v1)
- [Composants de discussion shadcn/ui](https://ui.shadcn.com/docs/changelog/2026-06-chat-components)
