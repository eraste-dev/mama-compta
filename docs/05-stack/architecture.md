# Architecture : stack, composants et communications

Statut au 11/12/2026 : décrit **ce qui est codé** (démonstrateur local). Ce qui est prévu pour le pilote est marqué « pilote ». Décisions de fond : [ADR-005](adr-005-stack-demonstrateur.md) ; fournisseurs d'IA : [fournisseurs-ia.md](fournisseurs-ia.md).

## 1. Stack réellement en place

| Couche | Technologie | Rôle | Où |
|---|---|---|---|
| Cœur métier et API | Go 1.27, Gin | Seul à calculer, confirmer et écrire (FR-007) | `src/backend` |
| Interface | React 19, Vite, TypeScript, MUI, TanStack Query, Zod | Simulateur WhatsApp (« Parler »), suivi, back-office | `src/frontend` |
| Transcription (STT) | whisper.cpp (modèle `small`, VAD Silero), conteneur interne | audio → texte, sans port publié | `src/compose.yaml` |
| Compréhension (LLM) | API compatible OpenAI (Ollama en local, `qwen3.5:4b`) | texte → intention, jamais de calcul | `internal/understanding` |
| Voix (TTS) | Voix du navigateur (démo) | texte → audio | `frontend/src/services/speech.ts` |
| Stockage | **Fichiers JSONL en ajout seul** (journal, audit, revues) + `settings.json` | Corrections = nouvelle écriture tracée | volume `/data` |
| Orchestration | Docker Compose, réseau interne `voice` | Tout en local, `127.0.0.1` seulement | `src/compose.yaml` |

> **Écart avec l'ADR-005** : l'ADR prévoit SQLite puis PostgreSQL. Le code utilise aujourd'hui des fichiers JSONL derrière l'interface `entries`. C'est suffisant pour la démo ; le passage à PostgreSQL (pilote) ne touchera que ce paquet. À mentionner à la validation de l'ADR.

## 2. Vue d'ensemble des communications

```mermaid
flowchart LR
  subgraph Poste["Poste local (Docker Compose)"]
    direction LR
    UI["Interface React<br/>Parler · Suivi · Back-office"]
    API["API Go (Gin)<br/>127.0.0.1:8080"]
    STT["whisper.cpp<br/>réseau interne, sans port publié"]
    FILES[("Fichiers /data<br/>journal · audit · revues · réglages")]
  end
  LLM["LLM compatible OpenAI<br/>Ollama local ou API en ligne"]
  WA["WhatsApp Cloud API (Meta)<br/>pilote, phase 2"]

  UI -- "POST /api/messages (texte ou audio)" --> API
  UI -- "GET /api/merchants/:id/journal" --> API
  UI -- "/admin/* (session, mot de passe haché)" --> API
  API -- "audio → texte" --> STT
  API -- "texte → intention (si les règles échouent)" --> LLM
  API -- "ajout seul" --> FILES
  WA -. "webhook signé (pilote)" .-> API
```

Points de sécurité visibles sur le schéma : le STT n'est pas joignable de l'extérieur ; l'API n'écoute que la boucle locale ; le LLM n'est appelé qu'après consentement et seulement si les règles ne comprennent pas.

## 3. Paquets du backend et dépendances

Dépendances **réelles** (imports Go), extraites du code. Le sens va du paquet qui importe vers le paquet importé.

```mermaid
flowchart TD
  cmdapi["cmd/api<br/>(assemblage)"]
  httpapi["httpapi<br/>routes Gin"]
  admin["admin<br/>back-office, auth, audit"]
  conversation["conversation<br/>moteur de dialogue"]
  confirmation["confirmation<br/>machine à états"]
  review["review<br/>revue humaine"]
  understanding["understanding<br/>LLM"]
  speech["speech<br/>STT"]
  entries["entries<br/>journal en ajout seul"]
  reporting["reporting<br/>bilans"]
  messages["messages<br/>catalogue FR"]
  money["money<br/>FCFA en entiers"]
  config["config<br/>ai.yaml"]

  cmdapi --> httpapi & admin & conversation & review & speech & understanding & entries & config
  httpapi --> admin & conversation & entries & reporting & review & speech
  admin --> config
  conversation --> confirmation & entries & messages & money & reporting & review & understanding
  confirmation --> money
  entries --> money
  reporting --> entries & money
  messages --> entries & money & reporting
```

