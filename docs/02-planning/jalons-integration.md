# Jalons d'intégration — v0.2 (calendrier réel, fin mi-décembre)

> **Source unique des jalons.** Remplace les tableaux de `planning-jalons.md` §2 et les portes G0 à G3 de `perimetre-mvp.md`.
> **Contrainte du Lead (14/11/2026) : le projet se termine mi-décembre.** Début lundi 16/11/2026, fin mardi 15/12/2026 : **4 semaines et demie**, dont ~3 semaines de développement réel.

## 1. Ce que cette échéance implique

| Avant (8 semaines) | Maintenant (mi-décembre) |
|---|---|
| Pilote éclair avec 10-15 commerçantes | **Pas de pilote réel** dans le délai |
| WhatsApp réel de bout en bout | **Hors livrable engageant** : l'approbation Meta est un délai externe ; l'intégration est une option si elle arrive |
| Objectifs O2-O4 mesurés sur le terrain | Mesurés sur **scénarios et jeu de données réaliste** + recette par l'équipe |
| Livrable = système avec pilote | **Livrable = démonstrateur fonctionnel local + dossier complet + démo** |

**Livrable cible au 15/12 :** une application locale où l'on envoie un **message vocal** (ou sa transcription), le système en extrait l'écriture, la **relit**, la fait **confirmer ou corriger**, remplit le journal, répond en **voix**, calcule le résultat, avec un tableau de suivi pour le coach, le tout sur des **données synthétiques réalistes**. La phase 2 (WhatsApp réel, pilote avec commerçantes) est préparée mais pas exécutée.

> Alerte : mi-décembre est une période de **forte charge pour des comptables et fiscalistes** (préparation des clôtures). La disponibilité des bénévoles est le principal risque de calendrier.

## 2. Approche (rappel)
Maquette exécutable construite sur les mêmes contrats que le futur système : des **adaptateurs factices** (reconnaissance vocale, voix, WhatsApp) remplacés par du réel un par un, sans toucher au cœur. Construction **du cœur métier vers l'extérieur**. Simulateur **local**. Détails ci-dessous.

## 3. Calendrier et jalons

| Jalon | Dates | Contenu | Critères de sortie | Responsable | Porte |
|---|---|---|---|---|---|
| **J0 Fondations** | 16-18/11 | Directives du Lead ; technique désigné ; règles validées ; dépôt initialisé ; piste WhatsApp lancée (non bloquante) | Directives écrites ; « technique » nommé ; dépôt prêt | Lead | — |
| **J1 Design et workflows** | 16-25/11 | Parcours Must, catalogue de phrases, états de confirmation, modèle de données, contrats v1, écrans du tableau de suivi | Liste du gel du design (§6) cochée | Lead, puis Métier | **D : design gelé — mer. 25/11** |
| **J2 Cœur + simulateur local** | 18/11-02/12 | C0 cœur métier (TDD), C1 cas d'usage + stockage local, C2 simulateur avec données réalistes | Parcours vente/correction/résultat qui tournent en simulateur ; tests verts ; seuils de qualité respectés | Technique + IA | **M : maquette exécutable — mer. 02/12** |
| **J3 Voix** | 30/11-09/12 | C3 extraction + vrai STT sur audio, C4 réponses vocales (TTS), consentement oral simulé, bilan | Un audio entre, une réponse vocale sort, en local ; jeu d'évaluation mesuré | Technique + IA | **I1 : bout en bout vocal — mer. 09/12** |
| **J4 Durcissement et recette** | 07-11/12 | Sécurité et données, recette par le Lead puis l'équipe, correction des écarts, documentation, plan B de démo | Recette signée ; aucun écart bloquant ; démo répétée 2 fois | Lead + équipe | **R : version gelée — ven. 11/12** |
| **J5 Livraison** | 14-15/12 | Répétition finale, remise du dossier et de la démo | Démo réussie ; dossier remis | Lead | **L : livraison — mar. 15/12** |

**Chevauchements assumés :** le cœur métier (C0) démarre le 18/11, avant le gel complet du design, car il est déjà spécifié (`03-specs/features`). Le reste attend la porte D.

## 4. Correspondance jalons ↔ étapes de construction

