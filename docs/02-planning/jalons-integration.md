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
| *Design et workflows* | *en continu* | *Pas de jalon dédié : le design se fait tout au long des intégrations, fonctionnalité par fonctionnalité (§6). Accent particulier sur les premières vues.* | *Checklist §6 appliquée à chaque fonctionnalité avant son développement* | *Lead, puis Métier* | *— (plus de porte D datée)* |
| **J2 Cœur + simulateur local** | 18/11-02/12 | C0 cœur métier (TDD), C1 cas d'usage + stockage local, C2 simulateur avec données réalistes | Parcours vente/correction/résultat qui tournent en simulateur ; tests verts ; seuils de qualité respectés | Technique + IA | **M : maquette exécutable — mer. 02/12** |
| **J3 Voix** | 30/11-09/12 | C3 extraction + vrai STT sur audio, C4 réponses vocales (TTS), consentement oral simulé, bilan | Un audio entre, une réponse vocale sort, en local ; jeu d'évaluation mesuré | Technique + IA | **I1 : bout en bout vocal — mer. 09/12** |
| **J4 Durcissement et recette** | 07-11/12 | Sécurité et données, recette par le Lead puis l'équipe, correction des écarts, documentation, plan B de démo | Recette signée ; aucun écart bloquant ; démo répétée 2 fois | Lead + équipe | **R : version gelée — ven. 11/12** |
| **J5 Livraison** | 14-15/12 | Répétition finale, remise du dossier et de la démo | Démo réussie ; dossier remis | Lead | **L : livraison — mar. 15/12** |

**Design en continu :** pas de jalon de conception séparé. Le cœur métier (C0) démarre le 18/11 car il est déjà spécifié (`03-specs/features`). Pour le reste, chaque fonctionnalité est conçue juste avant d'être intégrée ; les **premières vues** (parcours de saisie, confirmation, premier écran du tableau de suivi) reçoivent un soin de design particulier, car elles fixent le ton et les conventions des suivantes.

### 3.1 Détail du contenu de chaque jalon

Références : FR/NFR du cahier des charges, `03-specs/features`, `04-qualite/strategie-tests-tdd.md`.

**J0 Fondations (16-18/11)**
- Recevoir les directives du Lead : principes de dialogue, ton, vocabulaire, parcours prioritaires, limites
- Désigner le « technique » (bloquant avant le 18/11)
- Valider les règles du projet (`regles-projet.md`)
- Initialiser le dépôt : structure `domain/`, `adapters/mock/`, `apps/simulator/`, CI, seuils de qualité dès le premier fichier
- Lancer la piste WhatsApp / Meta en parallèle (non bloquante, option phase 2)

**Design et workflows (en continu, accent sur les premières vues)**
- *Premières vues, soin particulier (dès réception des directives)* :
  - parcours de saisie d'une vente (nominal), relecture et confirmation
  - premier écran du tableau de suivi pour le coach
  - ton et phrases de base du catalogue, qui servent de référence aux suivantes
- *Puis, fonctionnalité par fonctionnalité, juste avant son intégration* :
  - parcours : erreur, silence, abandon, incompris (FR-016) ; correction (FR-008) ; achat/dépense ; résultat ; bilan ; onboarding et consentement (FR-017/018)
  - catalogue de phrases validé par le Lead (phrases ≤ 15 s, vocabulaire courant, NFR-008)
  - diagramme d'états de la confirmation (en attente → confirmée / corrigée / expirée, FR-006/007)
  - modèle de données et événements versionnés v1 (journal en ajout seul, NFR-010)
  - interfaces des ports : STT, TTS, LLM, stockage, canal
  - écrans du tableau de suivi : activité, dernier échange, vocaux en erreur (FR-020)
  - traçabilité : chaque exigence Must pointe vers un parcours et un scénario
- Validation par le Lead d'abord, puis par l'équipe

**J2 Cœur + simulateur local (18/11-02/12) → M : maquette exécutable**
- *C0 Cœur métier (TDD, couverture ≥ 80 %)* :
  - normalisation des montants : « 75 000 », « soixante-quinze mille », « 75 mille », « 75 » ambigu (FR-005)
  - écritures vente / achat / dépense et catégorisation par règles
  - machine d'états de la confirmation : oui, non, correction du montant, annulation de la dernière écriture
  - journal de trésorerie en ajout seul, avec historique des corrections (FR-009, FR-021)
  - calcul du résultat jour / semaine, formulation prudente si aucune écriture (FR-011, NFR-015)
