# Charte de projet — Maman Compta

| Champ | Valeur |
|-------|--------|
| Version / statut | 0.1 — brouillon pour validation |
| Sponsor | Comité RSE / Direction Forvis Mazars Côte d'Ivoire *(à confirmer)* |
| Lead projet | *(à confirmer — le dossier propose Paul)* |
| Date de kickoff (T0) | *(à fixer — dépend du calendrier du challenge)* |
| Nature | Mécénat de compétences, bénévolat sur temps encadré |

## 1. Contexte
Des millions de femmes du commerce informel ne laissent aucune trace écrite de leur activité et sont donc invisibles pour les banques. Maman Compta est une comptable IA vocale sur WhatsApp qui tient leur journal par la voix, restitue un bénéfice estimé et prépare, après 6 mois, un relevé d'activité exploitable auprès d'une microfinance.

## 2. Objectifs
**Général.** Aider les commerçantes et commerçants du secteur informel, **en priorité les femmes**, à mieux gérer leur argent, développer leur activité et gagner en autonomie financière. Le service reste ouvert à tous ; la priorité aux femmes guide le recrutement et l'accompagnement, pas l'accès au produit (v0.3, à valider par le Lead).

**Objectifs SMART**

| ID | Objectif | Mesure | Cible | Échéance |
|----|----------|--------|-------|----------|
| O1 | Prouver la faisabilité technique | Démo bot vocal en français simple bout en bout | 1 démo fonctionnelle | Fin phase 1 |
| O2 | Valider l'usage | Commerçantes actives (≥ 3 vocaux/semaine) | ≥ 70 % des 10-15 du pilote éclair | S8 |
| O3 | Valider la fiabilité | Montants correctement saisis après confirmation | ≥ 90 % | S8 |
| O4 | Valider l'utilité perçue | Utilisatrices déclarant « je sais combien je gagne » | ≥ 70 % | S8 |
| O5 | Valider le débouché | Maquette de relevé jugée pertinente par ≥ 1 microfinance | ≥ 1 avis écrit | Avant la présentation |
| O6 | Engager les collaborateurs | Collaborateurs mobilisés avec parrainage actif | 8 | Tout au long |

> Les cibles sont des hypothèses de travail à confirmer au cadrage.

## 3. Périmètre (résumé — détail dans `cahier-des-charges.md`)
- **Dedans :** bot WhatsApp vocal en français simple (nouchi exclu, langue locale ensuite), journal simplifié, réponses et bilan vocaux, console coach, consentement, pilote de 50 commerçantes d'un marché d'Abidjan.
- **Dehors (MVP) :** dioula/baoulé, dossier de crédit automatisé, formalisation OHADA, intégrations microfinance, application mobile native.

## 4. Parties prenantes

| Partie prenante | Rôle | Intérêt / attente | Influence |
|-----------------|------|-------------------|-----------|
| Commerçantes pilotes | Utilisatrices finales | Simplicité, confiance, gain réel | Élevée (adoption) |
| Comité RSE / Direction | Sponsor, valide | Impact, image, maîtrise du risque | Élevée |
| Risk Management / Juridique du cabinet | Valide le cadre des attestations | Indépendance, responsabilité | Élevée (bloquante) |
| IT / Sécurité du cabinet | Hébergement, données | Conformité, sécurité | Moyenne |
| Équipe projet (8) | Réalisation | Sens, charge raisonnable | Élevée |
| Associations de marché | Accès terrain | Légitimité, bénéfice pour leurs membres | Élevée |
| Microfinances / FAFCI | Débouché crédit | Dossiers fiables | Moyenne (V1), élevée (V2) |
| Partenaires IA langues locales | V2 langues | Visibilité, données | Moyenne |
| ARTCI | Régulateur données | Conformité | Élevée (réglementaire) |
| Meta (WhatsApp Business) | Plateforme | Respect des politiques | Élevée (dépendance) |

## 5. Gouvernance
- **Comité de pilotage (COPIL)** : Sponsor, Lead, Risk/Juridique. À chaque jalon, 45 min.
- **Point d'équipe** : hebdomadaire, 30 min, hors périodes de pointe.
- **Revue de sprint + rétrospective** : toutes les 2 semaines, 45 min.
- **Décisions** : consignées dans un journal des décisions (`decisions/`), format ADR.
- **Escalade** : blocage > 5 jours ouvrés → Lead → Sponsor.

## 6. Contraintes et hypothèses
- Disponibilité bénévole plafonnée (hypothèse : 3 h/semaine par membre, 0 sur pics de clôture/déclarations).
- Budget : à valider (voir `02-planning/budget-ressources.md`).
- Aucune mission d'audit : les livrables ne sont pas des états certifiés.
- Dépendance à WhatsApp Business et à un prestataire de reconnaissance vocale.

## 7. Critères de succès du projet
1. Démo du moment BOOM réussie en conditions réelles.
2. Pilote mené sans incident de données ni réclamation juridique.
3. Objectifs O2 à O4 atteints ou plan de correction validé.
4. Modèle documenté et réplicable (guide de réplication pour d'autres bureaux).

## 8. Validation
| Nom | Rôle | Date | Signature |
|-----|------|------|-----------|
| | Sponsor | | |
| | Lead | | |
| | Risk / Juridique | | |