Lecture :
- `money` et `entries` sont la base : tout le reste en dépend, eux ne dépendent de rien (règle « l'argent en entiers, jamais de flottants »).
- `conversation` est le cœur : seul paquet qui orchestre confirmation, compréhension, revue et journal.
- `understanding` et `speech` sont des adaptateurs interchangeables (Strategy/Adapter, NFR de remplacement des fournisseurs). `httpapi` ne connaît pas `understanding` : il passe par `conversation`.

## 4. Parcours principal : un vocal devient une écriture

```mermaid
sequenceDiagram
  actor U as Commerçante
  participant UI as Interface (ou WhatsApp, pilote)
  participant API as API Go
  participant STT as whisper.cpp
  participant C as Moteur de conversation
  participant L as LLM
  participant J as Journal (JSONL)

  U->>UI: vocal « J'ai vendu 5 000 de riz »
  UI->>API: POST /api/messages (audio)
  API->>STT: audio (en mémoire)
  STT-->>API: texte
  API->>C: texte
  C->>C: consentement donné ? règles d'abord
  opt les règles ne comprennent pas
    C->>L: texte (sans nom ni numéro)
    L-->>C: intention + montant tel que dit
  end
  C->>C: le code lit le montant, convertit en FCFA
  C-->>UI: « Vente de 5 000 FCFA, c'est bien cela ? »
  U->>UI: « oui »
  UI->>API: POST /api/messages
  API->>C: confirmation (FR-007)
  C->>J: ajout d'une écriture
  C-->>UI: « C'est noté »
  Note over C,J: Doute ou transcription douteuse : le vocal part dans la file de revue humaine (FR-016), texte seul
```

Aucune écriture n'a lieu avant le « oui ». Une correction ajoute une nouvelle écriture, elle ne modifie pas l'ancienne.

## 5. Interfaces HTTP

| Route | Usage |
|---|---|
| `GET /health` | Santé du service |
| `POST /api/messages` | Message de la commerçante (texte ou audio) |
| `GET /api/merchants/:merchantId/journal` | Journal affiché dans « Suivi » |
| `POST /admin/login`, `POST /admin/logout`, `GET /admin/session` | Session du back-office |
| `GET /admin/providers`, `POST /admin/providers/test`, `POST /admin/providers/activate` | Choix et test des fournisseurs (FR-028, FR-030) |
| `GET /admin/events` | Journal d'audit (FR-031) |
| `GET /admin/reviews`, `POST /admin/reviews/:id/resolve`, `POST /admin/reviews/:id/reject` | Vocaux à vérifier (FR-016) |

Le préfixe exact des routes d'administration est à confirmer dans `httpapi` ; le tableau reprend les routes lues dans le code.

## 6. Graphe généré par graphify

graphify a analysé les 198 fichiers de code de `src/` : 798 nœuds, 1 510 liens, 109 communautés (extraction structurelle du code seulement, sans lecture sémantique des documents).

- Page interactive : `graphify-out/graph.html` (à ouvrir dans un navigateur).
- Rapport : `graphify-out/GRAPH_REPORT.md`.
- Les communautés trouvées recoupent bien les paquets : `conversation` (2 groupes), `httpapi` (2), `entries`/`admin`, `review`, `speech`/`understanding`, `money`/`reporting`, `config`, `admin`/`services` du front.
- Nœuds les plus connectés : `fatal()`, `consented()`, `Engine`, `Parse()`, `open()`, `newHarness()`, `New()`, `Config`, `adminRouter()`, `answering()`. `Engine` (conversation) est le vrai pivot métier ; les autres sont surtout des fonctions d'assemblage ou de test.

Pour régénérer après des changements de code : `/graphify src --update`. Le dossier `graphify-out/` est un produit généré (886 Ko de JSON) : à ne pas versionner sans décision.

## 7. Ce qui reste à faire (pilote)

- Adaptateur WhatsApp : interface `Channel`, webhook signé `X-Hub-Signature-256`, déduplication, traitement un message à la fois (ADR-005).
- Stockage PostgreSQL à la place des fichiers JSONL.
- Transcription et voix en ligne : l'audio partirait avant le consentement, à traiter avant de l'autoriser (fournisseurs-ia.md §10).
- Hébergement managé et accès nominatifs (ADR-005).
