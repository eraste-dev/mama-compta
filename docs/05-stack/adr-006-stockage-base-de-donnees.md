# ADR-006 — Stockage : base relationnelle, SQLite d'abord, PostgreSQL au pilote

Statut : **proposé (version révisée du 2026-12-18), à valider par le Lead** · Première version : 2026-12-11
Précise et révise le stockage de [ADR-005](adr-005-stack-demonstrateur.md). Sur le fond, cette version **revient au plan de l'ADR-005** (SQLite en démonstration, PostgreSQL au pilote), mais derrière un ORM et des garanties écrites dès maintenant. L'hébergement reste traité par l'ADR-005.

## Ce qui a changé depuis le 11/12
- La première version imposait PostgreSQL partout, y compris en local. **Contrainte nouvelle (18/12)** : le poste de développement fait déjà tourner Docker, Whisper et Ollama ; un service PostgreSQL de plus n'est pas souhaité.
- SQLite tourne **dans le processus de l'API**, sans service ni mémoire en plus.
- Le risque « le SQL à écrire deux fois » vient d'un SQL écrit à la main. Avec un **ORM**, un seul code d'accès sert les deux bases ; seules les migrations propres à une base (déclencheurs, droits) diffèrent.

## Contexte
- Le brainstorm du 11/12 ([revue-existant-v0.3.md](../01-cadrage/revue-existant-v0.3.md)) a décidé D1 à D8. Plusieurs ajoutent des **données liées** que les fichiers JSONL actuels ne garantissent pas : crédits et règlements (D1), date de l'opération et estimations (D2, D3), profil conservé (D4), bilan du soir envoyé une seule fois (D5), rattachement des coachs (D6), code d'accès et blocage qui survivent à un redémarrage (D8).
- Aujourd'hui : journal, règlements, file de revue et audit du back-office en fichiers JSONL en ajout seul, choix du back-office dans `settings.json`, **consentement, profils, marqueurs d'envoi et sessions en mémoire** (perdus au redémarrage).
- Contraintes : argent en entiers de FCFA ; aucune écriture sans confirmation ; corrections = nouvelle ligne ; effacement à la demande (FR-019) ; équipe sans exploitant dédié ; poste de développement limité en mémoire ; coût variable à signaler (NFR-013).
- Besoin exprimé : « garantir la qualité des données et la cohérence des entités ».

## Décision

| Sujet | Choix | Raison |
|---|---|---|
| Moteur en développement et en démonstration | **SQLite**, un fichier dans un dossier de la machine (`src/data/`, ignoré par Git), monté dans le conteneur | Aucune mémoire ni service en plus ; fichier visible, copiable, effaçable |
| Moteur au pilote | **PostgreSQL géré par l'hébergeur** (7,20 €/mois, déjà compté dans l'ADR-005), **jamais sur le poste de développement** | Droits séparés, accès concurrents, sauvegardes du fournisseur |
| Accès au code | **GORM** avec le pilote SQLite **sans CGO** (glebarez/sqlite), puis le pilote PostgreSQL | Un seul code d'accès ; bibliothèque la plus répandue et la mieux documentée pour une équipe sans développeur dédié |
| Frontière | Le moteur de conversation ne connaît que les ports (`Ledger` et ses voisins), jamais GORM | Changer de base = changer d'adaptateur (pattern Repository, Adapter) |
| Migrations | **Versionnées dans le dépôt** (goose), jamais `AutoMigrate` de GORM ; un dossier commun et, si besoin, un dossier par moteur pour les déclencheurs | `AutoMigrate` n'est pas fait pour la production ; aucune modification manuelle du schéma |
| Tâches planifiées | Planificateur interne derrière un port (D5) | Pas de dépendance sans besoin prouvé |
| Données existantes | **Pas de reprise des fichiers JSONL** : données de démonstration fictives | Moins de travail, aucun risque de donnée réelle migrée par erreur |

Licences et versions des bibliothèques (GORM, pilotes, goose) à **vérifier à l'installation** (règle projet : licence permissive, entretenue, version figée, audit propre).

