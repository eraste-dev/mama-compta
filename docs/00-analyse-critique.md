# Analyse critique du dossier « Maman Compta » — Challenge RSE 50 ans

> Source : `Maman_Compta_Challenge_RSE_50_ans.docx`. Statut : v0.1, à valider par le Lead.
> Objet : relever ce que le dossier ne tranche pas, avant d'écrire le cahier des charges.

## 1. Ce que le dossier établit solidement
- Un problème réel et chiffré (55,7 % des femmes analphabètes, 60 % des actifs du commerce sont des femmes).
- Un angle original : l'outil s'adapte à la femme, pas l'inverse. Canal déjà installé (WhatsApp), zéro apprentissage.
- Un fit métier fort pour le cabinet (saisie, états financiers, fiscalité) et un « moment BOOM » clair.
- Une trajectoire par phases avec une preuve livrée à chaque étape.

## 2. Incohérences et angles morts (à traiter AVANT de coder)

| # | Constat | Gravité | Recommandation |
|---|---------|---------|----------------|
| A1 | **Le pilote dure 3 mois, le dossier de crédit exige 6 mois de données.** Le pilote ne peut donc pas produire de dossier de crédit, alors que c'est la promesse centrale. | Haute | Décider : (a) pilote de 6 mois, ou (b) dossier de crédit présenté comme « modèle prêt + démo sur données de 3 mois », ou (c) seuil de 3 mois négocié avec 1 microfinance partenaire. |
| A2 | **« Bénéfice réel » ≠ ventes − achats.** Sur un marché, il y a les ventes à crédit, les dettes fournisseurs, le stock invendu, les tontines, l'argent mélangé foyer/commerce. Un bénéfice faux détruit la confiance et peut induire un crédit inadapté. | Haute | MVP = comptabilité de trésorerie (encaissements/décaissements) + marge brute déclarative, avec formulation prudente (« environ »). Crédit clients/fournisseurs en V1.5. |
| A3 | **Erreurs de transcription = erreurs comptables.** « Soixante-quinze mille » vs « cinquante-sept mille » ; « 75 » pour 75 000 ; « pièces » de 5 FCFA ; nombres dits en nouchi/dioula. | Haute | Boucle de confirmation obligatoire (relecture vocale du montant + « oui/non »). Aucune écriture validée sans confirmation. |
| A4 | **Le titre promet dioula/baoulé, la V1 ne fait que français + nouchi.** Le nouchi est une langue argotique non standardisée, sans jeu de données ASR public connu de qualité. | Haute | Spike d'évaluation en semaine 1-2 : mesurer le taux d'erreur sur 100-200 phrases réelles enregistrées. Go/No-Go chiffré. Communiquer « français ivoirien & nouchi » en V1, sans survendre. |
| A5 | **Indépendance et responsabilité du cabinet.** « Revus et attestés bénévolement » : une attestation engage la responsabilité professionnelle, même gratuite. | Haute | Qualifier juridiquement le livrable : « relevé d'activité déclaratif, non audité, établi sur la base des déclarations de l'intéressée ». Validation Direction + Risk Management du cabinet **avant** le pilote. |
| A6 | **Données personnelles sensibles** : voix, données financières, personnes vulnérables, possibles mineurs/tiers cités. Loi ivoirienne n°2013-450 + ARTCI (déclaration/autorisation, règles de transfert hors CI). | Haute | Registre de traitement, base légale = consentement explicite, consentement oral enregistré (la cible ne signe pas), rétention minimale, hébergement/transfert documentés. DPIA allégée. |
| A7 | **WhatsApp Business n'est pas « juste un bot ».** Vérification Meta Business, numéro dédié, message initié par nous hors fenêtre 24 h (le bilan mensuel) = modèle de message approuvé et facturé. Meta a durci sa politique sur les chatbots IA généralistes ; un bot à tâche précise reste admissible, à re-vérifier. | Haute | Lancer la démarche Meta dès T0 (délai incompressible). Chiffrer le coût par message. Prévoir un canal de repli (numéro de coach + appel). |
| A8 | **Coût caché côté utilisatrice** : forfait data, téléphone partagé, réseau instable, bruit du marché. Beaucoup n'ont pas un smartphone à elles. | Moyenne | Enquête terrain au kickoff (10 femmes). Messages vocaux courts, tolérance au réseau, mode « rattrapage » des vocaux envoyés tard. |
| A9 | **Aucun budget, aucune date, aucun sponsor nommé.** Un challenge jugé sur la capacité à fédérer sans budget est irréaliste : STT/TTS, WhatsApp, hébergement, forfaits, goodies, déplacements terrain. | Moyenne | Chiffrer un budget minimal et le faire valider (voir `02-planning/budget-ressources.md`). |
| A10 | **Impact non mesuré sans état initial.** « Mesurable dès le premier mois » suppose une baseline (revenu estimé, épargne, accès au crédit avant). | Moyenne | Questionnaire d'entrée de 5 questions vocales à l'onboarding, repris à M3. |
| A11 | **Démo live = risque max.** Réseau de la salle, bruit, trac, latence de l'IA, limite d'envoi WhatsApp. | Moyenne | Plan B enregistré, double téléphone, hotspot dédié, répétition générale à J-7, mode « replay » du tableau de bord. |
| A12 | **Dépendance à un « Paul »** (Lead et passerelle IA). Bus factor = 1. | Moyenne | Documenter l'architecture, binômer chaque cellule, un suppléant nommé. |
| A13 | **Qui est l'utilisatrice réelle ?** « Commerçantes du marché » est un segment, pas un persona : vendeuse de poisson, de tissu, de vivres… leurs flux diffèrent. | Faible | 3 personas validés sur le terrain, commencer par un seul type de commerce pour le pilote (ex. vivriers). |

