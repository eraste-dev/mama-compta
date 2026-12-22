# Cahier des charges — Maman Compta

Version 0.1 — brouillon. Chaque exigence a un identifiant unique, utilisé dans les specs (`03-specs/`), les tests et la matrice de traçabilité.
Priorités : **M** Must (MVP) · **S** Should · **C** Could · **W** Won't (cette itération).

## 1. Présentation
Maman Compta est un service conversationnel **vocal** sur WhatsApp. La commerçante envoie des messages vocaux décrivant ses ventes, achats et dépenses ; le système les transcrit, en extrait des écritures simplifiées, les fait confirmer, répond par la voix et produit un bilan mensuel vocal. Une console permet aux coachs de suivre et corriger.

## 2. Utilisateurs (personas à valider sur le terrain)

| Persona | Description | Besoin clé |
|---------|-------------|------------|
| **Mère Awa** (utilisatrice) | 45 ans, vend des vivres, non lettrée, parle nouchi/dioula/français, smartphone Android d'entrée de gamme, data limitée | Parler, être comprise, savoir si elle gagne |
| **Coach (collaborateur terrain)** | Parraine 5-6 commerçantes, parle dioula/baoulé | Voir qui décroche, corriger les erreurs, relancer |
| **Référent comptable** | Comptable/fiscaliste du cabinet | Valider le modèle, relire les relevés |
| **Responsable projet** | Lead | Piloter, mesurer, rendre compte |

## 3. Périmètre

### 3.1 Inclus (MVP, phases 1-2)
- Canal WhatsApp, vocal uniquement côté utilisatrice (texte toléré mais non attendu).
- Langue : français simple (phrases courtes), avec tolérance des tournures et mots courants du commerce. Le nouchi n'est pas visé (décision du 04/12/2026) ; une langue locale (dioula ou baoulé) viendra ensuite.
- 3 intentions : enregistrer une **vente**, enregistrer un **achat/dépense**, demander son **résultat** (jour/semaine/mois).
- Boucle de confirmation, correction par la voix.
- Journal de trésorerie simplifié et catégorisation (vente, achat marchandise, dépense pro, dépense perso, épargne).
- Réponse vocale quotidienne et bilan vocal mensuel.
- Alertes simples (dépenses perso élevées).
- Consentement oral, gestion des droits (accès, suppression).
- Console coach (suivi, file de revue, export).
- Pilote de 50 commerçantes.

### 3.2 Exclus du MVP (backlog)
Nouchi, dioula/baoulé (V2 ; une langue locale est la prochaine étape après le français simple), ventes à crédit et dettes (V1.5), gestion de stock chiffrée (V1.5), dossier de crédit automatisé (V1.5), accompagnement formalisation OHADA (V2), paiements Mobile Money, intégrations microfinance, application mobile native, multi-pays.

### 3.3 Hors projet
Mission d'audit, certification des comptes, octroi ou garantie de crédit, conseil fiscal individualisé.

## 4. Exigences fonctionnelles

