# Périmètre, MVP et feuille de route — v0.2 (recadrée)

> **Contraintes validées le 14/11/2026 :** challenge attendu en janvier 2027 (date à confirmer) · projet complet sur ~2 mois dont développement < 1,5 mois · aucun budget alloué (à chiffrer) · équipe sans développeur (comptables, juridique, fiscalité) · aucun serveur ni hébergement défini.
> La v0.1 (pilote de 50 commerçantes sur 3 mois, dossier de crédit à 6 mois) est **abandonnée** : intenable dans ce délai.

> **v0.3 (11/12/2026), à valider par le Lead.** Le 15/12 est une réunion d'avancement (quelques écrans, même non fonctionnels), **pas une date limite** : le pilote réel redevient possible avant le challenge de janvier (date à confirmer). Le ciblage devient **inclusif** et le MVP est élargi selon les réalités du terrain : voir le §8.

## 1. Reformulation de l'ambition
Le projet livré au challenge est un **démonstrateur crédible + un mini-pilote éclair**, pas un produit déployé.

| Dans le dossier initial | Réaliste en 2 mois | Comment on le présente |
|---|---|---|
| Pilote 50 commerçantes, 3 mois | **10 à 15 commerçantes, 2 semaines** de test réel | « Pilote éclair » : premiers résultats, la montée à 50 est la suite |
| Dossier de crédit après 6 mois | **Modèle de relevé + exemple** sur données de pilote/simulées | « Voici ce qu'elle aura à M6 », sans promettre un crédit |
| Dioula et baoulé en V2 | Inchangé (hors périmètre) | Feuille de route avec un partenaire |
| Moment BOOM live | Conservé, avec plan B enregistré | Une commerçante du mini-pilote |

## 2. Définition du MVP
> **MVP = une commerçante (ou un commerçant) dit une vente ou une dépense en français simple sur WhatsApp, l'IA la relit, elle confirme, le journal se remplit, et elle peut demander « j'ai gagné combien ? » et recevoir la réponse en voix. Un coach humain rattrape les erreurs.**

Hypothèse à valider : *une commerçante non lettrée utilise spontanément ce journal vocal et comprend sa réponse.*

## 3. MoSCoW recadré

| Bloc | Must (MVP 8 semaines) | Should (si temps) | Won't (après le challenge) |
|---|---|---|---|
| Canal | WhatsApp vocal | Relances manuelles par coach | Relances automatiques |
| Langues | Français simple (tournures courantes du commerce tolérées) | — | Nouchi, dioula, baoulé (une langue locale en premier) |
| Intentions | Vente, achat/dépense, « combien j'ai gagné ? » | Dépense perso vs pro | Crédit client/fournisseur, stock |
| Compta | Journal de trésorerie, résultat jour/semaine | Résultat mensuel auto | Marge par produit, SYSCOHADA |
| Restitution | Réponse vocale à chaque saisie, bilan à la demande | Bilan mensuel via modèle WhatsApp | Alertes automatiques |
| Qualité | Confirmation obligatoire, correction, revue humaine | — | Apprentissage sur corrections |
| Pilotage | **Tableau de suivi simple** (feuille de calcul), mode démo | Console coach dédiée | KPI automatisés |
| Crédit | Maquette de relevé d'activité | — | Génération 6 mois, intégration |
| Conformité | Consentement oral, suppression manuelle, registre, cadre juridique | — | DPIA complète |

Exigences de la v0.1 à **déclasser** : FR-013 (bilan auto) → Should ; FR-014, FR-015, FR-023 → Won't ; FR-020/021 (console coach) → simple feuille de calcul + correction manuelle ; FR-022, FR-024 → Should ; FR-026 → maquette ; NFR-004 → Won't ; NFR-013 → suivi de coût minimal.

## 4. Principe de conception imposé par les contraintes
- **Aucun développement lourd** : l'équipe n'a pas de développeur. L'architecture doit reposer sur des services managés et de l'orchestration visuelle (low-code), avec du code minimal, écrit avec l'assistance d'un outil d'IA et relu. C'est la contrainte n°1 de l'ADR de stack.
- **Pas de serveur à gérer** : tout est hébergé chez un fournisseur cloud (coût, région et conformité des données à décider).
- **Le goulot est le Lead technique** : il faut désigner **au moins une personne** prête à devenir « le technique », et dimensionner le périmètre à sa capacité (Q3 reste ouverte).

