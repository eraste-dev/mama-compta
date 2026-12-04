# Planning, WBS et jalons — v0.2 (recadré sur 8 semaines)

Hypothèse : challenge en janvier 2027 (date à confirmer). Aujourd'hui : 14/11/2026. **Rétro-planning à partir de la date de dépôt/présentation : T0 = date − 8 semaines.** Si le challenge est mi-janvier, T0 ≈ 20/11/2026 ; si fin janvier, T0 ≈ début décembre. La période de Noël et les clôtures de décembre réduisent la capacité réelle (voir risque R07).

Sprints d'1 semaine pendant la construction (équipe réduite, feedback rapide), puis revue toutes les 2 semaines.

## 1. WBS

| Lot | Contenu | Responsable |
|---|---|---|
| L0 Gestion de projet | Charte, planning, risques, COPIL | Lead |
| L1 Métier | Modèle comptable simplifié, vocabulaire, maquette de relevé | Métier |
| L2 Conformité & juridique | Consentement oral, registre, ARTCI, qualification du relevé | Métier (juridique/fiscal) |
| L3 Budget & hébergement | Devis, choix d'hébergeur, coût par utilisatrice | Lead + IT cabinet |
| L4 Plateforme WhatsApp | Compte Business, numéro, modèles de messages | « Technique » |
| L5 Compréhension vocale | Spike, échantillon d'évaluation, extraction | « Technique » |
| L6 Journal & calculs | Écritures, résultat, audit | « Technique » + Métier |
| L7 Restitution vocale | Scripts de réponses, voix | Terrain + « Technique » |
| L8 Terrain | Recrutement 10-15 femmes, onboarding, témoignages | Terrain |
| L9 Partenariats & com | Partenaires, présentation finale | Partenariats/Com |
| L10 Qualité | Tests, recette, répétitions démo | Tous |

## 2. Feuille de route (8 semaines)

> **Obsolète (14/11/2026) :** le projet se termine mi-décembre ; tout le calendrier de ce fichier est remplacé par [jalons-integration.md](jalons-integration.md).
>
> **Mise à jour précédente :** la séquence « maquette d'abord » est détaillée dans [jalons-integration.md](jalons-integration.md) (jalons J0 à J6, portes D, M, I1, R, P). En cas de divergence, ce document-là prévaut ; le tableau ci-dessous est l'ancienne version, conservée pour mémoire.

| Sem. | Objectif visible | Livrables | Porte |
|---|---|---|---|
| S1 | **Cadrage et décisions** | Charte validée, budget minimal, hébergement, désignation du « technique », démarche Meta lancée, 5 entretiens terrain | — |
| S2 | **Spike vocal** | 50-100 vocaux réels enregistrés, mesure de compréhension, modèle comptable v1 | **G0** |
| S3 | Un vocal devient une écriture | Transcription → extraction → relecture | — |
| S4 | Elle répond par la voix | Confirmation, journal, réponse vocale | — |
| S5 | Branché sur WhatsApp | Bout en bout sur numéro de test | **G1** |
| S6 | Prêt pour le terrain | Consentement, suivi coach, recette 5 femmes | **G2** |
| S7-S8 | **Pilote éclair** | 10-15 commerçantes, correctifs quotidiens, témoignages | **G3** |
| Janvier | **Moment BOOM** | Répétitions J-14, J-7, J-1 | — |

Développement effectif : S3 à S6 = **4 semaines**, cohérent avec la contrainte « moins d'1,5 mois ».

## 3. Chemin critique
1. **Décision budget** (S1) : sans budget, rien ne démarre (voix, hébergement, WhatsApp).
2. **Un « technique » désigné** (S1) : sans lui, pas de prototype.
3. **Approbation WhatsApp Business** : délai externe ; démarrer en S1. Repli pour le pilote : numéro de test limité + coachs.
4. **Spike (G0)** : conditionne la faisabilité du STT en français simple (montants inclus).
5. **Recrutement des commerçantes** par une association de marché avant S6.

## 4. Jalons

| Jalon | Semaine | Preuve |
|---|---|---|
| M0 Charte + budget validés | S1 | Document signé |
| M1 Go/No-Go spike | S2 | Rapport |
| M2 Démo bout en bout | S5 | Enregistrement |
| M3 Recette terrain | S6 | PV |
| M4 Lancement pilote éclair | S7 | 10-15 onboardées |
| M5 Fin pilote | S8 | Chiffres et témoignages |
| M6 Démo finale | Janvier | Répétition validée |

## 5. Rituels
Point d'équipe hebdo 30 min ; revue de sprint toutes les 2 semaines ; compte rendu d'1 page au Comité RSE à chaque jalon ; COPIL à chaque porte.

## 6. Suivi
Kanban partagé : *Backlog → Prêt (spec écrite) → En cours → Recette → Fait*. Une tâche entre en *Prêt* seulement si elle référence une exigence FR/NFR et ses critères d'acceptation.
