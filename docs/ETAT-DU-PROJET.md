# État du projet (à lire en début de session, à mettre à jour en fin de session)

> 10 lignes maximum par mise à jour. Le but : ne pas repartir de zéro et économiser du contexte.

## Instantané
- **Date :** 2026-12-11
- **Phase :** développement démarré (cœur métier) ; livraison le 15/12
- **Stack (10/12) :** ADR-005 révisé : Go (Gin) + React/Vite, Python si besoin IA, WhatsApp Cloud API, pilote sur Scalingo proposé ; à valider par le Lead. Détail dans l'ADR.
- **Dépôt Git :** `main` et `docs/langue-francais-simple` non poussés au distant (dernier état connu).

## Session du 18/12 (non committée)
- **Compréhension** : 5 phrases corrigées (règles), `owed` ajouté au modèle ; ADR-007 (modèle d'abord) et jeu de 61 phrases (`src/eval/comprehension/`, à relire dans `04-qualite/phrases-comprehension.md`) ; banc = étape 2, à faire.
- **Stockage** : ADR-006 révisé (SQLite + GORM, PostgreSQL au pilote). Implémenté : `internal/sqlstore`, `DATABASE_PATH=/data/maman.db`, dossier `src/data/`. Identifiant aléatoire sans compte (`POST /api/merchants`), cache TanStack Query. **Tests écrits, jamais lancés** (consigne) ; essai manuel OK.
- **Interface** : message de consentement reformulé avec gras (`*mot*`), boutons Oui/Non aux couleurs de l'app.
- **Comptes (FR-037/038)** : numéro + mot de passe facultatifs, « Mon compte » dans le menu, écran « Comptes » au back-office, graine fictive `just seed`. Essayé à la main, tests écrits non lancés.
- **ADR-007 étape 5 faite** : le modèle comprend d'abord, le code vérifie (57/61, 0 écriture à tort, mais 4,4 s au lieu de 1,6 s) ; `04-qualite/comprehension-modele-d-abord.md`. Tests écrits, non lancés.
- **ADR-007 étape 2** : `just compr-bench` mesure la compréhension (48/61, 2 écritures à tort) ; rapport dans `04-qualite/comprehension-point-de-depart.md`. Étapes 1 et 2 à valider par vous.
- **Conversations (FR-039, spec validée par vous)** : liste dans le menu, reprendre, renommer, épingler, supprimer ; texte gardé 90 jours, effacé par « effacez mes données », jamais lu par le back-office. Essayé sur l'API réelle ; tests écrits (Go et front), non lancés. Titre = première phrase (40 car.).
- **Question « en tout ou chacun ? »** : le modèle dit si le montant est un total ou un prix par unité (`price_basis`), le code recoupe et demande en cas de doute ; corpus 67 phrases, 62 comprises, 0 écriture à tort, 5,3 s.
- **Fournisseurs d'IA en base (FR-042/043, spec validée)** : fournisseurs, modèles (texte, vecteurs, voix) et liste ordonnée par action avec secours, réglés depuis le back-office ; clés jamais saisies (nom de variable seulement) ; chat et aide en local seulement. Go et front verts (81 tests front) ; reprise unique d'`ai.yaml` ; `SETTINGS_PATH` supprimé. Base d'aide : sonde de vecteurs à écrire.
- **Rapport, observations, export CSV (FR-040/041/022)** : « mon rapport du mois » à voix haute, carte dans l'écran Suivi (chiffres, marge par produit, ≤3 observations par règles fixes, bouton CSV « non audité »). Go et front verts (83 tests). Montants = opérations notées dans la période, crédits compris (≠ résultat de caisse). PDF à faire.
- **Conversation générale (ADR-008)** : quand le modèle lit « autre » et que les règles ne reconnaissent rien, le modèle de l'action `chat` (local) répond, sans limite de sujet ; il ne voit que la question, n'écrit rien. Réponse en ~7 s, sans mémoire des échanges précédents (à faire).
- **Historique + base d'aide locale (ADR-008)** : l'assistant reçoit les 8 derniers échanges de la conversation ; la base d'aide (`internal/knowledge`, 16 textes d'aide à relire, vecteurs, 2 textes au plus, seuil 0,5 à régler) est branchée mais **vide tant qu'aucun modèle de vecteurs n'est installé** (embeddinggemma 622 Mo proposé, en attente de votre accord). Testé avec un faux modèle.
- **Ensuite** : télécharger le modèle de vecteurs et régler le seuil, PDF.
- **À faire** : lancer les tests quand l'équipe le décide ; revue humaine et audit vers SQLite ; accord du Lead (comptes, ADR-006/007).