| ID | Exigence | Prio |
|----|----------|------|
| FR-001 | Le système reçoit un message vocal WhatsApp d'une utilisatrice enregistrée | M |
| FR-002 | Le système transcrit le vocal (français simple, tournures courantes du commerce tolérées) | M |
| FR-003 | Le système détecte l'intention : vente, achat, dépense, question de résultat, autre | M |
| FR-004 | Le système extrait montant, quantité, produit, nature, date implicite (« ce matin ») | M |
| FR-005 | Le système normalise les montants dits (« soixante-quinze mille », « 75 », « pièces ») | M |
| FR-006 | Le système relit vocalement l'écriture et attend une confirmation (oui/non/correction) | M |
| FR-007 | Aucune écriture n'est validée sans confirmation explicite ou délai d'expiration traité | M |
| FR-008 | La commerçante peut corriger ou annuler la dernière écriture par la voix | M |
| FR-009 | Les écritures confirmées alimentent un journal de trésorerie (encaissements/décaissements) | M |
| FR-010 | Le système répond par un message vocal synthétisé, court, dans la langue de l'utilisatrice | M |
| FR-011 | Le système calcule le résultat jour/semaine/mois (ventes − achats − dépenses pro) | M |
| FR-012 | Bilan vocal mensuel : chiffre d'affaires, bénéfice estimé, épargne possible, formulé simplement | M |
| FR-013 | Le bilan mensuel est envoyé via un modèle de message WhatsApp approuvé | M |
| FR-014 | Alerte si dépenses perso > seuil du bénéfice *(v0.3 : désactivée par défaut, ton neutre, sans reproche)* | C |
| FR-015 | Alerte stock bas sur déclaration (« il me reste peu de riz ») | C |
| FR-016 | Si la confiance de transcription est faible, le vocal part en file de revue humaine et l'utilisatrice est informée | M |
| FR-017 | Onboarding vocal guidé : présentation, consentement oral, 5 questions de baseline | M |
| FR-018 | Le consentement oral est enregistré, horodaté, rattaché à l'utilisatrice et révocable | M |
| FR-019 | L'utilisatrice peut demander la suppression de ses données par la voix ou via son coach | M |
| FR-020 | Un coach voit, pour ses commerçantes : activité, dernier échange, vocaux en erreur | M |
| FR-021 | Un coach peut corriger une écriture ; la correction est tracée (qui, quand, avant/après) | M |
| FR-022 | *(précisé le 18/12)* Export du journal et du rapport d'une période en **CSV** (tableur) et en **PDF** (à montrer à un coach, une banque ou une microfinance), mention « non audité », sans identifiant interne ni numéro de téléphone | S |
| FR-023 | Relances automatiques douces en cas d'inactivité (3 jours) | S |
| FR-024 | Tableau de bord projet : utilisatrices actives, montant suivi, taux de compréhension, épargne | M |
| FR-025 | Mode démo : rejouer en direct le journal et le compte de résultat sur grand écran | M |
| FR-026 | Génération du relevé d'activité sur 6 mois, avec mention explicite « non audité » | S (V1.5) |
| FR-027 | Fonctionnement multilingue dioula/baoulé | W (V2) |
| FR-028 | Un administrateur authentifié (identifiant et mot de passe) choisit le fournisseur actif de chaque rôle (compréhension, transcription) parmi ceux décrits dans le fichier de configuration | S |
| FR-029 | Un administrateur enregistre une clé API dans le back-office, ensuite jamais réaffichée. **Reporté** : les clés restent des variables d'environnement, aucune clé ne transite ni n'est stockée par l'application | W (V1.5) |
| FR-030 | Avant d'activer un fournisseur, l'administrateur le teste (connexion et réponse attendue sur une phrase fictive) ; un fournisseur hors de la machine demande en plus un accord explicite (NFR-007) | S |
| FR-031 | Chaque connexion, test et changement de fournisseur est journalisé en ajout seul : qui, quoi, quand, sans clé ni phrase | S |
| FR-032 | *(v0.3, à valider)* Bilan vocal du soir : ventes, dépenses et reste de la journée, envoyé en fin de journée | M |
| FR-033 | *(v0.3, à valider)* Saisie de rattrapage : l'utilisateur donne un total approximatif de la journée (« j'ai vendu environ 25 000 »), enregistré comme tel après confirmation | M |
| FR-034 | *(v0.3, à valider)* Vente ou achat à crédit minimal : montant, personne, sans échéancier ; exclu du résultat tant qu'il n'est pas encaissé ou payé | S |
| FR-035 | *(v0.3, à valider)* Code d'accès simple demandé avant les bilans, pour les téléphones partagés ; effacement discret possible | S |
| FR-036 | *(v0.3, à valider)* Aucune règle du produit ne dépend du sexe de l'utilisateur ; textes sans genre grammatical ; voix paramétrable | M |
| FR-037 | *(18/12, à valider par le Lead)* Compte facultatif : une commerçante rattache un numéro de téléphone (Côte d'Ivoire) et un mot de passe à son identifiant existant, et retrouve ses données depuis un autre appareil. Sans compte, tout fonctionne comme avant | S |
| FR-038 | *(18/12, à valider par le Lead)* Un administrateur voit les comptes (numéro masqué, date, état), peut en bloquer et débloquer ; chaque action est journalisée sans numéro | S |
| FR-039 | *(18/12, à valider par le Lead)* Gestion des conversations comme les assistants courants : liste dans le menu (titre, date), reprise d'une conversation, renommer, épingler, supprimer ; « Nouveau chat » en ouvre une nouvelle. Le texte est conservé 90 jours puis effacé ; « effacez mes données » les supprime aussi (FR-019). Le journal comptable est indépendant : supprimer une conversation n'efface aucune écriture | S |
| FR-040 | *(18/12, à valider par le Lead)* Rapport d'activité d'une période (semaine, mois) : chiffre d'affaires, achats, dépenses du commerce, résultat, ce qui reste dû et à payer, et le détail par produit (ventes, achats liés, marge). Affiché dans l'écran Suivi, dit à voix haute en version courte. Tous les chiffres sont calculés par le code, en entiers de FCFA | M |
| FR-041 | *(18/12, à valider par le Lead)* Observations sur le rapport : au plus 3 phrases simples, issues de règles fixes appliquées aux chiffres (produit qui rapporte le plus, produit vendu à perte, crédits en attente depuis plus de 14 jours, dépenses en hausse). Ton neutre, jamais de reproche, jamais de conseil de placement ou de crédit (périmètre MVP). Le modèle ne calcule ni ne décide rien | S |
| FR-042 | *(18/12, à valider par le Lead)* Le back-office permet de **créer, modifier et retirer les fournisseurs d'IA** (type d'adaptateur, adresse, modèle, effort de raisonnement, nom de la variable d'environnement de la clé, indication « les données sortent de la machine ») et de les **tester**. La **clé d'API** se saisit dans le back-office, **en écriture seule** : elle est chiffrée en base avec une clé maître tenue hors de la base (variable `AI_KEY_SECRET`), jamais affichée, jamais renvoyée par l'API, jamais écrite dans le journal. Sans clé maître, la saisie est désactivée. Le nom d'une variable d'environnement reste possible à la place. Chaque changement est journalisé *(décision du 18/12 : la saisie remplace l'interdiction initiale ; risque accepté et mesures ci-dessus à valider par le Lead)* | S |
| FR-043 | *(18/12, à valider par le Lead)* Pour **chaque action** (compréhension des écritures, conversation générale, base d'aide, transcription), l'administrateur compose une **liste ordonnée de fournisseurs et modèles activés** : le premier est utilisé, les suivants prennent le relais s'il échoue. Les actions qui traitent des questions générales ou la base d'aide n'acceptent que des fournisseurs qui gardent les données sur la machine | S |
| FR-044 | *(21/12, à valider par le Lead)* **Logs** : chaque appel à un modèle (compréhension, conversation, base d'aide, transcription) laisse une trace faite **seulement de métadonnées** : heure, action, fournisseur, modèle, rang dans la liste, durée, résultat (réussi, échec, délai dépassé, hors format), et, pour une compréhension, l'intention lue (« sale », « other »…). **Jamais la phrase, la réponse du modèle, un identifiant de commerçante ni une clé.** Le back-office les affiche (filtres par action, fournisseur et résultat). Conservées 30 jours puis purgées. L'enregistrement ne ralentit ni ne fait jamais échouer une conversation | S |
| FR-045 | *(21/12, proposition, à valider par le Lead ; assouplit FR-007)* **Confirmation allégée** : le « oui » n'est demandé que s'il y a un doute précis. Une opération simple (vente, achat, dépense comptant, date du jour, montant dit sans estimation, nature claire, au plus le seuil réglé, modèle et règles du code d'accord, transcription non douteuse) est notée tout de suite avec le statut « notée directement », relue à voix haute et annulable ou corrigeable d'un mot (nouvelle écriture tracée, jamais de modification en place, FR-008). Crédit, autre date, estimation, montant au-dessus du seuil, transcription douteuse, désaccord modèle/règles, montant ou nature absents : « oui » toujours demandé. Rodage : confirmation systématique pour les 5 premières écritures, et retour automatique à la confirmation systématique si plus de 10 % des 20 dernières opérations directes sont annulées ou corrigées. Effacement des données (FR-019) et corrections du coach : toujours confirmés | S |

## 5. Exigences non fonctionnelles

| ID | Catégorie | Exigence | Prio |
|----|-----------|----------|------|
| NFR-001 | Performance | Réponse vocale en ≤ 20 s au 90e centile (cible démo ≤ 10 s) | M |
| NFR-002 | Fiabilité | Aucun message vocal perdu : accusé de prise en compte, reprise sur panne | M |
| NFR-003 | Précision | Montants corrects après confirmation ≥ 95 % ; WER cible à fixer après spike | M |
| NFR-004 | Disponibilité | ≥ 99 % en journée (6h-21h) pendant le pilote | S |
| NFR-005 | Sécurité | Chiffrement en transit et au repos ; secrets hors code ; accès console par authentification forte | M |
| NFR-006 | Confidentialité | Minimisation : on ne conserve pas les audios au-delà d'une durée définie (hyp. 30 j) sauf consentement corpus | M |
| NFR-007 | Conformité | Registre de traitement, base légale, déclaration ARTCI, DPIA allégée | M |
| NFR-008 | Accessibilité | Aucun texte à lire ; phrases ≤ 15 s ; débit lent, vocabulaire courant | M |
| NFR-009 | Sobriété data | Messages audio compressés ; aucune dépendance à une appli à installer | M |
| NFR-010 | Auditabilité | Journal d'audit immuable des écritures et corrections | M |
| NFR-011 | Observabilité | Logs sans données personnelles, métriques de compréhension et latence | M |
| NFR-012 | Maintenabilité | Couverture de tests ≥ 80 % sur le code déterministe ; jeu d'évaluation versionné | M |
| NFR-013 | Coût | Coût d'exploitation par utilisatrice et par mois suivi et plafonné (cible à fixer) | M |
| NFR-014 | Réversibilité | Export complet des données ; pas de verrouillage à un fournisseur unique pour STT/TTS/LLM | S |
| NFR-015 | Éthique | Pas de conseil financier engageant ; formulation prudente ; pas de décision de crédit automatisée | M |

## 6. Contraintes
- **Réglementaires** : loi ivoirienne n°2013-450 sur les données personnelles, ARTCI ; règles WhatsApp Business/Meta ; cadre OHADA/SYSCOHADA (système minimal de trésorerie) pour le vocabulaire comptable.
- **Professionnelles** : indépendance et responsabilité du cabinet (voir risque A5).
- **Techniques** : appareils Android d'entrée de gamme, réseau 3G/4G instable.
- **Organisationnelles** : bénévoles à temps partiel ; pas de développement hors temps encadré.

## 7. Critères d'acceptation globaux (recette)
1. Les scénarios de `03-specs/` passent tous (suite automatisée).
2. Le jeu d'évaluation vocal atteint les seuils définis (voir stratégie de tests).
3. Test terrain avec 10 commerçantes : ≥ 80 % des parcours « vente → confirmation » réussis sans aide.
4. Revue sécurité/données et validation Risk sans réserve bloquante.
5. Répétition de la démo finale réussie 3 fois consécutives.

## 8. Glossaire
- **Écriture** : une ligne du journal (date, nature, montant, libellé).
- **Comptabilité de trésorerie** : enregistrement des encaissements et décaissements réels.
- **Entreprenant** : statut OHADA simplifié de l'entrepreneur individuel.
- **WER** : taux d'erreur de mots d'une transcription.
- **Fenêtre 24 h** : période pendant laquelle un message libre peut être envoyé après un message de l'utilisatrice sur WhatsApp.
