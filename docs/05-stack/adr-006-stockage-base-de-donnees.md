# ADR-006 — Stockage : base de données relationnelle et garanties d'intégrité

Statut : **proposé, à valider par le Lead** · Date : 2026-12-11
Précise et, sur le stockage, **révise** [ADR-005](adr-005-stack-demonstrateur.md) (qui prévoyait SQLite en démo, PostgreSQL au pilote). L'hébergement reste traité par l'ADR-005.

## Contexte
- Le brainstorm du 11/12 ([revue-existant-v0.3.md](../01-cadrage/revue-existant-v0.3.md)) a décidé D1 à D8. Plusieurs ajoutent des **données liées** que les fichiers JSONL actuels ne garantissent pas : crédits et règlements (D1), date de l'opération et estimations (D2, D3), profil de commerçante conservé (D4), bilan du soir envoyé une seule fois (D5), rattachement des coachs (D6), code d'accès et blocage qui survivent à un redémarrage (D8).
- Aujourd'hui : journal, file de revue, journal d'audit en fichiers JSONL en ajout seul, choix du back-office dans `settings.json`, **consentement et sessions en mémoire** (perdus au redémarrage).
- Contraintes : argent en entiers de FCFA ; aucune écriture sans confirmation ; corrections = nouvelle ligne ; effacement à la demande (FR-019) ; équipe sans exploitant dédié ; coût variable à signaler (NFR-013).
- Besoin exprimé : « garantir la qualité des données et la cohérence des entités ».

## Décision
**PostgreSQL, dès le développement local et jusqu'au pilote.** SQLite n'est pas retenu, même pour la démonstration.

| Sujet | Choix | Raison |
|---|---|---|
| Moteur | PostgreSQL (service du `compose.yaml` en local, base managée au pilote) | Intégrité entre entités, accès concurrents (API, planificateur, back-office), droits fins |
| Un seul moteur partout | Tests et développement sur PostgreSQL | Éviter un second jeu de requêtes à réécrire au pilote (écart déjà noté par l'ADR-005) |
| Accès au code | sqlc (déjà prévu), pilote de base de type pgx | SQL relu et typé, pas de requête assemblée à la main |
| Évolution du schéma | **Migrations versionnées** dans le dépôt, outil éprouvé (goose ou golang-migrate, à choisir au premier lot) | Aucune modification manuelle du schéma |
| Tâches planifiées | Planificateur interne derrière un port (D5) ; River reste une option du pilote, non retenue ici | Pas de dépendance sans besoin prouvé |
| Données existantes | **Pas de reprise des fichiers JSONL** : ce sont des données de démonstration fictives | Moins de travail, aucun risque de donnée réelle migrée par erreur |

### Garanties exigées (non négociables)
1. **Montants en entiers** : colonnes entières (`bigint`) avec contrainte `>= 0`. Aucun type décimal pour l'argent.
2. **Valeurs fermées** : nature, état de règlement et type de profil en énumérations ou contraintes `CHECK`.
3. **Clés étrangères partout** : écriture → commerçante, règlement → écriture, rattachement → coach et commerçante.
4. **Doublons impossibles** : identifiant du message d'origine unique par commerçante (contre les doublons de canal).
5. **Règlement ≤ reste dû** : vérifié **dans la transaction**, sur la ligne de l'opération verrouillée, jamais seulement dans l'application.
6. **Ajout seul imposé par la base** : le rôle de l'application n'a que `INSERT` et `SELECT` sur le journal, les règlements et le journal d'audit ; un déclencheur refuse `UPDATE` et `DELETE`. Une correction est toujours une nouvelle ligne.
7. **Effacement (FR-019)** : seule exception, par **une procédure unique** détenue par un rôle distinct, qui supprime écritures, règlements, noms de clients, profil, rattachements et empreinte du code, et laisse une trace d'audit **sans donnée personnelle**.
8. **Transactions** : une écriture et ses effets (règlement et marqueurs) réussissent ou échouent ensemble.
9. **Confidentialité** : aucune donnée personnelle dans les journaux techniques ; chiffrement en transit et au repos (NFR-005) ; le code d'accès jamais en clair.

### Modèle logique (identifiants en anglais, détail au premier lot)

| Table | Contenu essentiel | Contraintes clés |
|---|---|---|
| `merchants` | référence pseudonyme interne, date de création | aucun nom ni numéro en clair dans les vues du coach |
| `profiles` | heure du bilan, bilan du soir actif, empreinte du code, blocage jusqu'à, compteur d'échecs | 1 par commerçante |
| `consents` | commerçante, version du texte, date, message d'origine, retrait éventuel | ajout seul ; le consentement actif se déduit du dernier |
| `entries` | commerçante, nature, montant, libellé, **date de l'opération**, date d'enregistrement, **estimée**, **état de règlement** (payé, à encaisser, à payer), tiers (facultatif), message d'origine, remplace, annulation, auteur | `amount >= 0` ; unique (commerçante, message d'origine) ; ajout seul |
| `settlements` | écriture réglée, montant, date de l'opération, date d'enregistrement, message d'origine, annulation | clé étrangère vers `entries` ; somme des règlements actifs ≤ montant de l'écriture ; ajout seul |
| `coaches`, `assignments` | coach, commerçante, **accord au suivi**, date, retrait | unique (coach, commerçante) actif ; un retrait coupe l'accès |
| `access_log` | coach, commerçante, date de la lecture, sans contenu | ajout seul (D6, garde-fou 3) |
| `daily_digests` | commerçante, jour, **état** (réservé, envoyé, échoué), nombre d'essais | **clé unique (commerçante, jour)** : le marqueur est réservé **avant** l'envoi (jamais deux envois), puis passé à « envoyé » ; un échec permet un nombre limité de reprises (D5) |
| `reviews`, `admin_events`, `provider_choices` | file de revue (texte seul), audit du back-office, choix de fournisseurs | reprises des fichiers actuels ; audit en ajout seul |

