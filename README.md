# Maman Compta

Comptable vocale sur WhatsApp, en français simple, pour des commerçantes non lettrées : elles disent ce qu'elles ont vendu ou acheté, le système le relit, le note après confirmation et donne le résultat.

## Sommaire
- [État du projet](#état-du-projet)
- [Prérequis](#prérequis)
- [Installation](#installation)
- [Utilisation](#utilisation)
- [Configuration](#configuration)
- [Structure du dépôt](#structure-du-dépôt)
- [Qualité et tests](#qualité-et-tests)
- [Contribuer](#contribuer)
- [Sécurité et données](#sécurité-et-données)
- [Dépannage](#dépannage)
- [Documentation](#documentation)
- [Licence](#licence)

## État du projet
**En développement.** Une vente s'enregistre de bout en bout par l'API, en texte ; il n'y a pas encore d'écran.

| Fonction | État |
|---|---|
| Lecture d'un montant dit (FR-005) | Faite, testée |
| Confirmation, correction, expiration (FR-006 à FR-008) | Faite, testée |
| Journal en ajout seul (FR-009, FR-021) | Fait, en mémoire seulement |
| Résultat jour, semaine, mois (FR-011) | Fait, testé |
| Parcours texte avec consentement (FR-018) | Fait, extraction par mots-clés |
| API | `/health`, `/api/messages`, journal ([contrat](src/openapi.yaml)) |
| Interface, voix, stockage durable, extraction par IA | À faire |
| WhatsApp réel | Phase suivante |

Détail et prochaine étape : [docs/ETAT-DU-PROJET.md](docs/ETAT-DU-PROJET.md).

**Technologies :** Go 1.27 (Gin) pour le cœur et l'API ; React et Vite prévus pour l'interface ([ADR-005](docs/05-stack/adr-005-stack-demonstrateur.md)).

## Prérequis
- [Python](https://www.python.org/downloads/) 3.9 ou plus récent
- [Docker](https://docs.docker.com/get-started/get-docker/) avec Docker Compose, **démarré**

Go n'a pas besoin d'être installé : il tourne dans Docker.

## Installation
Depuis la racine du dépôt cloné :

```bash
python setup.py
```

Le script vérifie les prérequis, installe [`just`](https://github.com/casey/just) s'il manque et prépare les images Docker. `python setup.py --check` vérifie sans rien installer. Sous Linux et macOS, utilisez `python3`.

> `setup.py` n'est pas un fichier d'empaquetage Python : ne lancez pas `pip install .`.

## Utilisation

```bash
just up       # démarre l'application
just health   # doit afficher {"status":"ok"}
just down     # l'arrête
```

Les commandes suivent la forme `just <verbe> [cible] [--option]`. `just --usage <verbe>` détaille une commande.

| Commande | Effet |
|---|---|
| `just` | Liste les commandes |
| `just setup [--check]` | Relance l'installation, ou vérifie seulement |
| `just up [all\|api\|stt\|web] [--no-build]` | `all` (par défaut) : API et transcription dans Docker, puis interface en natif avec Bun (Ctrl+C l'arrête, `just down` arrête Docker) |
| `just down` | Arrête l'application |
| `just restart [all\|api\|stt]` | Redémarre après une modification |
| `just logs [api\|stt] [--tail N] [--no-follow]` | Journaux d'un service |
| `just health` | Vérifie que l'API répond |
| `just test [all\|back\|front]` | Tests Go avec couverture et tests de l'interface |
| `just lint` | Style et seuils de qualité |
| `just fmt` | Formate le code Go |
| `just check` | `test` puis `lint` |

`up`, `up web` et `test front` demandent [Bun](https://bun.sh), Node 22 ou plus récent et `bun install` dans `src/frontend`. Cette syntaxe demande une version récente de `just` (vérifiée avec 1.58).

## Configuration

| Variable | Rôle | Valeur par défaut |
|---|---|---|
| `HTTP_ADDR` | Adresse d'écoute de l'API | `127.0.0.1:8080` (`:8080` dans le conteneur, publié sur la boucle locale seulement) |

Aucun secret n'est nécessaire à ce stade.

## Structure du dépôt

```
.
├── docs/               cadrage, planning, spécifications, stack, règles
├── src/
│   ├── backend/
│   │   ├── cmd/api/    point d'entrée du serveur
│   │   └── internal/   un dossier par fonctionnalité
│   ├── compose.yaml    services Docker : api, test, lint
│   └── README.md       détail du code
├── justfile            commandes locales
└── setup.py            préparation du poste
```

## Qualité et tests
- Test écrit avant le code ; couverture d'au moins 80 % sur le code déterministe.
- Montants en entiers de FCFA, jamais en flottants.
- Seuils de taille et de complexité contrôlés par golangci-lint ([règles §6.1](docs/06-regles-projet/regles-projet.md)).
- Scénarios d'acceptation dans [docs/03-specs/](docs/03-specs/) ; leur exécution automatique reste à mettre en place.

Il n'y a pas encore d'intégration continue : lancez `just check` avant chaque commit.

## Contribuer
1. Partir d'une exigence `FR-xxx` ou `NFR-xxx` du [cahier des charges](docs/01-cadrage/cahier-des-charges.md).
2. Créer une branche courte, par exemple `feat/FR-006-confirmation`. Jamais de commit direct sur `main`.
3. Écrire le test, le voir échouer, puis le code et sa documentation.
4. Lancer `just check`.
5. Committer au format `type: description (FR-xxx)`, sans ligne `Co-Authored-By`.
6. Ouvrir une pull request, relue par une autre personne.

Règles complètes : [docs/06-regles-projet/regles-projet.md](docs/06-regles-projet/regles-projet.md).

## Sécurité et données
- **Aucun secret, audio réel, nom ou numéro d'une vraie personne** dans le dépôt, les journaux ou les prompts.
- Données de test fictives uniquement.
- Aucune écriture comptable sans confirmation de l'utilisatrice.
- N'exposez pas l'API sur Internet : elle n'a pas encore d'authentification.
- Une faille ou une fuite se signale au Lead sous 24 h, sans la décrire dans un canal public.

## Dépannage

| Problème | Solution |
|---|---|
| `Démarrez Docker puis relancez` | Lancer Docker Desktop et attendre qu'il soit prêt |
| `just` introuvable après l'installation | Ajouter au `PATH` le dossier indiqué par `pip`, puis rouvrir le terminal |
| Port 8080 déjà utilisé | Arrêter le programme qui l'occupe, ou changer le port publié dans `src/compose.yaml` et dans la recette `health` |

## Documentation

| Sujet | Document |
|---|---|
| Exigences | [Cahier des charges](docs/01-cadrage/cahier-des-charges.md) |
| Périmètre | [Périmètre MVP](docs/01-cadrage/perimetre-mvp.md) |
| Calendrier | [Jalons](docs/02-planning/jalons-integration.md) |
| Scénarios | [Spécifications](docs/03-specs/README.md) |
| Tests | [Stratégie de tests](docs/04-qualite/strategie-tests-tdd.md) |
| Stack, hébergement, coûts | [ADR-005](docs/05-stack/adr-005-stack-demonstrateur.md) |
| Code | [src/README.md](src/README.md) |

## Licence
Aucune licence n'est définie à ce jour. Usage réservé à l'équipe du projet.
