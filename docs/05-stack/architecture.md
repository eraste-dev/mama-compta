# Architecture : stack, composants et communications

Statut au 11/12/2026 : les §1 à §7 décrivent **ce qui est codé** (démonstrateur local). Ce qui est prévu pour le pilote est marqué « pilote ». Le **§8 décrit la cible du périmètre v0.3, non codée, à valider** : base de données, profil, planificateur, crédit, coach. Décisions de fond : [ADR-005](adr-005-stack-demonstrateur.md) (stack, hébergement), [ADR-006](adr-006-stockage-base-de-donnees.md) (stockage) ; fournisseurs d'IA : [fournisseurs-ia.md](fournisseurs-ia.md).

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

> **Écart avec la cible** : le code utilise aujourd'hui des fichiers JSONL derrière l'interface `entries`, et garde le consentement en mémoire. L'**ADR-006 (proposé)** remplace cela par PostgreSQL dès le développement, sans SQLite. Les fichiers actuels ne sont pas migrés : ce sont des données fictives. Voir le §8.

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
- Stockage PostgreSQL à la place des fichiers JSONL (ADR-006) et tout le §8 (périmètre v0.3).
- Transcription et voix en ligne : l'audio partirait avant le consentement, à traiter avant de l'autoriser (fournisseurs-ia.md §10).
- Hébergement managé et accès nominatifs (ADR-005).

## 8. Cible du périmètre v0.3 (non codée, à valider)

> Tout ce qui suit est une **proposition de référence pour le code futur**. Rien n'existe encore. Décisions D1 à D8 : [revue-existant-v0.3.md](../01-cadrage/revue-existant-v0.3.md) ; scénarios : `03-specs/features/` (`credit`, `rattrapage`, `bilan_du_soir`, `code_acces`).

### 8.1 Vue d'ensemble cible

```mermaid
flowchart LR
  subgraph Poste["Poste local (Docker Compose) puis hébergement managé"]
    direction LR
    UI["Interface React<br/>Parler · Suivi · Back-office · Coach"]
    API["API Go (Gin)"]
    SCH["Planificateur<br/>(dans l'API, derrière un port)"]
    STT["whisper.cpp<br/>réseau interne"]
    PG[("PostgreSQL<br/>journal · règlements · profils<br/>coachs · audit · revues")]
  end
  LLM["LLM compatible OpenAI"]
  OUT["Port d'envoi<br/>boîte locale (démo) · WhatsApp (pilote)"]

  UI -- "messages, journal, coach" --> API
  API -- "audio → texte" --> STT
  API -- "texte → intention" --> LLM
  API <-- "transactions" --> PG
  SCH -- "bilans à envoyer, marqueur unique" --> PG
  SCH -- "bilan du soir" --> API
  API -- "message proactif" --> OUT
  OUT -. "démo : affiché dans l'interface" .-> UI
```

Points nouveaux : un seul **PostgreSQL** pour tout ce qui est conservé ; le **planificateur** (D5) vit dans l'API mais derrière un port, et réserve en base le marqueur du jour avant d'envoyer ; l'**envoi** est un port distinct, donc le moteur de conversation n'a ni horloge ni canal.

### 8.2 Paquets du backend : ajouts et changements

| Paquet | Statut | Rôle | Décision |
|---|---|---|---|
| `entries` | **à modifier** | Ajoute état de règlement, date de l'opération, indicateur d'estimation, tiers facultatif ; règlements liés (ajout seul) | D1, D2, D3 |
| `store` (ou `postgres`) | **nouveau** | Implémente `Ledger`, `Profiles`, `Reviews`, audit sur PostgreSQL, requêtes sqlc, migrations | ADR-006 |
| `profile` | **nouveau** | Heure et activation du bilan, consentement conservé, code d'accès (empreinte, blocage, essais) | D4, D8 |
| `schedule` | **nouveau** | Décide qui reçoit son bilan et quand ; réserve le marqueur du jour ; horloge injectable | D5 |
| `outbound` | **nouveau** | Port d'envoi d'un message proactif ; adaptateurs « boîte locale » puis WhatsApp | D5 |
| `coach` | **nouveau** | Rattachement avec accord, vue du journal des commerçantes suivies, journal des lectures, réinitialisation du code | D6 |
| `reporting` | **à modifier** | Gain à l'encaissement ou au paiement ; restes à encaisser et à payer ; bilan du soir ; bilan du mois distinct (D7) | D1, D3, D7 |
| `conversation` | **à modifier** | Reconnaît crédit, règlement, total de rattrapage, dates, code, « bilan de ce soir » ; ne garde plus d'état en mémoire | D1 à D8 |
| `money`, `confirmation`, `understanding`, `speech`, `messages`, `config`, `admin`, `review` | inchangés dans le principe | `review` et `admin` passent leurs fichiers à la base | ADR-006 |

```mermaid
flowchart TD
  cmdapi["cmd/api<br/>(assemblage)"]
  httpapi["httpapi"]
  conversation["conversation"]
  schedule["schedule"]
  coach["coach"]
  profile["profile"]
  outbound["outbound"]
  store["store<br/>(PostgreSQL)"]
  entries["entries"]
  reporting["reporting"]
  messages["messages"]
  money["money"]

  cmdapi --> httpapi & schedule & store & outbound
  httpapi --> conversation & coach
  schedule --> profile & entries & reporting & messages & outbound
  coach --> entries & profile
  conversation --> profile & entries & reporting & messages
  store -. "implémente les ports" .-> entries & profile & coach
  reporting --> entries & money
  messages --> reporting & money
  entries --> money
```