**Calcul du gain** : écritures payées à leur date d'opération, plus règlements à leur date d'opération (D1) ; estimations comptées et dites « environ » (D3). Le calcul reste dans le code Go (`reporting`), pas dans des fonctions SQL cachées.

## Points de vigilance
- **Le code d'accès à 4 chiffres n'a que 10 000 valeurs.** Une empreinte salée seule se casse en quelques secondes si la base fuit. La protection vient du **blocage en ligne** et d'un **secret serveur** (poivre, hors base) mélangé à l'empreinte. À écrire dans la spec technique de FR-035.
- **Lecture du journal par le coach (D6)** : une vue limitée aux commerçantes rattachées avec accord actif, plus une ligne de `access_log` à chaque lecture. Noms de clients masqués par défaut. Si le juridique impose plus, chiffrer ces colonnes au niveau de l'application.
- **Sauvegardes** : celles du fournisseur ne suffisent pas ; **un test de restauration est exigé avant le pilote**. Un effacement (FR-019) doit aussi sortir des sauvegardes dans un délai défini (à fixer avec le juridique).
- **Transfert hors Côte d'Ivoire** : voir les conditions de l'ADR-005 (autorisation ARTCI).

## Coût
- Local : aucun (conteneur).
- Pilote : PostgreSQL managé d'entrée, **7,20 € par mois**, **déjà compté** dans l'estimation de l'ADR-005. Le palier 100 et 1 000 commerçantes reste non chiffré chez le fournisseur. Rien d'autre à ajouter pour ce choix.

## Options écartées

| Option | Raison |
|---|---|
| Fichiers JSONL conservés | Pas de clés étrangères ni de transactions ; règlement ≤ reste impossible à garantir en cas d'accès concurrent |
| SQLite | Un seul écrivain à la fois (API + planificateur + back-office) ; fichier perdu sur un disque non durable ; typage souple ; second jeu de requêtes à réécrire pour le pilote |
| Base documentaire (NoSQL) | Les liens (règlement → vente, coach → commerçante) et les agrégats du bilan sont relationnels ; l'intégrité serait à recoder dans l'application |
| Plusieurs bases (une par domaine) | Cohérence entre domaines plus difficile, plus de choses à exploiter pour une équipe sans exploitant |

## Conséquences
**Positives :** cohérence garantie par la base et non par le seul code, ajout seul **imposé** et non seulement voulu, un moteur unique de la machine locale au pilote, effacement maîtrisé.
**Négatives :** un service de plus à lancer en local (Docker déjà utilisé) ; les migrations et le rôle d'effacement demandent de la rigueur ; la couche `entries` actuelle est à réécrire derrière la même interface (`Ledger`).
**Impact sur le code :** `entries`, `review`, `admin` (audit) passent à la base ; nouveaux paquets prévus dans [architecture.md](architecture.md) §8.

## Validation
Lead : ___ le ___ · Référent comptable (règles de calcul, D1, D3, D7) : ___ le ___ · Juridique (D6, effacement, sauvegardes) : ___ le ___
