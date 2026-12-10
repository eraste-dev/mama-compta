# Règles du projet (gestion de projet technique et conventions)

Version 0.1 — à valider par le Lead. Ces règles s'appliquent à tous, y compris aux outils d'IA qui écrivent du code. Elles sont volontairement **peu nombreuses et vérifiables**, car l'équipe n'est pas développeuse.

## 1. Principes
1. **Spec d'abord.** Pas de code sans exigence `FR-xxx` / `NFR-xxx` et scénarios d'acceptation (`docs/03-specs`).
2. **Test avant code** pour tout ce qui est déterministe (montants, calculs, confirmation). Pour le vocal, on mesure sur un échantillon.
3. **Petit et fréquent.** Tâches d'1 à 2 jours maximum, fusion le jour même si possible.
4. **Rien de secret ni de réel dans le dépôt.** Ni clé, ni mot de passe, ni audio, ni nom ou numéro d'une vraie commerçante.
5. **Un humain relit ce que l'IA écrit.** Code généré = code non fiable tant qu'il n'est pas lu, testé et compris par une seconde personne.
6. **Simple d'abord.** Une brique managée vaut mieux que du code maison.
7. **Tout est tracé.** Décision → ADR ; changement → commit ; exigence → traçabilité.

## 2. Rôles techniques

| Rôle | Responsabilité | Suppléant |
|---|---|---|
| Lead | Priorités, arbitrages, validation de fin de sprint | à nommer |
| « Technique » | Assemble et configure la plateforme, fusionne le code | à nommer |
| Relecteur | Relit chaque modification (≠ auteur) | Métier |
| Référent données | Consentement, registre, suppression, accès | Juridique |
| Référent qualité | Specs, jeu d'évaluation, recette | Métier |

Règle : **l'auteur ne valide jamais seul son propre changement.** Avec une équipe réduite, la relecture peut être faite par un comptable sur la spec et le comportement, par le Technique sur le code.

## 3. Gestion du travail
- **Outil de suivi** : un kanban unique (colonnes : Backlog → Prêt → En cours → Recette → Fait).
- **Une carte = une exigence ou un sous-ensemble**, avec lien vers la spec, critères d'acceptation, responsable, estimation (S = ½ j, M = 1 j, L = 2 j ; au-delà : découper).
- **Prêt** = Definition of Ready (`04-qualite/strategie-tests-tdd.md` §7). **Fait** = Definition of Done (§8).
- **Limite de travail en cours** : 2 cartes par personne maximum.
- **Sprint d'1 semaine** pendant la construction : lundi planification (30 min), vendredi démo + rétro (45 min). Point quotidien asynchrone par message (3 lignes : fait, prévu, bloqué).
- **Changement de périmètre** : demande écrite → impact sur délai/risque → décision du Lead, consignée. Aucune « petite » fonctionnalité ajoutée sans carte.

## 4. Git et revue de code
- **Dépôt privé unique.** `git init` dès le premier jour ; branche protégée `main`.
- **Branches courtes** : `feat/FR-006-confirmation`, `fix/FR-005-montants`, `docs/…`, `chore/…`. Durée de vie ≤ 2 jours.
- **Pas de commit direct sur `main`** : passage par pull request (PR).
- **Commits** : format `type: description` (types : `feat`, `fix`, `refactor`, `docs`, `test`, `chore`, `perf`, `ci`). Une idée par commit. Référence l'exigence : `feat: relecture vocale du montant (FR-006)`. **Aucune ligne `Co-Authored-By`** ni autre attribution à un outil d'IA.
- **PR** : petite (≤ 300 lignes modifiées), titre clair, lien vers l'exigence et la carte, liste de contrôle remplie (§5), au moins 1 relecteur.
- **Fusion** : par « squash » après validation, tests verts.
- **Jamais** de `--force` sur `main`. **Jamais** de fichier `.env`, clé, audio ou export de données committé.
- **Versionnage** : `v0.x.y` pendant le MVP ; une étiquette (tag) par version livrée.

## 5. Liste de contrôle d'une PR
- [ ] Exigence référencée, spec à jour
- [ ] Tests écrits avant le code, tous verts
- [ ] Aucune donnée personnelle réelle, aucun secret
- [ ] Gestion d'erreur explicite (pas d'échec silencieux)
- [ ] Message utilisateur compréhensible (vocal court, clair)
- [ ] Journal des décisions / documentation mis à jour si nécessaire
- [ ] Revue faite par une autre personne