### Garanties exigées
Chaque garantie dit **où elle est imposée** : par la base dans les deux moteurs, ou seulement par PostgreSQL au pilote.

| # | Garantie | SQLite (démo) | PostgreSQL (pilote) |
|---|---|---|---|
| 1 | **Montants en entiers** : colonnes entières, contrainte `>= 0`, aucun décimal pour l'argent | base | base |
| 2 | **Valeurs fermées** : nature, état de règlement, type de profil | `CHECK` | énumération ou `CHECK` |
| 3 | **Clés étrangères partout** : écriture → commerçante, règlement → écriture, rattachement → coach et commerçante | base, avec `PRAGMA foreign_keys = ON` à chaque connexion | base |
| 4 | **Doublons impossibles** : identifiant du message d'origine unique par commerçante | `UNIQUE` | `UNIQUE` |
| 5 | **Règlement ≤ reste dû**, vérifié **dans la transaction** | transaction qui ouvre l'écriture (un seul écrivain à la fois) | verrou de la ligne de l'opération |
| 6 | **Ajout seul** : un déclencheur refuse `UPDATE` et `DELETE` sur journal, règlements et audit | déclencheur (**contournable** par quiconque ouvre le fichier) | déclencheur **et** rôle de l'application limité à `INSERT` et `SELECT` |
| 7 | **Effacement (FR-019)** par une procédure unique qui supprime écritures, règlements, noms de clients, profil, rattachements et empreinte du code, avec trace d'audit **sans donnée personnelle** | méthode unique du port, la seule à pouvoir supprimer | procédure détenue par un **rôle distinct** |
| 8 | **Transactions** : une écriture et ses effets réussissent ou échouent ensemble | oui | oui |
| 9 | **Confidentialité** : aucune donnée personnelle dans les journaux techniques ; chiffrement en transit et au repos (NFR-005) ; code d'accès jamais en clair | **le fichier SQLite n'est pas chiffré : données fictives seulement** | chiffrement du fournisseur |

**Limite à retenir :** la démonstration sur SQLite **ne remplace pas** les garanties 6, 7 et 9. Elle ne doit **jamais** contenir de vraies données de commerçantes. C'est une condition d'usage, à répéter dans le guide de démonstration.

### Règles d'écriture avec GORM
- Le port **n'expose aucune méthode de modification** ni de suppression, hormis l'effacement du point 7. Aucun `Save` ni `Update` sur les tables d'ajout seul.
- Les montants sont des `int64`, jamais des flottants.
- Une seule connexion en écriture pour SQLite (mode WAL, délai d'attente défini) : l'API, le planificateur et le back-office vivent dans le **même processus**, donc un seul écrivain.
- Les requêtes de calcul du bilan restent dans le code Go (`reporting`), pas dans des fonctions SQL cachées.

### Tests
- **Tests de contrat** écrits une fois contre le port `Ledger` (et ses voisins) et exécutés sur **chaque adaptateur** : mémoire, fichier actuel, SQLite, puis PostgreSQL. Un écart de comportement entre deux bases apparaît alors tout de suite.
- Un test dédié par garantie du tableau ci-dessus, avec le moteur où elle s'applique.

### Modèle logique (identifiants en anglais, détail au premier lot)

| Table | Contenu essentiel | Contraintes clés |
|---|---|---|
| `merchants` | référence pseudonyme interne, date de création | aucun nom ni numéro en clair dans les vues du coach |
| `profiles` | heure du bilan, bilan du soir actif, empreinte du code, blocage jusqu'à, compteur d'échecs | 1 par commerçante |
| `consents` | commerçante, version du texte, date, message d'origine, retrait éventuel | ajout seul ; le consentement actif se déduit du dernier ; **il survit au redémarrage** |
| `entries` | commerçante, nature, montant, libellé, **date de l'opération**, date d'enregistrement, **estimée**, **état de règlement** (payé, à encaisser, à payer), tiers (facultatif), message d'origine, remplace, annulation, auteur | `amount >= 0` ; unique (commerçante, message d'origine) ; ajout seul |
| `settlements` | écriture réglée, montant, date de l'opération, date d'enregistrement, message d'origine, annulation | clé étrangère vers `entries` ; somme des règlements actifs ≤ montant de l'écriture ; ajout seul |
| `coaches`, `assignments` | coach, commerçante, **accord au suivi**, date, retrait | unique (coach, commerçante) actif ; un retrait coupe l'accès |
| `access_log` | coach, commerçante, date de la lecture, sans contenu | ajout seul (D6, garde-fou 3) |
| `daily_digests` | commerçante, jour, **état** (réservé, envoyé, échoué), nombre d'essais | **clé unique (commerçante, jour)** : le marqueur est réservé **avant** l'envoi (jamais deux envois), puis passé à « envoyé » ; un échec permet un nombre limité de reprises (D5) |
| `reviews`, `admin_events`, `provider_choices` | file de revue (texte seul), audit du back-office, choix de fournisseurs | reprises des fichiers actuels ; audit en ajout seul |

