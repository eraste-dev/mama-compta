# Sprint S2 — Saisie complète en texte et résultat du jour (23-27/11/2026)

> **Estimation légère, pas une spécification.** Chaque tâche sera précédée d'une courte réflexion avant implémentation ; le contenu peut changer en cours de sprint (agile) et dépend de ce que S1 aura réellement livré. Code généré par IA : l'effort est surtout dans la décision, la relecture et les tests.

## Objectif
Faire tourner le parcours complet **en texte** : saisir une vente ou un achat, relire, confirmer ou corriger, annuler la dernière écriture, calculer le résultat du jour et de la semaine. Poser le stockage local et commencer les données réalistes.

## Résultat démontrable en fin de sprint
En ligne de commande : une série de saisies (ventes, achats, dépense perso) est jouée ; chaque écriture est relue puis confirmée ou corrigée ; la dernière peut être annulée ; la question « j'ai gagné combien aujourd'hui ? » donne la bonne réponse, avec la formulation prudente quand rien n'est noté. Les données survivent à un redémarrage.

## Prérequis
- S1 terminé, ou ses tâches restantes (T4 journal, T6 ports) reprises en tête de S2.
- Stack choisie et CI active.

## Tâches

| # | Tâche | Features | Estimation | Réflexion avant implémentation |
|---|---|---|---|---|
| T1 | **Extraction par règles (texte)** : intention (vente, achat, dépense), montant, quantité, produit, derrière le port d'extraction | F01, F02 | 1 j | Règles suffisantes pour la démo ? Que faire du hors-sujet ? Le port doit accueillir le LLM en S3 sans changement. |
| T2 | **Cas d'usage de saisie** : proposer, relire, confirmer, corriger, clarifier un montant ambigu | F01 à F05 | 1 j | Où vit l'état de la conversation en cours ? Que fait-on si une nouvelle saisie arrive pendant une confirmation ? |
| T3 | **Stockage local derrière le port** : journal persistant, historique des corrections | F06 | 0,5 j | Fichier ou base embarquée ? Migration plus tard vers une base managée ? |
| T4 | **Annulation de la dernière écriture** : correction tracée dans le journal | F04, F06 | 0,5 j | Annuler une écriture déjà confirmée : écriture de contre-passation ? Jusqu'à quand ? |
| T5 | **Résultat jour et semaine** : ventes − achats − dépenses pro, formulation prudente, arrondi « environ » | F07 | 0,5 j | Que compte-t-on dans « le jour » (fuseau, minuit) ? Comment formuler le négatif ? |
| T6 | **Dépense perso vs pro (version simple)** : question « commerce ou maison ? » en cas de doute, exclusion du résultat | F17 | 0,5 j | Quand y a-t-il doute ? Liste de mots, ou toujours demander ? |
| T7 | **Interface en ligne de commande de démo + début des données réalistes** : script rejouable, premiers profils de commerces et phrases | F16 | 1 j | Format du jeu de données ; rejouable de façon déterministe (graine) ? |
| T8 | **Revue et démonstration** | — | 0,5 j | — |

**Total estimé : 5 à 5,5 jours.** Marge faible. Si besoin : T6 et T7 (partie données) glissent vers S3.

## Critères de fin
Voir `check.md` (standard commun). Spécifique à S2 : les user cases du sprint sont joués et le résultat du jour est vérifié sur au moins 3 jeux de saisies calculés à la main.

## Exigences touchées
FR-003, 004, 005, 006, 007, 008, 009, 011 · NFR-010, 012, 015 · F17

## Risques du sprint
| Risque | Parade |
|---|---|
| Reliquat de S1 | Reprendre en tête de sprint, repousser T7 |
| Extraction par règles trop fragile | Assumée : c'est un factice, le LLM arrive en S3 ; garder le port stable |
| Règles de « jour » mal définies (fuseau) | Décider tôt, test dédié |
| Perso/pro mal compris | Montrer au Lead en milieu de sprint, retours au prochain tour |

## À ne pas faire dans ce sprint
Pas de voix (STT/TTS), pas de LLM, pas de tableau de suivi fonctionnel, pas de consentement ni de suppression des données.