- *C1 Cas d'usage + stockage local* :
  - cas d'usage : enregistrer, confirmer, corriger, demander le résultat
  - stockage local derrière le port, consentement actif requis avant tout traitement
- *C2 Simulateur local + données réalistes* :
  - interface du simulateur (transcription saisie en texte) avec adaptateurs factices
  - générateur reproductible de données synthétiques (profils de commerces, français simple et tournures du commerce, ventes à crédit, erreurs de transcription plausibles, silences)
  - scénarios `.feature` exécutés sur le simulateur
  - premier tableau de suivi simple dans le simulateur
- Critères : parcours vente / correction / résultat qui tournent, tests verts, seuils de qualité respectés

**J3 Voix (30/11-09/12) → I1 : bout en bout vocal**
- *C3 Extraction* :
  - texte → intention et montants (LLM en sortie structurée + règles, aucun calcul par le LLM)
  - **vrai STT sur audio** : mesure sur le jeu d'évaluation (exactitude du montant, de l'intention, taux de repli humain, WER)
  - décision de repli si mauvais résultat : transcription corrigée par un humain pour la démo
- *C4 Réponses vocales* :
  - TTS et catalogue de messages (lent, court, voix française naturelle)
  - consentement oral simulé : question, enregistrement date + version du texte + référence audio, refus = aucune donnée conservée
  - bilan vocal simulé (gain estimé, épargne possible)
  - file de revue humaine pour confiance faible (FR-016)
- Critères : un audio entre, une réponse vocale sort, en local ; jeu d'évaluation mesuré

**J4 Durcissement et recette (07-11/12) → R : version gelée**
- Sécurité et données : secrets hors code, aucune donnée personnelle réelle dans le dépôt ni les logs, suppression effective (FR-019), chiffrement des jeux de données
- Recette par le Lead, puis par l'équipe, sur scénarios et jeu de données réaliste
- Correction des écarts, aucun écart bloquant
- Documentation : dossier complet, traçabilité, journal des décisions
- Plan B de démo (enregistrement) ; mode démo : rejouer le journal et le résultat sur grand écran (FR-025)
- Démo répétée 2 fois

**J5 Livraison (14-15/12) → L : livraison**
- Répétition finale de la démo
- Remise du dossier et de la démo

**Option hors engagement : C5 Passerelle WhatsApp réelle**, uniquement si l'approbation Meta arrive à temps ; même suite de tests de contrat que le factice.

### 3.2 Diagramme de Gantt

Les week-ends sont exclus. Les barres de design sont indicatives : le design est continu, seules les premières vues sont datées. Visualisation : aperçu Markdown de VS Code (extension Mermaid) ou GitHub.

```mermaid
gantt
    title Maman Compta — du 16/11 au 15/12/2026
    dateFormat  YYYY-MM-DD
    axisFormat  %d/%m
    excludes    weekends

    section J0 Fondations
    Directives du Lead (attendues au plus tard le 18/11) :crit, j0a, 2026-11-16, 3d
    Désigner le technique                                :crit, j0b, 2026-11-16, 3d
    Règles validées, dépôt initialisé                    :j0c, 2026-11-17, 2d
    Piste WhatsApp / Meta (non bloquante)                :j0d, 2026-11-17, 2026-12-11

    section Design en continu
    Premières vues, soin particulier                     :crit, d1, 2026-11-18, 5d
    Design fonctionnalité par fonctionnalité             :d2, after d1, 2026-12-07

    section J2 Cœur + simulateur
    C0 Cœur métier (TDD)                                 :crit, c0, 2026-11-18, 6d
    C1 Cas d'usage + stockage local                      :c1, after c0, 4d
    C2 Simulateur + données réalistes                    :c2, 2026-11-26, 2026-12-02
    M Maquette exécutable                                :milestone, m, 2026-12-02, 0d

    section J3 Voix
    C3 Extraction texte → intention                      :c3a, 2026-11-30, 4d
    C3 Vrai STT sur audio + évaluation                   :crit, c3b, 2026-12-02, 4d
    C4 Réponses vocales (TTS) + catalogue                :c4, 2026-12-04, 3d
    Consentement oral simulé + bilan                     :c4b, 2026-12-07, 3d
    I1 Bout en bout vocal                                :milestone, i1, 2026-12-09, 0d

    section J4 Durcissement et recette
    Sécurité et données                                  :j4a, 2026-12-07, 3d
    Recette Lead puis équipe                             :crit, j4b, 2026-12-09, 2d
    Correction des écarts                                :j4c, 2026-12-10, 2d
    Documentation, plan B de démo                        :j4d, 2026-12-07, 5d
    R Version gelée                                      :milestone, r, 2026-12-11, 0d

    section J5 Livraison
    Répétition finale                                    :j5a, 2026-12-14, 1d
    Remise du dossier et démo                            :crit, j5b, 2026-12-15, 1d
    L Livraison                                          :milestone, l, 2026-12-15, 0d

    section Option hors engagement
    C5 Passerelle WhatsApp réelle (si Meta approuve)     :c5, 2026-12-09, 2026-12-11
```

