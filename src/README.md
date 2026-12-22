# Code de Maman Compta

Stack et choix : [ADR-005](../docs/05-stack/adr-005-stack-demonstrateur.md). Règles : [règles du projet](../docs/06-regles-projet/regles-projet.md).

## Lancer
Voir le [README racine](../README.md). Depuis la racine : `just up`, `just down`, `just test`, `just lint`, `just check`.

Sans Docker : installer Go 1.27, puis `cd backend && go test ./... && go run ./cmd/api`.

## Organisation

| Dossier de `backend/` | Rôle | Exigences |
|---|---|---|
| `internal/money` | Montants entiers, lecture d'un montant dit | FR-005 |
| `internal/confirmation` | Confirmation, correction, refus, expiration | FR-006, FR-007, FR-008 |
| `internal/entries` | Journal en ajout seul, correction tracée, anti-doublon | FR-008, FR-009, FR-021, NFR-010 |
| `internal/reporting` | Résultat jour, semaine, mois | FR-011, NFR-015 |
| `internal/messages` | Phrases dites à la commerçante | FR-010, NFR-008 |
| `internal/conversation` | Consentement, compréhension par mots-clés, parcours complet | FR-003, FR-004, FR-006, FR-018 |
| `internal/understanding` | Classement par modèle des tournures inconnues | FR-003, NFR-014 |
| `internal/speech` | Transcription des vocaux, avec le doute de la transcription | FR-001, FR-002, FR-016 |
| `internal/review` | File de revue humaine des vocaux mal compris (texte seul, ajout seul) | FR-016, FR-021 |
| `internal/config` | Choix des fournisseurs d'IA, contrôles de sortie des données | NFR-005, NFR-007, NFR-014 |
| `internal/httpapi`, `cmd/api` | Serveur HTTP local, contrat dans `openapi.yaml` | |

## Règle de sécurité du montant
Au moindre doute (« 75 », deux montants, décimale, « pièces »), le code ne devine pas : il redemande.

## Pas encore fait
- Revue humaine (FR-016) : reste la purge à 30 jours et le retour de la correction vers la commerçante (elle devra la confirmer, FR-007). Le seuil de confiance est à calibrer sur de vraies voix.
- Exécution automatique des scénarios `.feature` (godog).
- Stockage durable : **le journal est en mémoire et se perd à l'arrêt**.
- Vraie synthèse vocale (la démo utilise la voix du navigateur), WhatsApp, accueil guidé (FR-017).
- Interface dans l'image Docker (elle se lance avec `bun run dev`).

## À valider par le Lead
- Les phrases de `internal/messages`.
- Le sens de « pièces » dans un montant (refusé pour l'instant).
- Réponses acceptées comme « oui » ou « non » : `internal/confirmation`.

## Textes et traduction
Aucune phrase dans le code. Un fichier par langue :
- phrases dites à la commerçante : `backend/internal/messages/locales/fr.json` ;
- libellés de l'interface : `frontend/src/locales/fr.json`.

Les `{variables}` ne se traduisent pas ; un test vérifie que chaque langue les garde toutes.
Reste à faire pour une seconde langue : choisir la langue par commerçante, et sortir aussi
le vocabulaire **compris** (`vendu`, `oui`, nombres) de `conversation/`, `confirmation/` et `money/`.
Si le texte du consentement change, mettre à jour `consentTextVersion`.

## Compréhension par modèle (FR-003)

Réglée dans [config/ai.yaml](config/ai.yaml) ; `active: rules` désactive l'IA. En local, Ollama doit tourner sur le poste avec le modèle indiqué ; s'il est arrêté, l'application fonctionne avec les seules règles. Détails : [fournisseurs-ia.md](../docs/05-stack/fournisseurs-ia.md).

## Voix (FR-001, FR-002, FR-010)

`just up` démarre aussi la transcription (whisper.cpp, modèle `small`, environ 470 Mo téléchargés au premier lancement). Elle n'a ni port publié ni accès à Internet, et ne garde l'audio qu'en mémoire. L'interface envoie le vocal à `/api/transcriptions`, puis le texte à `/api/messages` ; la réponse est lue par une voix française **installée sur le poste**. Environ 5 secondes par vocal avec 2 processeurs alloués à Docker. `stt: {active: rules}` dans [config/ai.yaml](config/ai.yaml) désactive la voix.