## Code au 11/12 (branche `feat/FR-005-coeur-metier`, 30 commits d'avance sur `origin/main`, arbre de travail propre ; dernier commit `002db2d`)
- **Committé :** cœur Go, parcours texte, API, interface, textes en JSON, bilan du mois (FR-012, sens du « reste » à valider), effacement (FR-019), compréhension par modèle (`src/config/ai.yaml`).
- **Voix committée, pas encore essayée au micro** (FR-001/002/010) : Whisper `small` local, `/api/transcriptions`, micro dans l'interface. `just check` vert, 16 tests front, chaîne vérifiée par l'API avec des vocaux de synthèse.
- **Jamais vérifié :** le micro dans un vrai navigateur, avec une vraie voix.
- **Revue du 10/12, corrections committées** (tests et lint verts) : « non » ferme « mille ou francs ? » ; vocal raté → bouton Réessayer ; réponse non dite signalée ; en-têtes de sécurité (CSP…) ; plafonds mémoire ; journal en fichier (`JOURNAL_PATH`, volume `journal`) ; ports `Ledger` et `Dialogue` ; texte en dégradé et dégradé du micro retirés.
- **Reste de la revue :** auth du canal avant WhatsApp (S1), consentement non conservé au redémarrage (sessions en mémoire), appel au modèle sous verrou (S5), fond à halos et halo du micro gardés (choix de maquette), `route.go` en `switch` de regex.
- **Back-office (FR-028, 030, 031), committé** : `/gestion-mc` (second point d'entrée Vite, style Docker), connexion identifiant + mot de passe bcrypt (`ADMIN_PASSWORD_HASH`, voir `src/.env.example`), test puis activation à chaud, journal d'audit. FR-029 (saisie de clé) reportée. Essayé dans Edge : connexion, liste, test, journal OK.
- **Après le test voix du 10/12, committé :** sans montant, on demande « Quel est le montant ? » ; présent reconnu (« je vends ») ; « ... » de Whisper = rien entendu. **Amorce Whisper essayée puis retirée** : elle fait inventer des phrases sur un silence (« Oui. »). **VAD Silero activé** (`--vad`, modèle vérifié par SHA-256 dans `stt-model`) : silence et bruit ne donnent plus rien, voix de synthèse (même bruitée) et « oui »/« non » toujours comprises ; à confirmer avec une vraie voix.
- **Anti-inventions (10/12) :** `--suppress-nst` + filtre Go (annotations `*…*`, « sous-titres… ») ; bandeau « pas de voix » corrigé (voix du navigateur préchargées). Modèles comparés : `small` gardé (`base` plus bruyant, `medium` 20 s/phrase). Erreurs notées dans `04-qualite/lecons-apprises.md`. Ouvert : hash admin du `.env` tronqué (API lancée sans back-office).
- **Revue humaine FR-016, committée (10/12)** : spec `03-specs/features/revue_humaine.feature` (committée). Code : `internal/review` (file JSONL en ajout seul, texte seul), doute de Whisper (`avg_logprob` moyen < -1,0, à calibrer sur de vraies voix) et double « répétez » → « Une personne va vérifier » ; écran « Vocaux à vérifier » dans le back-office (corriger/rejeter, tracé au nom du coach). Vérifié sur la pile réelle. **Pas encore fait :** purge à 30 jours, retour de la correction vers la commerçante. Variable `REVIEW_PATH`.
- Rien n'est poussé (30 commits locaux) : dépôt GitHub public au dernier contrôle, à passer en privé. Relecture par Pascal à faire.

- **Bibliothèques à la place du code maison (18/12, non committé, `bun run test` : 54 tests verts, build OK)** : back-office en MUI X DataGrid (tri, pagination, recherche, export CSV), adresses par écran (`react-router`, mode `#`), messages passagers `notistack`, confirmations `material-ui-confirm` (rejet d'un vocal confirmé), connexion `react-hook-form` + zod, dates `date-fns`, copie via `minimal-shared`. Application des commerçantes : adresses `#/suivi`, `#/tarifs`. **Micro remplacé (18/12)** par `react-media-recorder` derrière `useMicrophone` (tests avec un faux enregistreur : **jamais essayé avec une vraie voix**) ; points de vigilance : la bibliothèque étiquette tout « audio/wav » et ne coupe pas le micro à la fermeture (contournés dans `useMicrophone`), et son enregistreur de secours crée un worker `blob:` que la CSP refuse (erreur console sans effet sur Chrome/Edge). **Non fait, volontairement** : `useSidebar` (la bibliothèque fait clignoter le tiroir au chargement), graphiques (ajout de fonction). **Jamais vu à l'écran** : la grille du back-office, à regarder dans Edge.

- **Accueil refait (18/12, non committé, tests non relancés)** : carte retirée, barre à 3 boutons, onde de voix réelle à l'écoute, aucun mouvement sans son. **Avatar** : modèle 3D simplifié généré par script Blender, repli image animée puis orbe ; tout est décrit dans `06-regles-projet/avatar-3d.md`. Tests à mettre à jour à la reprise : accueil, écoute, saisie.

## Fait
- Cadrage complet, jalons v0.2, `features-perimetre.md`, `check-standard.md`, plans et user-cases des sprints S1 et S2.
- Réponses partielles du Lead (`directives-lead-questionnaire.md`) : vouvoiement, appel par le nom (sans « Maman »), voix paramétrables, phrases normales ; questions de détail en pause jusqu'aux tests.
- Réunion du 12/11 : 4 comités formés ; développement et application = Pascal et Eraste.
- Maquette : générée avec un outil externe à partir d'un prompt (5 écrans mobiles : accueil, écoute, confirmation, noté, bilan ; + vue coach). Références Dribbble en cours de choix.

## Brainstorm du 2026-12-11 (docs seulement, aucun code changé)
- Le 15/12 est une réunion d'avancement, **pas une date limite** : pilote réel de nouveau possible avant le challenge de janvier (date à confirmer).
- Périmètre **v0.3** (à valider par le Lead) : cible inclusive (priorité aux femmes), FR-032 à FR-036, FR-014 en Could. Voir `01-cadrage/perimetre-mvp.md` §8.
- Scénarios écrits (11/12, non validés) : `bilan_du_soir.feature` (FR-032), `credit.feature` (FR-034), `rattrapage.feature` (FR-033), `code_acces.feature` (FR-035). **Limite du code d'accès** : le vocal du code reste réécoutable dans la discussion WhatsApp, protection contre la curiosité seulement.
- **Revue de l'existant** : `01-cadrage/revue-existant-v0.3.md`. Écart majeur : « à crédit » est lu comme une vente comptant (E1) ; pas de date d'opération (E2) ; ni profil ni envoi proactif (E4, E5) ; lien coach à arbitrer (E7).
- **D1 et D2 décidées (11/12, à confirmer par le Lead)** : crédit = état de règlement, gain à l'encaissement ; date d'opération séparée de l'enregistrement, sans limite de rattrapage. D3 (estimation comptée, « environ », différence seulement), D5 (planificateur dans l'API derrière un port) décidées ; D4 : **base de données** retenue en principe, PostgreSQL recommandé (ADR-006 à écrire). D6 (coach rattaché avec accord, **lit tout le journal**, garde-fous et validation juridique obligatoires), D7 (gain du soir, perso dit à part), D8 (code à 4 chiffres dit à la voix) décidées. **D1 à D8 toutes décidées, à confirmer par le Lead** ; **ADR-006 écrit** (`05-stack/adr-006-stockage-base-de-donnees.md`, PostgreSQL partout, proposé) et `architecture.md` §8 (cible v0.3). Scénarios du coach (`coach.feature`) écrits et `saisie_vente.feature` révisé. **À arbitrer** : la correction d'un coach doit-elle être confirmée par l'utilisateur (FR-007) ? `resultat_et_consentement.feature` dit le contraire. Reste : validation du Lead.
- **Code lots 1 à 4 (11/12, committés dans `c0f7975`, tests et lint verts)** : `entries` (date d'opération, estimation, crédit, règlements liés en ajout seul, fichier `.settlements`), `reporting` (gain à l'encaissement, restes à encaisser et à payer, `Books`), `Engine.Books`. **Lot 2 fait (dialogue)** : « à crédit » et variantes reconnus et relus (E1 corrigé), jour dit (« hier », « lundi », « demain » refusé), règlement total/partiel/au-delà/plusieurs crédits/sans crédit, restes dits dans résultat et bilan. Tests Go, lint (0) et 46 tests front verts. **Lot 3a fait** : total de journée (FR-033) relu « environ », seulement la différence si déjà noté, question vente/total et nature des dépenses, estimation d'une vente seule. **Lot 3 fini** : nom demandé une fois, « annulez le dernier » vise le règlement s'il est le plus récent, API/openapi/front (« Suivi » : crédit, jour, estimation, restes). **Lot 4 fait** : paquet `profile` (bilan actif et heure, créé au consentement, effacé avec les données), `reporting.Evening`, `messages.Digest`, commandes « bilan du soir / arrêtez / reprenez / à 20 heures », paquet `digest` (planificateur, marqueur par jour, 3 essais espacés de 10 min, boîte locale) et `GET /api/merchants/{id}/outbox`. **Pas encore** : code d'accès (FR-035), coach (dont l'alerte après échec), envoi WhatsApp et message modèle hors 24 h, voix du bilan (TTS), PostgreSQL (profils et marqueurs en mémoire), affichage de la boîte dans le simulateur.