Les paquets métier **ne dépendent pas de `store`** : ils déclarent des ports (`Ledger`, `Profiles`, `Assignments`) que `store` implémente. Seul `cmd/api` assemble.

### 8.3 Modèle de données cible

```mermaid
erDiagram
  MERCHANT ||--|| PROFILE : has
  MERCHANT ||--o{ CONSENT : gives
  MERCHANT ||--o{ ENTRY : owns
  ENTRY ||--o{ SETTLEMENT : "settled by"
  ENTRY o|--o| ENTRY : replaces
  MERCHANT ||--o{ ASSIGNMENT : "followed through"
  COACH ||--o{ ASSIGNMENT : follows
  COACH ||--o{ ACCESS_LOG : reads
  MERCHANT ||--o{ DAILY_DIGEST : receives

  ENTRY {
    id uuid
    kind enum
    amount_fcfa bigint
    occurred_on date
    recorded_at timestamptz
    estimated bool
    settlement_state enum
    counterparty text
    source_id text
  }
  SETTLEMENT {
    id uuid
    entry_id uuid
    amount_fcfa bigint
    occurred_on date
    recorded_at timestamptz
  }
  PROFILE {
    digest_hour time
    digest_enabled bool
    code_hash bytea
    locked_until timestamptz
    failed_attempts int
  }
  DAILY_DIGEST {
    day date
    status enum
    attempts int
  }
  ASSIGNMENT {
    consent_at timestamptz
    revoked_at timestamptz
  }
```

Règles portées par la base (ADR-006) : montants entiers `>= 0` ; `source_id` unique par commerçante ; somme des règlements actifs ≤ montant de l'écriture, vérifiée en transaction ; journal, règlements et audit en ajout seul ; `(merchant, day)` unique dans `daily_digests`.

### 8.4 Calcul du gain (référence pour `reporting`)

| Cas | Compté dans le gain | Dit à part |
|---|---|---|
| Vente ou achat payé | à sa date d'opération | |
| Vente à crédit non encaissée | non | « X francs restent à encaisser » |
| Achat à crédit non payé | non | « X francs restent à payer » |
| Règlement (total ou partiel) | à sa propre date d'opération | reste restant |
| Estimation (rattrapage) | oui | dite « environ » (D3) |
| Dépense personnelle | non, au bilan du soir | annoncée à part (D7) ; le bilan du mois garde son « reste après la maison » |
| Écriture annulée | non | |

Les rapports se font sur la **date de l'opération**, pas sur l'heure d'enregistrement. Une date future est refusée ; il n'y a pas de limite dans le passé (D2).

### 8.5 Bilan du soir (D5, FR-032)

```mermaid
sequenceDiagram
  participant S as Planificateur
  participant D as daily_digests
  participant P as Profil
  participant R as reporting
  participant O as Port d'envoi
  actor U as Commerçante

  S->>P: qui a le bilan actif et une heure passée ?
  S->>D: réserve (commerçante, jour), clé unique
  alt déjà réservé
    D-->>S: conflit, on saute (aucun second envoi)
  else réservé
    S->>R: gain du jour, restes, estimations (écritures confirmées seulement)
    alt code d'accès actif
      S->>O: message sans montant, invitation à dire le code
    else pas de code
      S->>O: bilan vocal complet
    end
    O-->>U: message
    S->>D: marque « envoyé » (ou « échoué » puis reprises limitées)
  end
```

Hors de la fenêtre de 24 h de WhatsApp, l'envoi passe par un modèle approuvé par Meta, sans montant (pilote). Chaque envoi est un **coût variable** (NFR-013).

### 8.6 Accès du coach (D6)

| Route prévue | Usage |
|---|---|
| `GET /coach/merchants` | Commerçantes rattachées avec accord actif, par référence pseudonyme |
| `GET /coach/merchants/:ref/journal` | Journal complet ; **chaque lecture** ajoute une ligne à `access_log` |
| `POST /coach/merchants/:ref/entries/:id/correct` | Correction tracée (FR-021) : nouvelle ligne, jamais de modification |
| `POST /coach/merchants/:ref/reset-code` | Réinitialise le code d'accès, tracé, sans jamais le lire |

Authentification obligatoire (NFR-005), commerçantes d'un autre coach inaccessibles, noms de clients masqués par défaut. À valider avec le juridique avant tout pilote réel.

### 8.7 Ordre de réalisation proposé
1. Base PostgreSQL dans `compose.yaml`, migrations, paquet `store` derrière les ports existants (`Ledger`), tests d'intégration sur PostgreSQL réel.
2. Modèle du journal : règlement, date, estimation (`entries`, `reporting`).
3. Profil et consentement conservé (`profile`).
4. Crédit et rattrapage dans `conversation` ; bilan du soir (`schedule`, `outbound`).
5. Code d'accès, puis rattachement et vue du coach (`coach`) après validation du juridique.

À chaque lot : test rouge d'abord, couverture ≥ 80 %, docstrings avec les `FR-xxx`, et mise à jour de `ETAT-DU-PROJET.md`.