## 6. Conventions de code et qualité (code généré à 100 % par IA)

> Le code est écrit par l'IA, relu et accepté par des humains exigeants. L'IA produit vite et beaucoup : le risque principal est la **dérive** (gros fichiers, duplication, abstractions inutiles). Les seuils ci-dessous sont donc **plus stricts que les valeurs par défaut courantes des outils** et sont **contrôlés automatiquement** dans l'intégration continue.

### 6.0 Règles générales
- **Langue** : identifiants de code en **anglais** (`confirmEntry`, `amountFcfa`) ; commentaires courts en français ; documents, specs et messages produits en français.
- **Nommage** : `camelCase` (variables, fonctions), `PascalCase` (types), `UPPER_SNAKE_CASE` (constantes) ; booléens `is/has/can/should`.
- **Taille et complexité** : voir les seuils chiffrés en 6.1.
- **Immutabilité** : on crée de nouvelles valeurs, on ne modifie pas les existantes (notamment les écritures comptables : on corrige par une écriture de correction tracée).
- **Argent** : montants en **entiers de FCFA**, jamais en décimaux flottants. Devise unique : XOF.
- **Pas de nombres magiques** : seuils (confiance, durée de rétention, plafond d'alerte) en configuration nommée.
- **Erreurs** : jamais silencieuses ; journalisées sans donnée personnelle ; message vocal de secours à l'utilisatrice (« Je n'ai pas bien compris, pouvez-vous répéter ? »).
- **Validation** : toute entrée externe (vocal, API, webhook) est validée avant traitement ; webhooks authentifiés (signature).
- **Dépendances** : préférer une bibliothèque éprouvée à du code maison, sans en empiler d'inutiles ; versions figées, ajout justifié dans la PR. Interface : voir [recommandations-interface.md](recommandations-interface.md).

### 6.0 bis Rythme et priorités (2026-12-10)
- **Avancer par lots cohérents** de plusieurs étapes, pas par micro-pas. Chaque lot est livré complet : code, tests, docstrings et documents Markdown à jour.
- **La qualité du code, les tests et la documentation passent avant la quantité de fonctionnalités.**
- Un lot se découpe en commits d'une idée chacun, pour rester relisible.

### 6.0 ter Adaptation à Go (2026-12-10, voir ADR-005)
Le frontend React suit les règles ci-dessous telles quelles. Côté Go, elles se lisent ainsi :

| Règle | En Go |
|---|---|
| Constantes en `UPPER_SNAKE_CASE` | `PascalCase` (exporté) ou `camelCase` |
| Docstrings TSDoc/JSDoc | Commentaires GoDoc sur tout élément, avec `FR-xxx` |
| Types dans `types/` | `types.go` ou `ports.go` par fonctionnalité, jamais cachés dans une implémentation |
| Aucun type « any » | Ni `any` ni `interface{}` dans le domaine |
| Seuils des classes | Appliqués aux structs et à leurs méthodes |
| Linter et formateur | `gofmt` et golangci-lint, réglés sur les seuils de 6.1 |

Messages à l'utilisatrice : **vouvoiement** (directive du Lead).

### 6.1 Seuils de taille et de complexité

Lignes de code = hors lignes vides, commentaires et docstrings (les docstrings obligatoires ne doivent pas pousser à écrire moins de documentation).

| Mesure | Cible | Alerte (à justifier en PR) | **Bloquant (CI refuse)** |
|---|---|---|---|
| Fichier (lignes de code) | ≤ 150 | 250 | **> 400** |
| Fichier (total avec docstrings) | — | 400 | **> 600** |
| Fonction / méthode (lignes de code) | ≤ 15 | 30 | **> 50** |
| Classe (lignes de code) | ≤ 150 | 250 | **> 300** |
| Méthodes publiques par classe | ≤ 7 | 10 | **> 12** |
| Paramètres d'une fonction | ≤ 3 | 4 | **> 5** (sinon objet de paramètres) |
| Complexité cyclomatique (par fonction) | ≤ 5 | 8 | **> 10** |
| Complexité cognitive (par fonction) | ≤ 8 | 12 | **> 15** |
| Imbrication (if/boucles) | ≤ 2 | 3 | **> 4** |
| Dépendances directes (imports) par fichier | ≤ 8 | 12 | **> 15** |
| Longueur de ligne | ≤ 100 (formateur automatique) | | |
| Fichier de test | ≤ 300 lignes, une unité testée par fichier | | |
| Duplication (code nouveau) | ≤ 3 % | | > 5 % |
| Couverture (code déterministe nouveau) | ≥ 80 % | | < 80 % |