Types portables entre les deux moteurs : entiers 64 bits, texte avec `CHECK` pour les valeurs fermées, dates en UTC.

**Calcul du gain** : écritures payées à leur date d'opération, plus règlements à leur date d'opération (D1) ; estimations comptées et dites « environ » (D3).

## Identité et compte (ajout du 2026-12-18)
Demande : les fonctions doivent marcher **sans compte** ; un compte (numéro + mot de passe) vient ensuite ; l'interface garde un **cache** de données précises plutôt que de rappeler l'API à chaque fois ; perdre ses données sans compte est la responsabilité de l'utilisatrice.

### Constat qui oriente le schéma
- Aujourd'hui l'**identifiant de commerçante est une chaîne libre envoyée par le client** : quiconque devine « probe-1 » lit son journal (faille S1 de la revue du 10/12, non corrigée). Sans compte, il faut donc un identifiant **non devinable**.
- Le moteur, le bilan du soir (D5), le coach (D6) et la revue humaine lisent le journal **côté serveur**. Ils ne peuvent pas fonctionner si les données ne sont que dans le navigateur. WhatsApp, le vrai canal, n'a pas de navigateur.

### Décision proposée : le « compte anonyme »
| Sujet | Choix |
|---|---|
| Sans compte | Le serveur crée une commerçante avec un **identifiant aléatoire de 128 bits** (`merchants.id`), remis au navigateur à la première visite. Les données sont **dans la base**, comme pour tout le monde |
| Perte | Si le navigateur est vidé, l'accès est perdu : l'utilisatrice l'assume, sans que personne d'autre puisse lire ses données. Un message le lui dit clairement |
| Créer un compte plus tard | Une table `accounts` rattache le numéro et le mot de passe à la commerçante **déjà existante** : ses données ne bougent pas, elle les retrouve depuis un autre téléphone |
| Numéro de téléphone | Donnée personnelle : **chiffré au repos** (il faut le relire pour écrire sur WhatsApp) et accompagné d'une **empreinte à clé secrète (HMAC)** pour la recherche. Jamais dans les journaux techniques |
| Mot de passe | Empreinte lente (bcrypt, déjà utilisé pour le back-office, ou argon2id), jamais en clair ; **limitation des essais** par numéro et par adresse ; message d'erreur identique que le numéro existe ou non |
| Cache de l'interface | **TanStack Query**, déjà installé : cache par type de donnée (profil, écritures récentes, résultat du jour) avec une durée de validité ; invalidé après chaque écriture. Pas de Redux (décision du 18/12) |
| Conservation dans le navigateur | Le cache peut être gardé sur l'appareil pour un démarrage rapide, mais c'est une **copie jetable** : la vérité reste dans la base. Sur un téléphone partagé, un compte demande une déconnexion qui vide ce cache |

### Ce qui n'est pas retenu, et pourquoi
- **Données seulement dans le navigateur** (option choisie en premier le 18/12) : écartée, car elle casse WhatsApp, le bilan du soir, le coach et la revue humaine, et obligerait le serveur à faire confiance à un journal envoyé par le client : les chiffres seraient falsifiables, alors qu'ils doivent un jour appuyer un dossier de financement.
- **Compte obligatoire dès maintenant** : écarté pour le MVP (saisie au clavier, numéros de téléphone à protéger). À décider par le Lead.