| Étape | Contenu | Jalon |
|---|---|---|
| C0 | Cœur métier pur : montants, écritures, confirmation, calcul, journal en ajout seul | J2 |
| C1 | Cas d'usage + stockage local | J2 |
| C2 | Simulateur local + jeu de données réaliste (transcription saisie en texte) | J2 |
| C3 | Extraction (texte → intention/montants) puis **vrai STT sur audio** | J3 |
| C4 | Réponses vocales (TTS) et catalogue de messages | J3 |
| C5 | Passerelle WhatsApp réelle | **Option hors engagement** (si l'approbation Meta arrive à temps) |

**Point STT.** Le « vrai vocal vers vrai STT » passe de J2 à J3 (début de C3, ~30/11), pour respecter l'ordre cœur d'abord. Si le résultat est mauvais, on le saura avec encore 10 jours : repli sur transcription corrigée par un humain pour la démo.

## 5. Périmètre recadré pour mi-décembre

| Bloc | Inclus (livrable) | Reporté (phase 2) |
|---|---|---|
| Parcours | Vente, achat/dépense, correction, résultat jour/semaine, bilan simulé, onboarding et consentement (simulés) | Relances, alertes automatiques |
| Voix | Vrai STT et TTS en local sur échantillons | Voix en production, dioula/baoulé |
| Canal | Simulateur local | WhatsApp réel (option si approuvé) |
| Coach | Tableau de suivi simple dans le simulateur | Console réelle avec authentification |
| Données | Synthétiques réalistes | Données de pilote réelles |
| Crédit | Maquette de relevé | Relevé sur 6 mois, validation Risk |

**À aligner sur ce périmètre :** objectifs O2 à O4 de la charte (mesures terrain impossibles), exigences FR-013/020/021/024 du cahier des charges, `perimetre-mvp.md` §5-6 (signalés obsolètes).

## 6. Porte D — contenu du gel du design (25/11)
- [ ] Directives du Lead intégrées
- [ ] Parcours Must : nominal, erreur, silence, abandon, incompris
- [ ] Catalogue de phrases validé par le Lead
- [ ] Diagramme d'états de la confirmation validé
- [ ] Modèle de données et schémas d'événements versionnés (v1)
- [ ] Interfaces des ports figées (STT, TTS, LLM, stockage, canal)
- [ ] Écrans du tableau de suivi validés par le Lead
- [ ] Traçabilité : chaque exigence Must pointe vers un parcours et un scénario
- Après la porte : changement = demande écrite → impact délai → décision du Lead

## 7. Garde-fous contre la dette technique
1. Contrats d'abord : pas de code d'adaptateur avant son schéma.
2. Les factices vivent dans `adapters/mock/` et `apps/simulator/`, jamais dans le domaine.
3. Même suite de tests de contrat pour le factice et le réel.
4. Un interrupteur `mock`/`real` par service ; refus de démarrer en production avec un factice actif.
5. Seuils de qualité bloquants (`regles-projet.md` §6.1) dès le premier fichier.

## 8. Jeu de données réaliste du simulateur
Exigence du Lead : des données qui permettent de **vraiment tester**. Contrainte : aucune donnée de vraie personne dans le dépôt. Réponse : **données synthétiques fidèles au terrain**, générées par script reproductible et versionné.

| À reproduire | Exemple |
|---|---|
| Profils de commerces | Vivriers, poisson, tissu, restauration de rue |
| Façons de dire un montant | « 75 000 », « soixante-quinze mille », « 75 mille », « 75 » seul |
| Expressions courantes et nouchi | À fournir par le Lead |
| Dépenses personnelles mélangées au commerce | Transport, repas, tontine |
| Cas difficiles | Ventes à crédit, retours, remises, jours sans vente |
| Erreurs de transcription plausibles | « cinquante » ↔ « quinze », mot manquant |
| Rythmes | Plusieurs saisies le soir, silences de plusieurs jours |
| Personnes | Fictives (prénoms et numéros inventés) |

Le Lead valide le réalisme. Les vraies données du pilote (phase 2), avec consentement, restent hors du dépôt, chiffrées.

## 9. Risques propres à ce calendrier

| Risque | Parade |
|---|---|
| Disponibilité des bénévoles en décembre | Charge plafonnée, décisions du Lead seules sur les points bloquants, l'IA écrit le code |
| Directives du Lead tardives | **Porte D dépend d'elles : chaque jour de retard est un jour en moins de développement** |
| STT mal adapté au nouchi, vu tard (30/11) | Repli : transcription corrigée par un humain ; message d'honnêteté dans la démo |
| Aucun « technique » désigné | Bloquant avant le 18/11 ; sinon on réduit à un simulateur sans voix réelle |
| Périmètre qui grossit | Gel D ; demandes de changement écrites |
| Attentes d'un pilote réel | Communiquer clairement : phase 2 après le challenge |

## 10. Décisions enregistrées (Lead, 14/11/2026)
1. Simulateur **local uniquement**, avec données réalistes.
2. Validation du design : **Lead d'abord, puis l'équipe** ; **aucun travail de conception avant ses directives**.
3. « Coach qui joue le bot » : à examiner plus tard, non planifié ; écoute par des commerçantes avant la porte D : reportée.
4. **Fin du projet : mi-décembre** (15/12/2026).
5. Cœur métier d'abord, WhatsApp en dernier.

## 11. Questions encore ouvertes
1. **Directives du Lead** (principes de dialogue, ton, vocabulaire, parcours prioritaires, limites) : à recevoir **au plus tard le 18/11**.
2. **Qui est le « technique » ?** À nommer avant le 18/11.
3. **Livrable mi-décembre** : confirmez-vous qu'il s'agit d'un démonstrateur local plus dossier (et non d'un pilote réel) ?
4. **WhatsApp** : voulez-vous lancer la demande d'approbation Meta malgré tout, pour la phase 2 ?