**Exceptions** : fichiers générés, données de test (fixtures) et catalogues de messages (listes plates), placés dans un dossier déclaré. Toute autre exception = une ligne de justification dans la PR, validée par le relecteur.

**Pourquoi ces chiffres.** Ils s'appuient sur des repères usuels : complexité cyclomatique ≤ 10 (seuil historique de McCabe), complexité cognitive ≈ 15 (seuil par défaut courant des outils d'analyse comme SonarQube), fichiers de l'ordre de 200 lignes en moyenne et rarement au-delà de 500 (observations rapportées dans *Clean Code*), imbrication ≤ 4. Les valeurs par défaut des linters (ESLint, Pylint, Checkstyle…) **varient beaucoup d'un outil à l'autre** et ne sont pas des standards ; je les ai citées de mémoire sans pouvoir les confirmer par une source, donc **à vérifier dans la configuration du linter une fois la stack choisie**. Nos seuils sont volontairement plus serrés parce que l'IA génère à coût quasi nul : la contrainte de taille évite la dérive, facilite la relecture et réduit le coût en jetons (voir §16).

**Application.** Linter et analyseur de complexité dans l'intégration continue : un seuil bloquant = PR refusée. L'IA doit **découper avant d'atteindre l'alerte**, pas après le refus.

### 6.2 Principes SOLID et architecture

| Principe | Application concrète dans ce projet |
|---|---|
| **S** — Responsabilité unique | Un fichier = une raison de changer. Parseur de montants ≠ machine de confirmation ≠ journal |
| **O** — Ouvert/fermé | Ajouter un fournisseur STT ou une langue = ajouter une implémentation, sans modifier le cœur |
| **L** — Substitution | Toute implémentation d'un fournisseur respecte le contrat de l'interface (testé par une suite de contrat commune) |
| **I** — Ségrégation des interfaces | Petites interfaces ciblées (`SpeechToText`, `TextToSpeech`, `EntryRepository`), pas d'interface « fourre-tout » |
| **D** — Inversion des dépendances | Le domaine ne dépend d'aucun fournisseur ni framework ; il dépend d'interfaces ; l'injection se fait à l'assemblage |

**Architecture.** Découpage par fonctionnalité, avec quatre couches : domaine (règles comptables pures) → application (cas d'usage) → infrastructure (WhatsApp, STT, TTS, LLM, base) → interfaces (webhooks, console). Une **architecture hexagonale (ports et adaptateurs)** est pertinente *aux frontières qui changent* (fournisseurs d'IA, WhatsApp, base), pas partout. **Décision d'architecture reportée à l'ADR de stack** (ADR-005) : on fixera alors le degré exact de formalisme.

### 6.3 Socle minimum de qualité : le compromis vitesse / qualité

L'objectif est de **produire**, pas de polir. Nous visons un socle sérieux, pas le niveau d'une grande plateforme. Cette grille sera **confirmée après le choix de la stack** (case à cocher en fin de tableau).

| Catégorie | Contenu |
|---|---|
| **Non négociable** | Seuils bloquants de 6.1 · tests avant code sur le déterministe · confirmation avant écriture · aucun secret/donnée réelle dans le dépôt · types stricts · docstrings (6.4) · relecture par un tiers · gestion d'erreur explicite · validation des entrées · idempotence des webhooks |
| **Souhaitable** (si le temps le permet) | Couverture des interfaces de la console, mesure de performance, refonte de modules « verts mais laids », exemples dans les docstrings |
| **Non exigé au MVP** | Haute disponibilité, microservices, tests de charge poussés, multi-pays, observabilité avancée, 100 % de couverture, architecture hexagonale généralisée à tout le code |

