# État du projet (à lire en début de session, à mettre à jour en fin de session)

> 10 lignes maximum par mise à jour. Le but : ne pas repartir de zéro et économiser du contexte.

## Instantané
- **Date :** 2026-12-10
- **Phase :** développement démarré (cœur métier) ; livraison le 15/12
- **Stack (10/12) :** ADR-005 révisé : Go (Gin) + React/Vite, Python si besoin IA, WhatsApp Cloud API, pilote sur Scalingo proposé ; à valider par le Lead. Détail dans l'ADR.
- **Dépôt Git :** `main` et `docs/langue-francais-simple` non poussés au distant (dernier état connu).

## Code au 10/12 (branche `feat/FR-005-coeur-metier`)
- Cœur Go + parcours texte avec consentement + API : `just check` vert ; parcours complet vérifié (non committé).
- Front : refonte minimaliste (clair/sombre, mobile et PC), vérifiée dans le navigateur ; disposition à bulle + écran d'écoute, tiroir, cartes façon blog Google, page « Nos offres » vide, tiroir épinglable ou en icônes, SimpleBar, saisie voix d'abord, bulle animée, écoute sous la discussion ; accueil « grande question » validé (10/12), dernière itération visuelle conseillée ; voix non comprise ; non committé, pas encore dans Docker.
- Dépôt GitHub public : push en attente de passage en privé. Relecture par Pascal à faire.

## Ajout du 10/12 (non committé)
- Salut compris, unité gardée (« 3 sacs de riz »), bilan du mois (FR-012, définition du « reste » à valider), effacement confirmé (FR-019).
- Textes sortis du code : `locales/fr.json` (API et interface).
- Reste Must : voix (FR-001/002/010), revue humaine (FR-016), journal conservé au redémarrage.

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
- Validation de l'ADR-005 par le Lead, budget, hébergement, dates du challenge, validation Risk du relevé.
- Réaligner la charte (O2-O4) et le cahier des charges (pilote, FR déclassées).

## Prochaine étape
- Retours sur le design, puis godog et SQLite ; Lead : ADR-005 et phrases.
- Fournisseurs IA et back-office : étape 1 faite (`src/config/ai.yaml`, Ollama `qwen3.5:4b`, repli règles), non committée ; suite et back-office dans `05-stack/fournisseurs-ia.md`.