## 3. Recommandations non sollicitées
1. **Écrire la V1 comme un bot à parcours étroit** (3 intentions : vente, achat/dépense, question « combien ai-je gagné ? »). La largeur « comptable IA » est une illusion de MVP.
2. **Humain dans la boucle par conception** : file de revue pour les vocaux incertains (confiance faible) traitée par les collaborateurs terrain. C'est aussi un excellent outil de collecte de données d'entraînement.
3. **Constituer un corpus** (avec consentement) dès le pilote : c'est l'actif à valeur pour la V2 dioula/baoulé et pour les partenaires IA locaux.
4. **Développement piloté par les évaluations** pour les composants probabilistes (voir `04-qualite/strategie-tests-tdd.md`) ; le TDD classique ne suffit pas pour la transcription.
5. **Définir les seuils d'arrêt** du pilote (ex. < 60 % de vocaux compris après 4 semaines → on corrige avant d'étendre).

## 4. Décisions que seul le Lead / la Direction peut prendre

| ID | Question | Impact |
|----|----------|--------|
| Q1 | Quelles sont les dates officielles du challenge (dépôt, sélection, présentation finale) ? | Tout le planning |
| Q2 | Y a-t-il un budget alloué ? Quel plafond ? | Choix de stack, périmètre |
| Q3 | Le Lead est-il Paul ? Quelle est la disponibilité réelle (h/semaine) de l'équipe ? | Capacité, faisabilité |
| Q4 | Le cabinet accepte-t-il de qualifier juridiquement le relevé (A5) ? Qui valide ? | Livrable crédit |
| Q5 | Pilote 3 mois ou 6 mois (A1) ? | Promesse crédit |
| Q6 | Marché pilote et association de marché déjà identifiés ? | Terrain, recrutement |
| Q7 | Données hébergées où ? Contrainte du cabinet (politique IT/sécurité Forvis Mazars) ? | Stack |
| Q8 | Partenaire IA langues locales : contact déjà établi (YIRI, labo) ? | Roadmap V2 |
| Q9 | Le périmètre « livré au challenge » = prototype + démo, ou pilote réel obligatoire ? | MVP |
| Q10 | Plan B (Identité 50 / École des 50 ans) : décision à quelle date ? | Risque de pivot |

## 4 bis. Réponses du Lead (14/11/2026) et conséquences

| Q | Réponse | Conséquence |
|---|---------|-------------|
| Q1 Dates | Challenge « en janvier » (à confirmer) | Rétro-planning sur 8 semaines ; Noël et clôtures de décembre dans la fenêtre |
| Q2 Budget | Aucun ; à chiffrer | Livrable prioritaire en S1 : budget minimal à faire valider ; sans lui, pas de démarrage |
| Q3 Équipe | Non-développeurs : comptables, juridique, fiscal | Pas de développement lourd : low-code + services managés + code minimal assisté par IA ; **désigner un « technique »** ; l'hypothèse « 2 profils Tech » du dossier est fausse |
| Q5 Durée | Projet complet ~2 mois, dév < 1,5 mois | Pilote 50 femmes/3 mois **abandonné** → pilote éclair 10-15 femmes/2 semaines ; dossier de crédit = maquette |
| Q7 Hébergement | Aucun serveur, rien de défini | Hébergement cloud managé à choisir ; impacte conformité ARTCI, coût et ADR-006 |

**Alerte :** avec ces contraintes cumulées (8 semaines, 0 budget, 0 développeur, WhatsApp à faire approuver), le risque d'échec du plan A est élevé. Conditions minimales pour le maintenir : (1) budget validé en S1, (2) un « technique » désigné en S1, (3) spike G0 positif en S2. Sinon, basculer sur un plan B du dossier ou sur un plan A « démo-only » (parcours scénarisé, sans pilote réel). Voir `01-cadrage/perimetre-mvp.md` §6.

## 5. Cinq risques majeurs (synthèse)
1. Qualité de la reconnaissance vocale du nouchi (A4) → spike + Go/No-Go.
2. Responsabilité professionnelle sur le relevé (A5) → cadrage juridique.
3. Conformité données/ARTCI (A6) → consentement oral + registre.
4. Délai WhatsApp Business (A7) → démarche dès T0.
5. Disponibilité des bénévoles (A12) → charge plafonnée, binômes.
