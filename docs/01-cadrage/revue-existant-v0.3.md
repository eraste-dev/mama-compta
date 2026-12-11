# Revue de l'existant face au périmètre v0.3 (brouillon de brainstorm)

> **Statut : 11/12/2026, brouillon à valider.** Document de référence pour le code **avant** toute modification : aucun code n'est changé tant que le brainstorm n'est pas fini et validé par le Lead. Il compare le code du 10/12 (branche `feat/FR-005-coeur-metier`) au [périmètre v0.3](perimetre-mvp.md) et aux exigences FR-032 à FR-036 du [cahier des charges](cahier-des-charges.md).

## 1. Ce qui est solide et qu'on garde
- **Journal en ajout seul** (`entries`) : corrections et annulations par nouvelle ligne, jamais de modification en place (FR-021, NFR-010).
- **Confirmation obligatoire** (FR-007) : aucune écriture sans « oui », délai de 15 minutes.
- **Calcul par le code**, argent en entiers de FCFA (`money`, `reporting`) ; le modèle ne fait que comprendre.
- **Règles d'abord, modèle ensuite** (`route.go` puis `interpret`) : prévisible et peu coûteux.
- **Textes dans un catalogue** (`messages/locales/fr.json`), déjà à la 2ᵉ personne du pluriel et sans genre : le ciblage inclusif (FR-036) est **déjà respecté** côté phrases.
- **Revue humaine** (FR-016) : texte seul, jamais l'audio, identifiant de commerçante caché au coach.

## 2. Écarts entre le code et la v0.3

| # | Constat dans le code | Conséquence | Exigence | Gravité |
|---|---|---|---|---|
| E1 | **Pas de crédit.** Les natures sont Vente, Achat, Dépense du commerce, Dépense perso, Épargne. « J'ai vendu 15 000 à crédit » est lu comme une **vente payée comptant** (le mot « crédit » est ignoré). | Le gain est faussé **sans que la commerçante le sache**, et la relecture ne l'avertit pas. | FR-034 | **Haute** |
| E2 | **Pas de date de l'opération.** Une écriture n'a que l'heure d'enregistrement (`RecordedAt`). Impossible de dire « hier » ni de rattraper une journée plus tard. | La saisie de rattrapage (FR-033) et le bilan d'une autre journée sont impossibles ; FR-004 (« date implicite ») n'est pas couvert. | FR-033, FR-004 | **Haute** |
| E3 | **Pas de notion d'approximation.** Un total comme « environ 25 000 » ne se distingue pas d'une vente réelle. | Le bilan peut présenter une estimation comme un fait. | FR-033 | Moyenne |
| E4 | **Le moteur ne fait que répondre.** `Handle` renvoie une phrase à un message reçu ; rien ne sait envoyer de soi-même ni à une heure donnée. | Le bilan du soir (FR-032) et les relances (FR-023) n'ont aucun point d'appui : il manque l'envoi proactif et la planification. | FR-032 | **Haute** |
| E5 | **Aucun profil de commerçante.** L'état d'une commerçante, dont le consentement, vit **en mémoire** dans la session et se perd au redémarrage. | Heure du bilan, code d'accès, arrêt du bilan, coach rattaché : aucun endroit où les conserver. | FR-032, FR-035 | **Haute** |
| E6 | **Aiguillage par mots-clés** : `bilan` renvoie au bilan **du mois**. « Le bilan de ce soir » donnerait donc le bilan du mois. | Mauvaise réponse à la nouvelle demande, sans erreur visible. | FR-032 | Moyenne |
| E7 | **Le coach n'a aucun lien avec une commerçante.** Choix voulu : la file de revue cache l'identifiant, pour protéger la vie privée. | Les scénarios « le coach est informé » (bilan du soir, mauvais code) et le contact hebdomadaire exigent un **rattachement** que la conception interdit aujourd'hui. | FR-020, FR-035 | **Haute (décision de conception)** |
| E8 | **Le « reste » a deux définitions.** Le résultat du jour = ventes − achats − dépenses pro. Le bilan du mois = gain − dépenses perso. | Le bilan du soir peut contredire le bilan du mois pour la même journée. | FR-012, FR-032 | Moyenne (déjà « à valider ») |
| E9 | **Jour calculé en UTC**, noté « heure d'Abidjan ». | Exact en Côte d'Ivoire (UTC+0), faux ailleurs. | NFR hors MVP | Basse |
| E10 | **Un seul verrou** pour toutes les commerçantes et **appel au modèle sous verrou**. | Acceptable pour une démo, bloquant dès que le bilan du soir part pour plusieurs personnes en même temps. | NFR-001 | Moyenne (déjà noté) |
| E11 | **« Épargne » existe comme nature mais aucune phrase ne la produit.** | Code mort côté parcours ; la définition de l'épargne reste à trancher avec FR-012. | FR-012 | Basse |

