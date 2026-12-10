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
| `internal/httpapi`, `cmd/api` | Serveur HTTP | |

## Règle de sécurité du montant
Au moindre doute (« 75 », deux montants, décimale, « pièces »), le code ne devine pas : il redemande.

## Pas encore fait
- Cas d'usage reliant confirmation, journal et messages ; routes correspondantes.
- Extraction de l'intention, du produit et de la quantité (FR-003, FR-004).
- Exécution automatique des scénarios `.feature` (godog).
- Stockage durable : **le journal est en mémoire et se perd à l'arrêt**.
- Interface React (`frontend/`), voix, WhatsApp, consentement (FR-017, FR-018).

## À valider par le Lead
- Les phrases de `internal/messages`.
- Le sens de « pièces » dans un montant (refusé pour l'instant).
- Réponses acceptées comme « oui » ou « non » : `internal/confirmation`.