- **Règle du temps** : un remaniement de plus de 2 h exige une carte et l'accord du Lead.
- **Dette technique** : on peut s'en créer, mais on la **note** dans un registre (carte « dette ») avec un coût estimé ; elle est revue à chaque fin de sprint.
- **Règle de trois** : on abstrait à la troisième répétition, pas avant (sauf frontières externes prévues en 6.2).
- [ ] Grille validée après l'ADR de stack (à cocher le ___ / ___ / ___)

### 6.4 Documentation du code : écrire « comme un humain »

- **Docstring obligatoire** sur chaque module, classe, fonction et méthode publique : *à quoi ça sert et pourquoi* (pas une paraphrase du nom), paramètres, valeur de retour, erreurs possibles, exigence couverte (`FR-xxx`), exemple si le comportement n'est pas évident. Format précis (JSDoc/TSDoc, docstrings Google…) fixé avec la stack.
- **En-tête de fichier** : 2 à 4 lignes sur le rôle du fichier et sa place dans le flux.
- **Commentaires inline** : expliquent le *pourquoi* d'un choix ou d'une règle métier, jamais le *quoi*. Aucun code commenté laissé. Aucun `TODO` sans numéro de carte.
- **Noms parlants**, sans abréviation obscure ; une fonction se lit comme une phrase (`confirmEntryWhenUserSaysYes`).
- **Types obligatoires** : mode strict, aucun type « any » ni paramètre non typé, types de retour explicites, types métier nommés (`AmountFcfa`, `EntryId`) plutôt que des primitives.
- **Messages et libellés** destinés à l'utilisatrice : jamais en dur dans le code, toujours dans le catalogue de messages (6.5).

### 6.5 Organisation du code et conventions de structure

- **Types, interfaces et contrats regroupés** dans un dossier dédié par fonctionnalité (`types/` ou `contracts/`). **Aucune interface partagée n'est définie à l'intérieur d'un fichier d'implémentation ou de composant.**
- **Frontend (console coach)** : séparation nette `components/` (affichage), `hooks/` ou `state/` (logique), `services/` (appels API), `types/`, `constants/`, `styles/`. Aucune logique métier dans les composants. Un composant = un fichier = une responsabilité.
- **Une seule source de vérité** pour la forme des données : un schéma (validation + type dérivé) utilisé pour les entrées externes et pour le typage.
- **Constantes et seuils** dans `constants/` ou la configuration ; **configuration** chargée et validée au démarrage ; **erreurs typées** dans `errors/` ; **catalogue de messages vocaux** unique (`messages/`), facile à relire et à traduire.
- **API publique par module** : un fichier d'entrée expose ce qui est utilisable de l'extérieur ; le reste est interne. Pas d'import « profond » dans le module d'un autre.
- **Structure par fonctionnalité** (`entries/`, `confirmation/`, `reporting/`), pas par type technique à la racine.
- **Un fichier par concept** ; exports nommés ; pas de fichier « utils » fourre-tout.
- **Fonctions pures** privilégiées pour le métier ; aucun état global modifiable ; dépendances injectées.
- **Dates en UTC / ISO 8601**, conversion à l'affichage uniquement.
- **Journalisation structurée** (niveaux, identifiant de corrélation, **sans donnée personnelle**).
- **Idempotence** : un message WhatsApp reçu deux fois ne crée qu'une écriture (clé d'idempotence).
- **Résilience aux fournisseurs** : délai maximal, nouvelle tentative limitée, message de secours si un service d'IA est indisponible.
- **Formatage et vérifications automatiques** : formateur au moment de l'enregistrement, crochet de pré-commit (formatage, secrets, seuils), pas de débat de style en revue.

### 6.6 Design patterns et mécanismes recommandés

Principe : **utiliser un pattern lorsqu'une variation ou un besoin réel existe**, le **nommer dans la docstring** (« Pattern : Strategy »), et refuser à la fois l'absence d'un pattern évident et l'abstraction gratuite.

