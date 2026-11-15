# État du projet (à lire en début de session, à mettre à jour en fin de session)

> 10 lignes maximum par mise à jour. Le but : ne pas repartir de zéro et économiser du contexte.

## Instantané
- **Date :** 2026-11-14
- **Phase :** Cadrage (documents rédigés, rien de codé)
- **Stack :** non choisie (propositions dans `05-stack/propositions.md`, option B pressentie)
- **Dépôt Git :** non initialisé

## Fait
- Analyse critique, charte, cahier des charges, périmètre MVP (8 semaines), planning, risques, specs Gherkin, stratégie de tests, règles du projet v0.2.

## Décisions prises
- Projet recadré : démonstrateur + pilote éclair de 10-15 commerçantes ; pas de dossier de crédit réel.
- Code généré à 100 % par IA, seuils de qualité stricts (règles §6.1).

- Approche « maquette d'abord » retenue (proposition du Lead) : contrats + simulateur avec adaptateurs factices, puis remplacement port par port ; détail dans `02-planning/jalons-integration.md`. Risque principal : STT réel découvert tard → un vrai vocal par un vrai STT dès J2.

- Simulateur en local, données synthétiques réalistes ; construction du cœur métier vers WhatsApp (C0→C5) ; validation du design par le Lead d'abord, **en attente de ses directives avant tout travail de conception**.

- **Fin du projet : mi-décembre (15/12/2026).** Début 16/11. Livrable = démonstrateur local + dossier + démo ; pas de pilote réel ; WhatsApp réel = option. Jalons : D 25/11, M 02/12, I1 09/12, R 11/12, L 15/12. Source : `02-planning/jalons-integration.md` v0.2.
- Docs à réaligner : charte (O2-O4), cahier des charges (pilote, FR déclassées).

## Ouvert / bloquant
- Dates exactes du challenge (janvier ?), budget, désignation du « technique », hébergement, validation Risk du relevé.

## Prochaine étape
- Valider les règles du projet, puis ADR de stack.

## Pièges connus
- Valeurs par défaut des linters non vérifiées : à confirmer avec la stack.
