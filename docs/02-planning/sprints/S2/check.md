# S2 : check de fin de sprint

> Copie à cocher du standard [check-standard.md](../../../04-qualite/check-standard.md). **Bloquant** : le sprint n'est pas clos tant que ce n'est pas corrigé.
> Date du check : ___ · Responsable : ___ · Relecteur : ___

## 1. Qualité de code
| Point | Niveau | Fait | Observation |
|---|---|---|---|
| Seuils de taille et de complexité (règles §6.1) respectés | Bloquant | ☐ | |
| Linter, formateur, types stricts sans erreur | Bloquant | ☐ | |
| Montants en entiers de FCFA | Bloquant | ☐ | |
| Docstrings avec exigence couverte (`FR-xxx`) | Important | ☐ | |
| Pas de code commenté, de `TODO` sans carte, de nombre magique | Important | ☐ | |
| Messages utilisatrice dans le catalogue | Important | ☐ | |
| Duplication ≤ 3 % | Important | ☐ | |

## 2. Tests
| Point | Niveau | Fait | Observation |
|---|---|---|---|
| Tests écrits avant le code (extraction, cas d'usage, résultat, perso/pro) | Bloquant | ☐ | |
| Tous les tests passent en CI | Bloquant | ☐ | |
| Couverture ≥ 80 % sur le code déterministe nouveau | Bloquant | ☐ | |
| Scénarios `.feature` du sprint verts | Important | ☐ | |
| Cas d'erreur et cas limites testés | Important | ☐ | |
| Résultat du jour vérifié sur 3 jeux calculés à la main | Important | ☐ | |

## 3. Sécurité et données
| Point | Niveau | Fait | Observation |
|---|---|---|---|
| Aucun secret dans le dépôt (contrôle actif) | Bloquant | ☐ | |
| Aucune donnée de personne réelle (jeux de données inclus) | Bloquant | ☐ | |
| Entrées validées avant traitement | Bloquant | ☐ | |
| Aucune écriture sans confirmation explicite | Bloquant | ☐ | |
| Journal en ajout seul : modification et suppression refusées | Bloquant | ☐ | |
| Erreurs jamais silencieuses, logs sans donnée personnelle | Important | ☐ | |
| Fichiers de stockage local hors dépôt (ignorés par Git) | Important | ☐ | |
| Dépendances justifiées, versions figées | Important | ☐ | |

## 4. Revue
| Point | Niveau | Fait | Observation |
|---|---|---|---|
| Revue de code par un tiers, remarques traitées | Bloquant | ☐ | |
| Aucun problème critique ou majeur ouvert | Bloquant | ☐ | |
| Dette créée : notée avec coût estimé | Important | ☐ | |

## 5. Fonctionnel
| Point | Niveau | Fait | Observation |
|---|---|---|---|
| Résultat démontrable présenté (voir `plan-sprint.md`) | Bloquant | ☐ | |
| User cases S2 exécutés, validation remplie (voir `user-cases.md`) | Bloquant | ☐ | |
| Écarts classés : corrigés, reportés, abandonnés | Important | ☐ | |
| Retours du Lead sur perso/pro et formulation prudente | Important | ☐ | |

## 6. Documentation et suivi
| Point | Niveau | Fait | Observation |
|---|---|---|---|
| Documentation fonctionnelle S2 à jour | Important | ☐ | |
| Traçabilité mise à jour (FR-003 à 009, FR-011) | Important | ☐ | |
| `ETAT-DU-PROJET.md` mis à jour | Important | ☐ | |
| Rétrospective faite | Important | ☐ | |

## Verdict
☐ Sprint clos  ☐ Sprint non clos (points bloquants : ___)
Décisions sur les points Important en échec : ___