## 3. Décisions à prendre avant de coder

| # | Question | Option recommandée | À valider par |
|---|---|---|---|
| D1 | Comment représenter le crédit ? | **DÉCIDÉ le 11/12 (à confirmer par le Lead et le référent comptable).** Garder la nature (Vente, Achat) et ajouter un **état de règlement** : payé, à encaisser/à payer. Le paiement ultérieur est une **nouvelle ligne liée** à l'opération d'origine (ajout seul). Le gain ne compte que ce qui est encaissé ou payé ; le bilan dit à part ce qui reste à encaisser ou à payer (FR-034). Écarté : nouvelles natures (B), registre de dettes séparé (C, hors MVP). | Lead + référent comptable |
| D2 | Date de l'opération | **DÉCIDÉ le 11/12 (à confirmer par le Lead).** Séparer **date de l'opération** et **date d'enregistrement** ; les rapports se font sur la date de l'opération. **Aucune limite** de rattrapage dans le passé (choix du porteur du projet, contre la recommandation de 7 jours). Précaution proposée : conserver la date d'enregistrement et signaler dans le futur relevé de crédit (FR-026) les écritures saisies plusieurs jours après coup, **sans les refuser**. Une date dans le futur reste refusée. | Lead |
| D3 | Rattrapage | **DÉCIDÉ le 11/12 (à confirmer par le Lead et le référent comptable).** Une écriture marquée **estimée**, comptée dans le gain, toujours dite « environ ». Si des opérations exactes sont déjà notées pour la journée et que le total donné est plus grand, on **propose d'ajouter seulement la différence** (écriture estimée) ; s'il est plus petit ou égal, on n'ajoute rien. | Lead + référent comptable |
| D4 | Où vit le profil de commerçante ? | **DÉCIDÉ dans son principe le 11/12 : une base de données**, pas des fichiers, avec garanties de qualité et de cohérence des entités (voir la note D4 ci-dessous). Moteur : **PostgreSQL recommandé** ; SQLite possible pour la démonstration seule. À confirmer. Le profil (heure du bilan, code d'accès, consentement, coach, arrêt du bilan) passe derrière un **port « profil »** ; le consentement y déménage (corrige l'écart du 10/12). | Pascal + Eraste, puis Lead |
| D5 | Envoi proactif | **DÉCIDÉ le 11/12.** Un **planificateur dans l'API, derrière un port**, déclenche le bilan à l'heure du profil ; un **port « envoi »** distinct émet le message. Un marqueur « bilan du jour envoyé » garantit qu'il n'est jamais envoyé deux fois (reprise après panne comprise). Horloge injectable pour les tests. Le moteur de conversation reste sans horloge ni canal. En démonstration, l'envoi s'affiche dans l'interface locale ; WhatsApp réel (modèle approuvé) vient ensuite. | Pascal + Eraste |
| D6 | Lien coach-commerçante | **DÉCIDÉ le 11/12 (à valider par le Lead et le juridique).** Rattachement par **référence pseudonyme** avec **accord de la commerçante** au suivi (donné au consentement, révocable). Le coach voit **tout le journal** des commerçantes qui lui sont rattachées, pas celui des autres. La file de revue du texte reste sans identité. **Garde-fous obligatoires** : voir la note D6. Repli si le juridique refuse : activité sans montants. | Lead + juridique |
| D7 | Définition du « reste » du soir | **DÉCIDÉ le 11/12 (à confirmer par le référent comptable).** Soir : ventes − achats − dépenses pro (comme FR-011), les dépenses perso sont **dites à part**, sans être soustraites. Le bilan du mois garde son « reste après la maison » avec un mot clair qui le distingue du gain. | Lead + référent comptable |
| D8 | Code d'accès | **DÉCIDÉ le 11/12 (à valider par le Lead).** Code de 4 chiffres **dit à voix basse**, jamais conservé en clair (empreinte salée), 3 essais puis blocage de 30 minutes, conseil de verrouiller la discussion. Durées à ajuster après les entretiens. Limites décrites dans la note D8. | Lead + sécurité |

