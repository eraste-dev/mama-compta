# Sprint S1 — Fondations et premières vues (16-20/11/2026)

> **Estimation légère, pas une spécification.** Chaque tâche sera précédée d'une courte réflexion avant implémentation ; le contenu peut changer en cours de sprint (agile). Les estimations supposent du code généré par IA : l'effort est surtout dans la décision, la relecture et les tests. Un sprint qui finit tôt est suivi du suivant.

## Objectif
Poser un socle qui tourne (dépôt, CI, seuils de qualité) et valider les deux briques déterministes les plus risquées : **le parseur de montants** et **la machine de confirmation**. Montrer les **premières vues** qui fixent le ton du reste.

## Résultat démontrable en fin de sprint
1. `git clone` puis une seule commande lance les tests, qui passent (couverture ≥ 80 % sur le code déterministe).
2. Démonstration en ligne de commande : « soixante-quinze mille » devient 75 000 ; « 75 » seul déclenche une demande de clarification ; une écriture proposée passe par oui, non ou correction.
3. Maquette des premières vues (saisie d'une vente, confirmation, premier écran du tableau de suivi) montrée au Lead.

## Prérequis (à lever avant lundi ou le plus tôt possible)
- Le « technique » est nommé (sinon, le sprint se limite à la conception et aux tests du cœur).
- Les règles du projet sont validées (`regles-projet.md`).
- Le langage et les outils de test sont choisis (voir T1).

## Tâches

| # | Tâche | Estimation | Réflexion avant implémentation (questions, pas décisions) |
|---|---|---|---|
| T1 | **Stack minimale et dépôt** : choix du langage et des outils de test, structure `domain/`, `adapters/mock/`, `apps/simulator/`, CI, linters, seuils de qualité, contrôle des secrets | 0,5 à 1 j | Quel langage le technique sait-il relire ? Faut-il vraiment un orchestrateur pour un démonstrateur local ? Les propositions actuelles visaient un pilote réel. |
| T2 | **Parseur de montants (TDD)** : chiffres, nombres en lettres, formes courantes (« 75 000 », « soixante-quinze mille »), cas ambigus signalés | 0,5 à 1 j | Quelle sortie pour l'ambigu : une liste d'interprétations ou un drapeau ? Où s'arrête le périmètre (centaines, milliers, « et demi ») ? |
| T3 | **Machine d'états de la confirmation (TDD)** : proposée, confirmée, corrigée, annulée, expirée | 0,5 à 1 j | Que se passe-t-il sur une réponse inattendue ? L'expiration est-elle gérée ici ou dans les cas d'usage ? |
| T4 | **Modèle d'écriture et journal en ajout seul (amorce)** : type écriture (vente, achat, dépense, nature perso/pro), journal sans modification ni suppression | 0,5 j | Comment représenter une correction : nouvelle écriture qui annule, ou version de l'écriture ? Comment F17 (perso/pro) s'insère-t-elle ? |
| T5 | **Premières vues (maquette)** : parcours nominal de saisie d'une vente, relecture et confirmation, premier écran du tableau de suivi | 1 j | Quelle forme pour le simulateur : conversation de type messagerie ? Que doit voir le coach d'abord ? |
| T6 | **Interfaces des ports, brouillon v0** : STT, TTS, LLM, stockage, canal | 0,5 j | Seulement ce qui est nécessaire à S2 ; le reste évolue avec les intégrations. |
| T7 | **Revue et démonstration de fin de sprint** : revue de code, démonstration au Lead, mise à jour de l'état du projet | 0,5 j | — |

**Total estimé : 4 à 5,5 jours de travail effectif**, dans une semaine de 5 jours. Peu de marge : T6 et T4 sont les premières à glisser vers S2.

## Critères de fin du sprint (Definition of Done allégée)
- [ ] Tests écrits avant le code, tous verts
- [ ] Couverture ≥ 80 % sur le parseur et la machine d'états
- [ ] CI active : tests, linters, contrôle des secrets
- [ ] Revue de code faite
- [ ] Démonstration réalisée et retours notés
- [ ] État du projet et traçabilité mis à jour (FR-005, FR-006, FR-007, FR-008)

## Exigences touchées
FR-005 (normalisation des montants) · FR-006, FR-007 (relecture et confirmation) · FR-008 (correction, amorce) · FR-009 (journal, amorce) · NFR-010, NFR-012 (auditabilité, tests) · F17 (modèle, pas encore l'interface)

## Risques du sprint
| Risque | Parade |
|---|---|
| Technique non nommé | Se limiter aux tests du cœur et à la conception ; T1 décalée |
| Choix de stack qui traîne | Décider en début de sprint, ADR court, ne pas rouvrir |
| Parseur de montants sans fin (cas de langue) | Fixer la liste de formes dans les tests ; le reste est du backlog |
| Premières vues sans retour du Lead | Montrer dès T5 terminée, pas à la fin du sprint |

## À ne pas faire dans ce sprint
Pas d'extraction par LLM, pas de STT ni de TTS, pas de simulateur complet, pas de tableau de suivi fonctionnel (maquette seulement).