- **Comparaison de STT (11/12, non committée, tests et lint verts)** : `internal/sttbench`, `cmd/sttbench`, `just stt-bench`, corpus de 39 phrases fictives `src/eval/stt/` + enregistreur `recorder.html`, procédure `04-qualite/evaluation-stt.md`. **À faire : enregistrer les voix (hors dépôt) et mesurer** ; un STT en ligne demande l'accord du Lead (NFR-007, coût). Raté noté : « Bonne soirée. » inventé par Whisper sans parole (non corrigé).

## Décision du 2026-12-04
- Langue : français simple, nouchi exclu (V2) ; une langue locale (dioula ou baoulé) ensuite. Cahier des charges, charte, périmètre MVP, R01 (score 12 → 8, à confirmer par le spike G0) et docs de planning/stack alignés. - Laissés tels quels : `00-analyse-critique.md` (historique), questionnaire du Lead, persona « Mère Awa ».

## Décisions (inchangées)
- Démonstrateur local + dossier + démo, fin le 15/12/2026 (jalons M 02/12, I1 09/12, R 11/12, L 15/12) ; pas de pilote réel ; WhatsApp réel = option.
- Approche « maquette d'abord » : simulateur à adaptateurs factices remplacés port par port ; un vrai vocal par un vrai STT dès J2.