### Note sur D6 : le coach lit tout le journal (choix du porteur du projet, à valider)
Ce choix dépasse FR-020 (« activité, dernier échange, vocaux en erreur ») et la minimisation de NFR-006. Il aide à corriger (FR-021) et à accompagner, mais **un tiers lit des données financières**, dont des crédits et des noms de clients. Il est acceptable **seulement** avec ces garde-fous :
1. **Accord explicite et séparé** de la commerçante pour le suivi par un coach, en plus du consentement au service, dit à la voix et révocable (retrait immédiat de l'accès).
2. **Périmètre strict** : un coach ne voit que les commerçantes qui lui sont rattachées, jamais celles d'un autre.
3. **Chaque lecture est journalisée** (qui, quelle commerçante, quand), sans contenu, dans le journal d'audit en ajout seul.
4. **Lecture seule** : la correction passe par la procédure tracée de FR-021 (avant, après, auteur, horodatage), jamais par modification en place.
5. **Noms de clients** : masqués dans la vue du coach par défaut (initiale seulement), affichés à la demande et tracés.
6. **Pas d'accès au code d'accès** : le coach peut le réinitialiser, jamais le lire. Il lit le journal sans passer par le code, car le code protège le téléphone partagé, pas le suivi.
7. **Conformité** : à inscrire au registre de traitement (NFR-007), avec le rôle du coach, et à valider avec le juridique (loi n°2013-450, ARTCI) avant tout pilote réel.
8. **La commerçante doit pouvoir savoir qui la suit** : le coach est nommé lors de l'inscription.

### Note sur D4 : base de données et garanties de qualité (proposition, à valider)
**Besoin.** Les données sont fortement liées : un règlement pointe vers une vente, un profil vers une commerçante, un coach vers plusieurs commerçantes, un consentement vers une version de texte. Les calculs (gain, restes) agrègent ces liens. C'est un modèle **relationnel**.

| Critère | PostgreSQL (recommandé) | SQLite | Base documentaire (NoSQL) |
|---|---|---|---|
| Intégrité entre entités (clés étrangères, contraintes) | Complète | Présente mais à activer, typage souple | À reconstruire dans le code |
| Plusieurs accès en même temps (API, planificateur, back-office) | Oui | Un seul écrivain à la fois | Oui |
| Ajout seul imposé par la base (droits, déclencheurs) | Oui | Limité | Limité |
| Hébergement géré proposé (Scalingo) | Oui | Fichier sur disque, perdu si le disque n'est pas durable | Selon l'offre |
| Coût et charge d'installation | Un service en plus (déjà prévu par `compose.yaml` en local) | Aucun | Un service en plus |

**Garanties à exiger, quel que soit le moteur :**
1. **Montants en entiers** (FCFA), contrainte `>= 0` ; aucune colonne décimale pour l'argent.
2. **Contraintes d'intégrité** : clés étrangères (règlement → opération), natures et états en valeurs fermées, un règlement ne dépasse jamais le reste dû (vérifié en transaction).
3. **Journal en ajout seul appliqué par la base** : droits sans modification ni suppression sur le journal, plus déclencheur de refus. Une correction est toujours une nouvelle ligne.
4. **Unicité de l'identifiant du message d'origine**, contre les doublons (déjà exigée par `Draft.SourceID`).
5. **Migrations versionnées** dans le dépôt, appliquées de façon reproductible ; jamais de modification manuelle du schéma.
6. **Transactions** : une écriture et ses effets (par exemple règlement et mise à jour du reste) réussissent ou échouent ensemble.
7. **Effacement (FR-019)** : seule exception à l'ajout seul, par une procédure unique, tracée dans le journal d'audit, qui supprime écritures, règlements, noms de clients, profil et empreinte du code.
8. **Séparation des données** : le profil et le code d'accès ne sont pas mélangés au journal ; le coach n'accède qu'à une vue limitée (D6).
9. **Sauvegarde et restauration testées** ; chiffrement au repos et en transit (NFR-005) ; aucune donnée personnelle dans les journaux techniques.

**À prévoir** : migrer les fichiers actuels (journal, file de revue, journal d'audit, choix du back-office) vers la base ; un **ADR-006** pour consigner le moteur retenu ; le **coût** d'une base gérée est un coût variable à chiffrer avant le pilote (NFR-013). Les tests de la couche de stockage tournent sur le même moteur que la production, pas sur un substitut.

### Note sur D8 : limites du code d'accès (FR-035)
- Le vocal (ou le message) qui contient le code **reste dans la discussion WhatsApp** : quiconque tient le téléphone peut le réécouter. Le code protège de la curiosité (ouvrir la discussion et demander « le bilan »), **pas** d'une personne déterminée. À dire clairement à l'utilisatrice et au Lead, sans promettre plus.
- Mesures qui renforcent : conseil de supprimer le message du code, verrouillage de la discussion ou messages éphémères dans WhatsApp, bilan du soir envoyé sans montant.
- Le code ne doit **jamais** entrer dans la file de revue humaine (FR-016 y met le texte entendu) ni dans les journaux. Avec un fournisseur de transcription en ligne, le code dit à voix haute quitte la machine : à couvrir par le consentement (NFR-007).
- **« Effacement discret » (FR-035) est ambigu** : le système ne peut pas supprimer les messages déjà présents sur le téléphone. Sens retenu dans les scénarios : une réponse sans montant ni nom, plus le rappel de supprimer soi-même la discussion. À confirmer avec le Lead.
- Alternative à discuter : un code **tapé** (chiffres) plutôt que dit évite le son dans un lieu public, mais reste lisible dans la discussion et suppose de savoir écrire des chiffres.

## 4. Ce que cela change pour la suite (proposition d'ordre)

L'ordre ci-dessous évite de bâtir le bilan du soir sur un journal qui ne sait pas encore dire « à crédit » ni « hier ».

1. **Entretiens terrain (5 à 10)**, en parallèle de tout le reste : ils peuvent changer D1, D2 et l'heure du bilan.
2. **Specs manquantes** : FR-033 (rattrapage), FR-034 (crédit), FR-035 (code d'accès) ; réviser `saisie_vente.feature` pour dire que « à crédit » n'est plus ignoré.
3. **Modèle du journal** : état de règlement, date de l'opération, indicateur d'estimation (D1 à D3). Tout le reste en dépend.
4. **Profil de commerçante et consentement conservé** (D4), qui règle aussi une dette déjà connue.
5. **Envoi proactif et planificateur** (D5), puis **bilan du soir** (FR-032).
6. **Code d'accès** (D8) puis **lien coach** (D6) une fois la conformité consultée.
7. Corriger l'aiguillage du « bilan du soir » (E6) en même temps que le bilan du soir.

## 5. Risques à surveiller
- **E1 est un risque pour la confiance dès aujourd'hui** : si un essai terrain a lieu avant la correction, dire explicitement aux testeurs que le crédit n'est pas encore pris en compte.
- **Données personnelles** : le profil (heure, code, coach) est un nouveau stock de données. Il entre dans le registre de traitement (NFR-007) et dans la suppression à la demande (FR-019).
- **Coût variable** : chaque bilan du soir est un message sortant (modèle WhatsApp approuvé, voix synthétisée). À chiffrer avant le pilote (NFR-013).
- **Périmètre** : D6 (lien coach) et le code d'accès élargissent le MVP. Si le temps manque, ils sortent avant le bilan du soir.

## 6. Documents à aligner une fois ce document validé
- `docs/03-specs/` : scénarios de FR-033, FR-034, FR-035 ; révision de `saisie_vente.feature` et `resultat_et_consentement.feature`.
- `docs/05-stack/architecture.md` : ports « profil » et « envoi », planificateur, état de règlement.
- `docs/03-specs/traceabilite.md` : n'existe pas encore ; à créer avec les FR-032 à FR-036.
- `docs/04-qualite/lecons-apprises.md` : y noter E1 (un mot ignoré peut fausser une écriture sans erreur visible).
