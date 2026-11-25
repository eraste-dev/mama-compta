# S1 : check de fin de sprint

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
| Tests écrits avant le code (parseur, confirmation, journal) | Bloquant | ☐ | |
| Tous les tests passent en CI | Bloquant | ☐ | |
| Couverture ≥ 80 % (parseur, machine d'états) | Bloquant | ☐ | |
| Cas d'erreur et cas limites testés | Important | ☐ | |

## 3. Sécurité et données
| Point | Niveau | Fait | Observation |
|---|---|---|---|
| Aucun secret dans le dépôt (contrôle actif) | Bloquant | ☐ | |
| Aucune donnée de personne réelle | Bloquant | ☐ | |
| Entrées validées avant traitement | Bloquant | ☐ | |
| Aucune écriture sans confirmation explicite | Bloquant | ☐ | |
| Erreurs jamais silencieuses, logs sans donnée personnelle | Important | ☐ | |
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
| User cases S1 exécutés, validation remplie (voir `user-cases.md`) | Bloquant | ☐ | |
| Écarts classés : corrigés, reportés, abandonnés | Important | ☐ | |
| Premières vues montrées au Lead | Important | ☐ | |

## 6. Documentation et suivi
| Point | Niveau | Fait | Observation |
|---|---|---|---|
| Documentation fonctionnelle S1 à jour | Important | ☐ | |
| Traçabilité mise à jour (FR-005, 006, 007, 008) | Important | ☐ | |
| `ETAT-DU-PROJET.md` mis à jour | Important | ☐ | |
| Rétrospective faite | Important | ☐ | |

## Verdict
☐ Sprint clos  ☐ Sprint non clos (points bloquants : ___)
Décisions sur les points Important en échec : ___
