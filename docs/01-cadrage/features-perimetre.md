# Features et périmètre — brouillon v0.1 (à valider)

> **Statut : brouillon pour validation.** Périmètre du démonstrateur local livré le 15/12/2026. Sources : `cahier-des-charges.md` (FR/NFR), `perimetre-mvp.md`, `jalons-integration.md`, `03-specs/features`.
> **Démarche :** 1) valider ce périmètre ; 2) définir les sprints, un par jalon, avec un résultat clair en fin de sprint ; 3) affiner le détail (ton, vocabulaire, phrases) au fil des tests, pas avant.

## 1. Features du livrable (Must)

| ID | Feature | Exigences | Sprint |
|---|---|---|---|
| F01 | **Saisir une vente** : texte ou vocal → intention, montant, quantité, produit | FR-002 à 005 | J2 (texte), J3 (vocal) |
| F02 | **Saisir un achat ou une dépense** | FR-003, 004, 009 | J2 |
| F03 | **Relire et confirmer** : aucune écriture sans « oui » explicite | FR-006, 007 | J2 |
| F04 | **Corriger ou annuler** la dernière écriture (« non, c'est 57 000 ») | FR-008 | J2 |
| F05 | **Clarifier un montant ambigu** (« 75 mille ou 75 francs ? ») | FR-005 | J2 |
| F06 | **Journal de trésorerie** en ajout seul, historique des corrections | FR-009, NFR-010 | J2 |
| F07 | **Résultat du jour et de la semaine**, formulation prudente si rien noté | FR-011, NFR-015 | J2 |
| F08 | **Vocal incompris** : message d'attente, file de revue humaine, aucune écriture | FR-016 | J3 |
| F09 | **Réponses en voix** (TTS), voix paramétrables | FR-010 | J3 |
| F10 | **Reconnaissance vocale réelle** sur audio, mesurée sur un jeu d'évaluation | FR-002, NFR-003 | J3 |
| F11 | **Première utilisation et consentement oral** (simulés) | FR-017, 018 | J3 |
| F12 | **Bilan** (gain estimé, épargne possible), simulé | FR-012 | J3 |
| F13 | **Suppression des données** sur demande | FR-019 | J4 |
| F14 | **Tableau de suivi du coach** : activité, dernier échange, vocaux en erreur, correction tracée | FR-020, 021 | J2 (simple), J4 (complet) |
| F15 | **Mode démo** : rejouer journal et résultat sur grand écran | FR-025 | J4 |
| F16 | **Simulateur local + données synthétiques réalistes** (socle des tests) | — | J2 |
| F17 | **Dépense perso vs pro, version simple** : en cas de doute, le système demande « pour le commerce ou pour la maison ? » ; une dépense « maison » n'entre pas dans le résultat | FR-011 | J2 |

## 2. Should (si le temps le permet)
- Dépense perso vs pro, version avancée (catégorisation automatique, alerte de seuil)
- Résultat mensuel automatique
- Export du journal en CSV (FR-022)
- Maquette de relevé d'activité « non audité »

## 3. Won't (après le 15/12)
- WhatsApp réel (option hors engagement, si l'approbation Meta arrive)
- Relances et alertes automatiques (FR-014, 015, 023)
- Dioula et baoulé (FR-027)
- Ventes à crédit, stock, marge par produit, SYSCOHADA
- Relevé sur 6 mois, validation Risk
- Console coach avec authentification forte
- Pilote réel avec des commerçantes

## 4. Hors périmètre explicite
Pas de conseil en crédit ou en investissement, pas de notation de solvabilité, pas de paiement, pas d'audit, pas de collecte hors activité déclarée.

## 5. Principes pour les sprints (validés le 15/11/2026)
- **Sprints d'une semaine, flexibles** : le code étant généré par IA, un sprint peut se terminer en quelques jours ; on enchaîne alors sur le suivant, comme en agile.
- Les jalons (M, I1, R, L) restent les repères de livraison ; les sprints les découpent.
- Chaque sprint se termine par un **résultat démontrable**, défini avant son début (voir §6).
- Le design se fait en continu, avec un soin particulier sur les premières vues.
- Les détails fins (phrases, vocabulaire, voix) se corrigent par les tests, pas par un questionnaire préalable.

## 6. Sprints d'une semaine et résultats attendus (proposition)

| Sprint | Dates | Features | Résultat démontrable en fin de sprint | Jalon |
|---|---|---|---|---|
| S1 | 16-20/11 | Fondations, premières vues, début F01 à F05 | Dépôt prêt, CI et seuils actifs ; parseur de montants et machine de confirmation testés ; maquette des premières vues validée | J0 |
| S2 | 23-27/11 | F01 à F07, F17, début F16 | En ligne de commande : une vente et un achat sont saisis (texte), relus, confirmés ou corrigés, et le résultat du jour est calculé | — |
| S3 | 30/11-04/12 | F16, F14 simple, début F10, F09 | Simulateur avec données réalistes et tableau de suivi simple (**M 02/12**) ; premier vrai audio transcrit, mesuré | M |
| S4 | 07-11/12 | F08, F09, F10, F11, F12, F13, F14 complet, F15 | Un audio entre, une réponse vocale sort (**I1 09/12**) ; recette signée, version gelée (**R 11/12**) | I1, R |
| S5 | 14-15/12 | Répétition, dossier | Démo réussie, dossier remis (**L 15/12**) | L |

**Point de vigilance :** S4 enchaîne I1 (mer.) et R (ven.) sur la même semaine : peu de marge. Si S2 et S3 finissent plus tôt que prévu (code généré par IA), on avance le vrai STT dans S3 pour alléger S4.