| Besoin du projet | Pattern / mécanisme | Exigence |
|---|---|---|
| Plusieurs fournisseurs STT / TTS / LLM | **Strategy** + **Adapter** (ports et adaptateurs) | NFR-014 |
| Création du bon fournisseur selon la configuration | **Factory** | NFR-014 |
| Dialogue de confirmation (attente, oui, non, correction, expiration) | **State** / machine à états | FR-006/007/008 |
| Enregistrer, corriger, annuler une écriture | **Command** + journal en ajout seul (*append-only*) | FR-008, NFR-010 |
| Accès aux données isolé du métier | **Repository** | NFR-012 |
| Chaîne de traitement vocal (audio → texte → intention → montants) | **Pipeline** / **Chain of Responsibility** | FR-002 à 005 |
| Réessais, délais, journalisation autour d'un service externe | **Decorator** | NFR-002 |
| Panne répétée d'un fournisseur | **Circuit breaker** + repli | NFR-002 |
| Réactions à un événement (écriture confirmée → mise à jour KPI) | **Observer** / événements internes | FR-024 |
| Variantes de réponses vocales par langue/ton | **Template Method** / catalogue | FR-010 |
| Assemblage des dépendances | **Injection de dépendances** (point d'assemblage unique) | NFR-012 |
| Activer/désactiver une fonction en pilote | **Feature flag** | Pilotage |

### 6.7 Rappels d'exigence côté IA
Le code généré qui dépasse un seuil d'alerte, duplique une logique existante ou introduit une abstraction sans besoin est **renvoyé** avec la mention du seuil ou de la règle. Le relecteur n'a pas à « réparer » : il refuse et l'IA corrige.

### 6.8 Conventions complémentaires à évaluer
Sujets volontairement non tranchés, à décider avec la stack : format exact des docstrings, outils de lint/format, stratégie de journalisation, gestion des versions d'API, conventions de test (nommage, dossiers), conventions CSS/UI de la console.

## 7. Règles spécifiques à l'IA
1. **Interfaces interchangeables** pour STT, TTS et LLM : aucun appel direct à un fournisseur dispersé dans le code (NFR-014).
2. **Prompts et paramètres versionnés** dans le dépôt, comme du code ; tout changement passe l'évaluation (non-régression).
3. **Le LLM ne calcule jamais** un montant ni un résultat : il extrait des données ; le calcul est fait par du code testé.
4. **Pas de décision automatique de crédit ou de conseil engageant** (NFR-015).
5. **Confirmation avant écriture** : aucune écriture comptable sans validation de l'utilisatrice (FR-007).
6. **Données vers les fournisseurs d'IA** : minimales, sans identité si possible ; vérifier la politique de rétention et d'entraînement ; privilégier les options « zéro rétention » quand elles existent.
7. **Journal des modèles utilisés** (nom, version, date) pour reproduire un résultat.

## 8. Utilisation d'un assistant de code IA
- Toujours **lui donner la spec** (exigence + scénario), pas une demande vague.
- Demander **les tests d'abord**, les voir échouer, puis le code.
- **Relire le diff** ; refuser ce qu'on ne comprend pas ; interdire les changements hors périmètre.
- **Ne jamais coller** de clé, d'audio réel ou de données de commerçantes dans l'assistant.
- Le fichier [CLAUDE.md](../../CLAUDE.md) à la racine encode ces règles pour l'assistant.

## 9. Environnements
| Environnement | Usage | Données |
|---|---|---|
| Local / test / simulateur | Développement, tests automatisés, démo | Synthétiques réalistes (fictives mais fidèles au terrain, voir `jalons-integration.md` 5 ter) ; jamais de données de vraies personnes |
| Recette | Essais avec l'équipe et 5 commerçantes | Réelles minimales, consenties |
| Pilote (production) | 10-15 commerçantes | Réelles, protégées |

Séparation stricte : comptes, clés et numéros WhatsApp distincts par environnement. Aucune donnée de pilote copiée vers test.

## 10. Secrets, accès et sécurité
- Secrets dans un **gestionnaire de secrets** du fournisseur ou variables d'environnement, jamais dans le dépôt ; rotation si fuite suspectée.
- **Moindre privilège** : un compte par personne, authentification à deux facteurs partout, retrait des accès en fin de mission.
- Chiffrement en transit et au repos (activer, vérifier).
- Sauvegardes testées au moins une fois avant le pilote.
- Accès aux données réelles limité au Lead, au Technique, au référent données et aux coachs concernés.
- **Incident** : détecter → contenir (couper l'accès) → informer le Lead et le référent données sous 24 h → corriger → tirer la leçon. Si des données personnelles sont touchées, évaluer l'obligation d'informer l'ARTCI.

## 11. Données personnelles
- Registre des traitements tenu à jour (finalité, données, durée, accès).
- Consentement oral enregistré avant tout traitement (FR-018).
- Rétention : audio supprimé après transcription et vérification (durée à fixer, hypothèse 30 jours) ; corpus d'entraînement seulement avec consentement distinct.
- Suppression sur demande effective et vérifiable (FR-019).
- Aucun envoi de données à un nouveau fournisseur sans l'accord du référent données.

## 12. Documentation et décisions
- Tout est dans `docs/` et versionné. Un seul endroit par sujet, pas de doublons.
- **ADR** pour toute décision structurante (stack, hébergement, fournisseur, compromis). Une page, datée, signée.
- README de démarrage : comment lancer, tester, déployer, restaurer.
- Mise à jour de la traçabilité à chaque PR qui touche une exigence.

## 13. Livraison et déploiement
- **Intégration continue** : tests + scénarios + évaluation rapide + contrôle de secrets à chaque PR.
- **Déploiement** manuel contrôlé pendant le MVP, par le Technique, après feu vert du Lead ; **jamais le vendredi soir ni la veille d'une démo**.
- **Retour arrière** documenté et testé (version précédente redéployable en moins de 15 minutes).
- **Gel de la version** J-7 avant la démo finale ; seules les corrections critiques passent.
- **Notes de version** à chaque tag.

## 14. Pilotage et reporting
Indicateurs suivis chaque semaine : avancement vs jalons, cartes terminées, risques ouverts (> 8), bugs bloquants, coût engagé ; pendant le pilote : commerçantes actives, taux de compréhension, montants corrects, incidents.
Compte rendu d'une page au Comité RSE à chaque jalon.

## 15. Règles d'équipe
- Charge plafonnée par personne ; aucune demande hors temps encadré, aucune pression sur les pics de clôture.
- Décisions en public (canal d'équipe), pas en messages privés.
- Un blocage se signale en moins de 24 h.
- Chaque victoire (premier vocal compris, premier bilan) est célébrée.

## 16. Économie de contexte et mémoire du projet (mise en place progressive)

Objectif : **réduire les jetons consommés** et **ne pas repartir de zéro** à chaque session de codage. On commence par le gratuit et le simple ; on outille plus tard.

| Niveau | Mécanisme | Quand |
|---|---|---|
| **Dès maintenant** | Petits fichiers (6.1) : l'IA lit moins pour comprendre | Immédiat |
| | `CLAUDE.md` court (< 100 lignes), règles essentielles seulement | Immédiat |
| | **Fichier d'état de session** [ETAT-DU-PROJET.md](../ETAT-DU-PROJET.md) : mis à jour **à la fin de chaque session** (fait, décisions, prochaine étape, pièges) | Immédiat |
| | **Une session = une carte** ; on charge la spec de la carte, pas tout `docs/` | Immédiat |
| | Index des documents et ADR numérotés, résumés en tête | Immédiat |
| | Commits fréquents : l'historique sert de mémoire | Immédiat |
| **À brève échéance** | « Paquet de contexte » par exigence : spec + tests + fichiers concernés listés dans la carte | Dès le 1er sprint |
| | Réinitialiser/compacter le contexte entre deux sujets sans lien | Dès le 1er sprint |
| | Déléguer les recherches larges à des sous-agents pour garder la session principale légère | Dès le 1er sprint |
| **Plus tard, si utile** | Graphe de connaissances du dépôt (outil `graphify` déjà disponible) pour interroger plutôt que relire | Après le MVP |
| | Mémoire de projet persistante (décisions, préférences, erreurs récurrentes) | Après le MVP |
| | Scripts qui mesurent la consommation par session | Après le MVP |

**Règle de fin de session** (obligatoire) : mettre à jour `ETAT-DU-PROJET.md` en 10 lignes maximum avant de fermer.

## 17. Révision de ces règles
Revue à chaque fin de sprint dans la rétrospective ; tout changement passe par le Lead et est daté ici.

| Version | Date | Changement |
|---|---|---|
| 0.1 | 2026-11-14 | Création |
| 0.2 | 2026-11-14 | Seuils chiffrés de taille/complexité, SOLID, socle de qualité (compromis vitesse/qualité), docstrings et types, organisation du code, design patterns, économie de contexte |
