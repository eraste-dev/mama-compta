# État du projet (à lire en début de session, à mettre à jour en fin de session)

> 10 lignes maximum par mise à jour. Le but : ne pas repartir de zéro et économiser du contexte.

## Instantané
- **Date :** 2026-12-10
- **Phase :** développement démarré (cœur métier) ; livraison le 15/12
- **Stack (10/12) :** ADR-005 révisé : Go (Gin) + React/Vite, Python si besoin IA, WhatsApp Cloud API, pilote sur Scalingo proposé ; à valider par le Lead. Détail dans l'ADR.
- **Dépôt Git :** `main` et `docs/langue-francais-simple` non poussés au distant (dernier état connu).

## Code au 10/12 (branche `feat/FR-005-coeur-metier`, 25 commits d'avance sur `origin/main` au dernier contrôle)
- **Committé :** cœur Go, parcours texte, API, interface, textes en JSON, bilan du mois (FR-012, sens du « reste » à valider), effacement (FR-019), compréhension par modèle (`src/config/ai.yaml`).
- **Voix committée, pas encore essayée au micro** (FR-001/002/010) : Whisper `small` local, `/api/transcriptions`, micro dans l'interface. `just check` vert, 16 tests front, chaîne vérifiée par l'API avec des vocaux de synthèse.
- **Jamais vérifié :** le micro dans un vrai navigateur, avec une vraie voix.
- **Revue du 10/12, corrections committées** (tests et lint verts) : « non » ferme « mille ou francs ? » ; vocal raté → bouton Réessayer ; réponse non dite signalée ; en-têtes de sécurité (CSP…) ; plafonds mémoire ; journal en fichier (`JOURNAL_PATH`, volume `journal`) ; ports `Ledger` et `Dialogue` ; texte en dégradé et dégradé du micro retirés.
- **Reste de la revue :** auth du canal avant WhatsApp (S1), consentement non conservé au redémarrage (sessions en mémoire), appel au modèle sous verrou (S5), fond à halos et halo du micro gardés (choix de maquette), `route.go` en `switch` de regex.
- **Back-office (FR-028, 030, 031), non committé** : `/admin` (second point d'entrée Vite, style Docker), connexion identifiant + mot de passe bcrypt (`ADMIN_PASSWORD_HASH`, voir `src/.env.example`), test puis activation à chaud, journal d'audit. FR-029 (saisie de clé) reportée. Essayé dans Edge : connexion, liste, test, journal OK.
- **Après le test voix du 10/12, non committé :** sans montant, on demande « Quel est le montant ? » ; présent reconnu (« je vends ») ; « ... » de Whisper = rien entendu. **Amorce Whisper essayée puis retirée** : elle fait inventer des phrases sur un silence (« Oui. »). **VAD Silero activé** (`--vad`, modèle vérifié par SHA-256 dans `stt-model`) : silence et bruit ne donnent plus rien, voix de synthèse (même bruitée) et « oui »/« non » toujours comprises ; à confirmer avec une vraie voix.
- **Anti-inventions (10/12) :** `--suppress-nst` + filtre Go (annotations `*…*`, « sous-titres… ») ; bandeau « pas de voix » corrigé (voix du navigateur préchargées). Modèles comparés : `small` gardé (`base` plus bruyant, `medium` 20 s/phrase). Erreurs notées dans `04-qualite/lecons-apprises.md`. Ouvert : hash admin du `.env` tronqué (API lancée sans back-office).
- **Revue humaine FR-016, non committée (10/12)** : spec `03-specs/features/revue_humaine.feature` (committée). Code : `internal/review` (file JSONL en ajout seul, texte seul), doute de Whisper (`avg_logprob` moyen < -1,0, à calibrer sur de vraies voix) et double « répétez » → « Une personne va vérifier » ; écran « Vocaux à vérifier » dans le back-office (corriger/rejeter, tracé au nom du coach). Vérifié sur la pile réelle. **Pas encore fait :** purge à 30 jours, retour de la correction vers la commerçante. Variable `REVIEW_PATH`.
- Rien n'est poussé : dépôt GitHub public au dernier contrôle, à passer en privé. Relecture par Pascal à faire.

## Fait
- Cadrage complet, jalons v0.2, `features-perimetre.md`, `check-standard.md`, plans et user-cases des sprints S1 et S2.
- Réponses partielles du Lead (`directives-lead-questionnaire.md`) : vouvoiement, appel par le nom (sans « Maman »), voix paramétrables, phrases normales ; questions de détail en pause jusqu'aux tests.
- Réunion du 12/11 : 4 comités formés ; développement et application = Pascal et Eraste.
- Maquette : générée avec un outil externe à partir d'un prompt (5 écrans mobiles : accueil, écoute, confirmation, noté, bilan ; + vue coach). Références Dribbble en cours de choix.

## Décision du 2026-12-04
- Langue : français simple, nouchi exclu (V2) ; une langue locale (dioula ou baoulé) ensuite. Cahier des charges, charte, périmètre MVP, R01 (score 12 → 8, à confirmer par le spike G0) et docs de planning/stack alignés. Non committé.
- Laissés tels quels : `00-analyse-critique.md` (historique), questionnaire du Lead, persona « Mère Awa ».

## Décisions (inchangées)
- Démonstrateur local + dossier + démo, fin le 15/12/2026 (jalons M 02/12, I1 09/12, R 11/12, L 15/12) ; pas de pilote réel ; WhatsApp réel = option.
- Approche « maquette d'abord » : simulateur à adaptateurs factices remplacés port par port ; un vrai vocal par un vrai STT dès J2.

## Ouvert / bloquant
- Validation de l'ADR-005 par le Lead, budget, hébergement, dates du challenge, validation Risk du relevé.
- Réaligner la charte (O2-O4) et le cahier des charges (pilote, FR déclassées).

## Reprise (dans cet ordre)
1. `just up` (Ollama ouvert), puis `bun run dev` dans `src/frontend` ; ouvrir http://127.0.0.1:5173 (journal vide).
2. Essayer à voix haute : bonjour, oui, une vente, oui, « combien j'ai gagné ? ». Noter les ratés.
3. Corriger les ratés, puis committer les corrections.
4. Ensuite : journal conservé au redémarrage, revue humaine (FR-016), répétition de la démo. godog et back-office après si le temps manque.
- Attentes : Lead (ADR-005, phrases, FR-028 à 031 du back-office). Détails IA : `05-stack/fournisseurs-ia.md`.