> **Obsolète (14/11/2026) :** les §5 et §6 ci-dessous (versions, portes G0-G3) sont remplacés par [jalons-integration.md](../02-planning/jalons-integration.md) : fin du projet **mi-décembre**, livrable = démonstrateur local, sans pilote réel.

## 5. Plan de version (semaines depuis T0)

| Version | Contenu | Preuve | Semaines |
|---|---|---|---|
| v0.1 Spike | Évaluation vocale sur 50-100 phrases, démarche Meta lancée, modèle comptable validé | Rapport Go/No-Go | S1-S2 |
| v0.5 Prototype | Vocal → écriture → confirmation → réponse vocale | Démo interne | S3-S5 |
| v1.0 MVP | + consentement, correction, suivi coach, mode démo | Recette 5 commerçantes | S6 |
| Pilote éclair | 10-15 commerçantes | Témoignages, taux de compréhension | S7-S8 |
| Démo finale | Moment BOOM | Répétitions J-14, J-7, J-1 | Janvier |

## 6. Portes Go / No-Go recalibrées

| Porte | Critère | Si échec |
|---|---|---|
| G0 (fin S2) | Montants corrects ≥ 85 % sur l'échantillon ; budget minimal validé ; hébergement identifié | Repli « français standard + coach » ; sinon basculer sur un plan B du dossier |
| G1 (fin S5) | Démo bout en bout stable, latence ≤ 20 s | Réduire à 2 intentions |
| G2 (fin S6) | 4 commerçantes sur 5 réussissent une vente sans aide ; validation conformité/Risk | Pas de pilote, démo seule |
| G3 (fin S8) | ≥ 70 % des pilotes actives, ≥ 90 % de montants corrects après confirmation | Présenter les résultats tels quels, sans extrapoler |

> **Seuil de décision pour le plan B :** si G0 est un No-Go, ou si aucune personne ne peut être désignée « technique » à T0 + 1 semaine, le plan B « Identité 50 » (moins technique, plus logistique) doit être réévalué sérieusement.

## 7. Hors périmètre explicite
Pas de conseil en investissement ou en crédit ; pas de notation de solvabilité ; pas de paiement ; pas d'audit ni de certification ; pas de collecte hors activité déclarée.

## 8. Évolutions v0.3 (à valider par le Lead)

### 8.1 Cible inclusive
- **Priorité aux femmes** du commerce informel (majoritaires, les moins servies), mais **le service n'exclut personne** : aucune règle du produit ne dépend du sexe, le recrutement du pilote vise **au moins 2/3 de femmes**, pas 100 %.
- Textes sans genre grammatical (« Bonjour [prénom] », « vous avez vendu »), **voix paramétrable** (déjà demandée par le Lead), un second persona masculin (vendeur de fruits, réparateur…).
- Question ouverte : le nom « Maman Compta » donne l'impression d'une cible exclusive. Aucune décision avant le pilote ; à tester auprès de commerçant(e)s.

### 8.2 Changements de priorité

| Sujet | Avant | Proposé | Raison terrain |
|---|---|---|---|
| Bilan vocal du soir (FR-032) | absent | **Must** | Valeur visible dès le premier jour |
| Saisie de rattrapage du soir (FR-033) | absente | **Must** | On saisit souvent de mémoire en fin de journée, pas vente par vente |
| Vente et achat à crédit minimal (FR-034) | Won't | **Should** | Sans crédit, le bénéfice est faux pour beaucoup |
| Code d'accès, téléphone partagé (FR-035) | absent | **Should** | Confidentialité dans le foyer |
| Alerte dépenses perso (FR-014) | Should | **Could, désactivée par défaut, ton neutre** | Peut être vécue comme un reproche |
| Coach humain, 1 contact par semaine | suivi | **Condition du pilote** | Circuit de confiance, moteur d'adoption |
| Entretiens terrain (5 à 10) | absents | **Avant tout nouveau développement** | Les besoins réels priment sur les hypothèses |

### 8.3 Indicateur de réussite du pilote
Un seul indicateur principal : **jours avec au moins une écriture, sur 14 jours**, par commerçant(e). Les taux de montants corrects restent un indicateur de qualité, pas de succès.

### 8.4 Ce qui ne change pas
Confirmation obligatoire (FR-007), journal en ajout seul, calcul par le code, revue humaine (FR-016), argent en entiers de FCFA.
