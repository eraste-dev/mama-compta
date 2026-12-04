# Choix de la stack — à faire APRÈS validation du cadrage

Ce dossier est volontairement vide de décision. Le choix se fait par ADR (Architecture Decision Record) une fois les exigences figées et le spike réalisé, car la stack dépend de faits encore inconnus.

## Critères de décision (pondérés au moment de l'ADR)
1. Qualité de l'ASR sur français simple (accent ivoirien) (résultat du spike, G0).
2. Capacité de l'équipe : 2 profils Tech à ~4 h/semaine → privilégier les briques managées, peu de code maison.
3. Conformité et hébergement des données (ARTCI, politique IT du cabinet) → question Q7.
4. Coût par utilisatrice et par mois (NFR-013) et plafond budgétaire (Q2).
5. Réversibilité : STT/TTS/LLM interchangeables derrière des interfaces (NFR-014).
6. Délai d'approbation et contraintes WhatsApp Business.
7. Évolutivité vers le dioula/baoulé et les partenaires IA locaux.
8. Testabilité (doublures de STT/TTS, exécution des specs BDD).

## Décisions à prendre (une ADR chacune)
| ADR | Décision |
|-----|----------|
| ADR-001 | Accès à WhatsApp : API Cloud directe ou prestataire (BSP) |
| ADR-002 | Reconnaissance vocale : fournisseur(s) retenus après spike |
| ADR-003 | Extraction/compréhension : règles + LLM, et lequel |
| ADR-004 | Synthèse vocale (voix, langue, naturel) |
| ADR-005 | Backend et orchestration (code vs low-code) |
| ADR-006 | Base de données, hébergement, région, sauvegardes |
| ADR-007 | Console coach (outil existant vs développement) |
| ADR-008 | CI/CD, observabilité, gestion des secrets |

## Modèle d'ADR
```
# ADR-00X — Titre
Statut : proposé | accepté | remplacé
Contexte :
Options considérées (≥ 3) :
Critères et notation :
Décision :
Conséquences (positives / négatives) :
Date, auteurs :
```