**Chemin critique :** directives du Lead → premières vues → C0 cœur métier → vrai STT → recette → livraison. Un retard sur les directives décale tout ce qui suit ; le vrai STT, vu tard (02/12), garde le repli « transcription corrigée par un humain ».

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

## 6. Checklist de design (en continu, remplace la porte D du 25/11)
À appliquer **par fonctionnalité**, avant son développement ; les éléments transverses (catalogue, états, contrats) se complètent au fil des intégrations, en commençant par les premières vues.
- [ ] Directives du Lead intégrées
- [ ] Parcours Must : nominal, erreur, silence, abandon, incompris
- [ ] Catalogue de phrases validé par le Lead
- [ ] Diagramme d'états de la confirmation validé
- [ ] Modèle de données et schémas d'événements versionnés (v1)
- [ ] Interfaces des ports figées (STT, TTS, LLM, stockage, canal)
- [ ] Écrans du tableau de suivi validés par le Lead
- [ ] Traçabilité : chaque exigence Must pointe vers un parcours et un scénario
- Une fois une fonctionnalité conçue et validée : changement = demande écrite → impact délai → décision du Lead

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
| Expressions courantes du commerce (français simple) | À fournir par le Lead |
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
| Directives du Lead tardives | **Le design des premières vues en dépend : chaque jour de retard est un jour en moins de développement** |
| STT mal adapté aux montants et tournures locales, vu tard (30/11) | Repli : transcription corrigée par un humain ; message d'honnêteté dans la démo |
| Aucun « technique » désigné | Bloquant avant le 18/11 ; sinon on réduit à un simulateur sans voix réelle |
| Périmètre qui grossit | Validation par fonctionnalité ; demandes de changement écrites |
| Design en continu : dérive de style entre fonctionnalités | Soin particulier sur les premières vues, qui servent de référence aux suivantes |
| Attentes d'un pilote réel | Communiquer clairement : phase 2 après le challenge |

## 10. Décisions enregistrées (Lead, 14/11/2026)
1. Simulateur **local uniquement**, avec données réalistes.
2. Validation du design : **Lead d'abord, puis l'équipe** ; **aucun travail de conception avant ses directives**.
3. « Coach qui joue le bot » : à examiner plus tard, non planifié ; écoute par des commerçantes avant la porte D : reportée.
4. **Fin du projet : mi-décembre** (15/12/2026).
5. Cœur métier d'abord, WhatsApp en dernier.
6. **Pas de jalon de design dédié (15/11/2026)** : le design se fait en continu, au fil des intégrations ; accent particulier sur les premières vues. La porte D du 25/11 est supprimée.

## 11. Questions encore ouvertes
1. **Directives du Lead** (principes de dialogue, ton, vocabulaire, parcours prioritaires, limites) : à recevoir **au plus tard le 18/11**.
2. **Qui est le « technique » ?** À nommer avant le 18/11.
3. **Livrable mi-décembre** : confirmez-vous qu'il s'agit d'un démonstrateur local plus dossier (et non d'un pilote réel) ?
4. **WhatsApp** : voulez-vous lancer la demande d'approbation Meta malgré tout, pour la phase 2 ?