## Ouvert / bloquant
- Validation de l'ADR-005 par le Lead, budget, hébergement, dates du challenge, validation Risk du relevé.
- Réaligner la charte (O2-O4) et le cahier des charges (pilote, FR déclassées).

## Reprise (dans cet ordre)
1. `just up` (Ollama ouvert), puis `bun run dev` dans `src/frontend` ; ouvrir http://127.0.0.1:5173 (journal vide).
2. Essayer à voix haute : bonjour, oui, une vente, oui, « combien j'ai gagné ? ». Noter les ratés.
3. Corriger les ratés, puis committer les corrections. FR-035 (code d'accès) **reporté** : « Should », dépend de PostgreSQL et du coach, à reprendre après validation du Lead.
4. Ensuite : journal conservé au redémarrage, revue humaine (FR-016), répétition de la démo. godog et back-office après si le temps manque.
- Attentes : Lead (ADR-005, phrases, FR-028 à 031 du back-office). Détails IA : `05-stack/fournisseurs-ia.md`.
- 18/12 : avatar = modèle 3D simplifié (script Blender `tools/avatar/`, textures par code, 2 Mo) + repli image animée (provenance à confirmer) ; cahier des charges artiste 3D prêt (`06-regles-projet/cahier-des-charges-artiste-3d.md`). Guide complet : `06-regles-projet/avatar-3d.md`. À valider avec un vrai micro.
