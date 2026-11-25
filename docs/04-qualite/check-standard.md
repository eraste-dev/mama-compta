# Check de fin de sprint : standard (v0.1)

> Standard commun. Chaque sprint en reçoit une copie à cocher dans `02-planning/sprints/Sx/check.md`. S'appuie sur `06-regles-projet/regles-projet.md` (§6.1 seuils, §6.4 documentation du code) et `strategie-tests-tdd.md` (Definition of Done). Évolue par rétrospective, comme les règles.
> **Bloquant** = le sprint n'est pas clos tant que ce n'est pas corrigé. **Important** = corriger ou noter en dette avec un coût estimé.

## 1. Qualité de code
| Point | Niveau |
|---|---|
| Seuils de taille et de complexité respectés (règles §6.1), aucun seuil bloquant dépassé | Bloquant |
| Linter, formateur et types stricts sans erreur | Bloquant |
| Montants en entiers de FCFA, jamais en décimaux flottants | Bloquant |
| Docstrings sur les modules et fonctions publiques, avec l'exigence couverte (`FR-xxx`) | Important |
| Pas de code commenté, pas de `TODO` sans carte, pas de nombre magique | Important |
| Messages destinés à l'utilisatrice dans le catalogue, jamais en dur | Important |
| Duplication du code nouveau ≤ 3 % | Important |

## 2. Tests
| Point | Niveau |
|---|---|
| Tests écrits avant le code sur le code déterministe (RED puis GREEN) | Bloquant |
| Tous les tests passent en intégration continue | Bloquant |
| Couverture ≥ 80 % sur le code déterministe nouveau | Bloquant |
| Scénarios `.feature` du sprint exécutés et verts | Important |
| Pour le probabiliste (STT, extraction) : mesure sur le jeu d'évaluation, aucune régression | Important |
| Cas d'erreur et cas limites testés (pas seulement le nominal) | Important |

## 3. Sécurité et données
| Point | Niveau |
|---|---|
| Aucun secret dans le dépôt (contrôle automatique actif) | Bloquant |
| Aucune donnée de personne réelle dans le dépôt, les logs ou les jeux de test | Bloquant |
| Entrées externes validées avant traitement | Bloquant |
| Aucune écriture sans confirmation explicite | Bloquant |
| Logs sans donnée personnelle ; erreurs jamais silencieuses | Important |
| Dépendances ajoutées justifiées, versions figées | Important |
| Revue sécurité du périmètre touché (entrées, stockage, voix, droits) | Important |

## 4. Revue
| Point | Niveau |
|---|---|
| Revue de code par un tiers faite, remarques traitées | Bloquant |
| Aucun problème critique ou majeur ouvert | Bloquant |
| Dette technique créée : notée avec un coût estimé | Important |

## 5. Fonctionnel
| Point | Niveau |
|---|---|
| Résultat démontrable du sprint présenté et fonctionnel | Bloquant |
| User cases du sprint exécutés ; colonnes d'observation et de validation remplies | Bloquant |
| Écarts relevés classés : corrigés, reportés, ou abandonnés (avec décision) | Important |

## 6. Documentation et suivi
| Point | Niveau |
|---|---|
| Documentation fonctionnelle du sprint à jour | Important |
| Traçabilité exigence → scénario → test mise à jour | Important |
| `ETAT-DU-PROJET.md` mis à jour (10 lignes max) | Important |
| Rétrospective : ce qui marche, ce qu'on change | Important |

## Verdict du sprint
Clos si **aucun point Bloquant** n'est en échec. Les points Important en échec sont listés avec une décision (corriger au prochain sprint, accepter, abandonner).
