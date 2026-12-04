# État du projet (à lire en début de session, à mettre à jour en fin de session)

> 10 lignes maximum par mise à jour. Le but : ne pas repartir de zéro et économiser du contexte.

## Instantané
- **Date :** 2026-11-25
- **Phase :** Cadrage terminé, planification en place, maquette en cours (rien de codé)
- **Stack :** ADR-005 proposé : TypeScript strict, un dépôt (Python si le « technique » préfère) ; à valider
- **Dépôt Git :** initialisé, branche `main`, 2 commits ; des docs récents restent à committer

## Fait
- Cadrage complet, jalons v0.2, `features-perimetre.md`, `check-standard.md`, plans et user-cases des sprints S1 et S2.
- Réponses partielles du Lead (`directives-lead-questionnaire.md`) : vouvoiement, appel par le nom (sans « Maman »), voix paramétrables, phrases normales ; questions de détail en pause jusqu'aux tests.
- Réunion du 12/11 : 4 comités formés ; développement et application = Pascal et Eraste.
- Maquette : générée avec un outil externe à partir d'un prompt (5 écrans mobiles : accueil, écoute, confirmation, noté, bilan ; + vue coach). Références Dribbble en cours de choix.

## Décision du 2026-12-04
- Langue : français simple, nouchi exclu (V2) ; une langue locale (dioula ou baoulé) ensuite. Cahier des charges, charte, périmètre MVP, R01 (score 12 → 8, à confirmer par le spike G0) et docs de planning/stack alignés. Non committé.
- Laissés tels quels : `00-analyse-critique.md` (historique), questionnaire du Lead, persona « Mère Awa ».

## Décisions (inchangées)
- Démonstrateur local + dossier + démo, fin le 15/12/2026 (jalons M 02/12, I1 09/12, R 11/12, L 15/12) ; pas de pilote réel ; WhatsApp réel = option.
- Approche « maquette d'abord » : simulateur à adaptateurs factices remplacés port par port ; un vrai vocal par un vrai STT dès J2.

## Ouvert / bloquant
- Désignation du « technique » (décide A ou B de l'ADR-005), budget, hébergement, dates du challenge, validation Risk du relevé.
- Réaligner la charte (O2-O4) et le cahier des charges (pilote, FR déclassées).

## Prochaine étape
- Valider la maquette avec le Lead, valider l'ADR-005, committer les docs en attente, démarrer S1.