### Tables ajoutées au modèle
| Table | Contenu essentiel | Contraintes clés |
|---|---|---|
| `accounts` | commerçante, numéro chiffré, empreinte du numéro, empreinte du mot de passe, date | unique (empreinte du numéro) ; 1 compte par commerçante |
| `login_attempts` | empreinte du numéro, adresse, date | ajout seul ; sert à limiter les essais |

## Points de vigilance
- **Le code d'accès à 4 chiffres n'a que 10 000 valeurs.** Une empreinte salée seule se casse en quelques secondes si la base fuit. La protection vient du **blocage en ligne** et d'un **secret serveur** (poivre, hors base) mélangé à l'empreinte. À écrire dans la spec technique de FR-035.
- **Lecture du journal par le coach (D6)** : une vue limitée aux commerçantes rattachées avec accord actif, plus une ligne de `access_log` à chaque lecture. Noms de clients masqués par défaut. Si le juridique impose plus, chiffrer ces colonnes au niveau de l'application.
- **Sauvegardes** : celles du fournisseur ne suffisent pas ; **un test de restauration est exigé avant le pilote**. Un effacement (FR-019) doit aussi sortir des sauvegardes dans un délai défini (à fixer avec le juridique).
- **Transfert hors Côte d'Ivoire** : voir les conditions de l'ADR-005 (autorisation ARTCI).
- **À vérifier par un essai isolé avant de tout migrer** (non établi à ce jour, d'après la documentation consultée le 2026-12-18) : le comportement de GORM avec les déclencheurs d'ajout seul, le verrouillage pour « règlement ≤ reste dû » sur les deux moteurs, et la stabilité du pilote SQLite sans CGO. L'essai porte sur un seul type d'écriture et sur les deux moteurs.

## Coût
- Développement et démonstration : aucun (fichier local, aucune mémoire en plus).
- Pilote : PostgreSQL managé d'entrée, **7,20 € par mois**, **déjà compté** dans l'estimation de l'ADR-005. Le palier 100 et 1 000 commerçantes reste non chiffré chez le fournisseur.

## Options écartées

| Option | Raison |
|---|---|
| Fichiers JSONL conservés | Pas de clés étrangères ni de transactions ; règlement ≤ reste impossible à garantir en cas d'accès concurrent |
| PostgreSQL en local dès maintenant (version du 11/12) | Un service de plus en mémoire sur un poste déjà chargé (Docker, Whisper, Ollama) ; il reste retenu pour le pilote |
| SQLite seul jusqu'au pilote, sans migrer | Garanties 6, 7 et 9 absentes ; fichier perdu sur un disque non durable ; non retenu pour de vraies données |
| sqlc (SQL écrit à la main) | Contrôle total mais second jeu de requêtes à réécrire pour PostgreSQL ; non retenu car l'ORM couvre les deux moteurs |
| ent, Bun | Alternatives sérieuses ; GORM préféré pour sa prise en main et sa documentation. Réexamen possible si l'essai isolé échoue |
| Base documentaire (NoSQL) | Les liens (règlement → vente, coach → commerçante) et les agrégats du bilan sont relationnels ; l'intégrité serait à recoder dans l'application |
| Plusieurs bases (une par domaine) | Cohérence entre domaines plus difficile, plus de choses à exploiter pour une équipe sans exploitant |

## Conséquences
**Positives :** aucune mémoire de plus en local ; consentement, profils et marqueurs d'envoi qui survivent au redémarrage ; fichier visible pour les tests ; passage à PostgreSQL par changement d'adaptateur et de configuration ; tests de contrat qui protègent le passage.
**Négatives :** GORM cache une partie du SQL (relecture plus difficile que du SQL à la main) ; garanties 6, 7 et 9 seulement partielles en démonstration ; migrations propres à chaque moteur pour les déclencheurs ; la couche `entries` actuelle est à réécrire derrière la même interface (`Ledger`).
**Impact sur le code :** `entries`, `review`, `admin` (audit), `profile` et `digest` passent à la base ; nouveaux paquets prévus dans [architecture.md](architecture.md) §8.

## Étapes (à faire après le plan de compréhension, ADR-007)
| # | Ce que vous obtenez | Comment vous le vérifiez |
|---|---|---|
| 1 | **Les données dans un dossier visible** : `src/data/` | Vous ouvrez le dossier et voyez le fichier de la base |
| 2 | **Un essai isolé** sur un seul type d'écriture, sur SQLite puis sur PostgreSQL hébergé ou de test | Un court rapport : ce qui marche, ce qui ne marche pas (déclencheurs, verrouillage, pilote) |
| 3 | **Les tests de contrat du port** `Ledger` | La liste des comportements garantis, lisible |
| 4 | **Journal et règlements dans SQLite** | Vous écrivez une vente, vous redémarrez l'API, elle est toujours là |
| 5 | **Consentement, profil et marqueurs d'envoi dans SQLite** | Vous redémarrez : plus besoin de redire « oui, je suis d'accord » |
| 6 | **Revue humaine et audit dans SQLite** | Les vocaux à vérifier et le journal d'audit survivent au redémarrage |
| 7 | **PostgreSQL au pilote** | Le même jeu de tests de contrat passe sur PostgreSQL |

### Avancement au 2026-12-18
- **Fait, essayé à la main sur la pile réelle** : étapes 1, 3, 4 et 5. Données dans `src/data/maman.db` ; journal, règlements, consentement, profil et marqueurs d'envoi dans SQLite via GORM ; identifiant aléatoire délivré par `POST /api/merchants` et exigé ensuite (404 sinon). Une vente et le consentement survivent à un redémarrage de l'API.
- **Écrits mais jamais exécutés** (décision de ne pas lancer les tests tant que le lot n'est pas à niveau) : tests de contrat du port, tests SQLite, tests des identifiants, du consentement, des profils et des marqueurs, tests du front. Ils compilent (`go vet`, `tsc`).
- **Comptes (FR-037, FR-038), fait et essayé à la main le 18/12** : `POST /api/accounts` et `/api/accounts/login`, écran « Mon compte » dans l'interface, écran « Comptes » du back-office (liste masquée, blocage journalisé), graine facultative `src/seed/` (API publique seulement). Numéro chiffré (AES-GCM) + empreinte HMAC, mot de passe poivré puis bcrypt (coût 12), secret `ACCOUNT_SECRET` hors dépôt (sans lui, comptes désactivés), 5 échecs en 15 minutes bloquent le numéro, 10 créations en 15 minutes par adresse. Vérifié : ni numéro ni mot de passe lisibles dans `maman.db`.
- **Limites des comptes à connaître** : (1) l'identifiant reste la clé d'accès aux données ; le compte sert à le **retrouver** depuis un autre appareil, il ne protège pas mieux un identifiant déjà connu de quelqu'un. Des sessions seraient un lot à part. (2) La création dit « numéro déjà utilisé » : on peut donc tester si un numéro a un compte (freiné par la limite par adresse). (3) Pas de mot de passe oublié : seul le blocage existe. (4) Derrière un proxy HTTPS, l'adresse vue doit être la vraie (réglage de confiance de Gin) sinon la limite par adresse vise le proxy. (5) Mot de passe de 8 caractères minimum, choix à valider pour un public peu lettré.
- **Pas encore fait** : étape 2 sur PostgreSQL (le contrat n'a passé que sur mémoire, fichier et SQLite, en théorie) ; étape 6 (revue humaine et audit encore en fichiers) ; étape 7 (PostgreSQL au pilote) ; table `accounts` et écrans de compte (hors MVP, à valider par le Lead).

## Validation
Lead : ___ le ___ · Référent comptable (règles de calcul, D1, D3, D7) : ___ le ___ · Juridique (D6, effacement, sauvegardes) : ___ le ___
