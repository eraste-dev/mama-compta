# ADR-007 — Compréhension du texte : le modèle d'abord, le code vérifie

Statut : **proposé, à valider par le Lead** · Date : 2026-12-18
Précise FR-003 et FR-004. Complète [fournisseurs-ia.md](fournisseurs-ia.md) et [ADR-005](adr-005-stack-demonstrateur.md). Ne change ni la confirmation (FR-007) ni le calcul (règle 3).

## Contexte
- Aujourd'hui, la compréhension est **par règles** (mots-clés et expressions dans `internal/conversation`) ; le modèle n'intervient qu'en **secours**, pour les phrases que les règles ne reconnaissent pas, et ne sait classer que neuf intentions.
- **Constat du 18/12** : 14 phrases naturelles du texte de test vocal envoyées à la vraie API. 7 comprises, 5 ratées, 2 discutables. Les ratés étaient des tournures courantes (« le transport m'a pris 700 », « il me doit encore 3 000 », « combien on me doit ? »). Chacune a été corrigée **en ajoutant une règle**, ce qui ne passe pas à l'échelle : la prochaine tournure sera ratée aussi.
- Les utilisatrices parlent simplement, avec des tournures locales (voir [réunion 01](../meet/01.txt)). Le texte écrit par WhatsApp aura les mêmes variations. La voix, plus tard, ne fera que fournir un texte moins propre à la même compréhension.
- Sans mesure, on ne sait pas si « la base fonctionne » : les essais à la main ne prouvent rien.

## Décision
1. **Le modèle comprend d'abord.** Chaque message d'une commerçante qui a donné son consentement passe par le modèle, qui rend une **fiche structurée** (ci-dessous). Les règles ne servent plus à comprendre le sens libre.
2. **Le code vérifie et calcule.** Le modèle propose ; le code décide. Aucune valeur du modèle n'est crue sans contrôle.
3. **Les règles restent pour ce qui doit rester sûr et prévisible** : oui/non, annuler, effacer les données, salutations. Ces intentions sont **hors de portée du modèle** (déjà le cas dans `understanding/types.go`).
4. **Secours sans modèle.** Si le modèle est en panne, trop lent ou hors format, les règles actuelles répondent à sa place (disponibilité, NFR-004). Elles ne sont pas supprimées.
5. **Mesurer avant de changer, puis après.** Un banc de compréhension du texte (comme `stt-bench`) donne les chiffres qui décident.

### La fiche rendue par le modèle
| Champ | Valeurs | Contrôle par le code |
|---|---|---|
| `intent` | vente, achat, dépense du commerce, dépense personnelle, règlement d'un crédit, résultat (jour, semaine, mois), bilan, ce qui est dû, autre | liste fermée ; hors liste = « autre » |
| `credit` | oui / non | n'est vrai que s'il est dit dans la phrase |
| `who` | nom du client ou fournisseur, ou vide | doit figurer dans la phrase ; un nombre n'est jamais un nom |
| `day` | aujourd'hui, hier, un jour de la semaine, ou vide | jour passé seulement (« demain » refusé) |
| `estimated` | oui / non | « environ », « à peu près » |
| `product` | un mot recopié | doit figurer dans la phrase |
| **montant** | **non fourni par le modèle** | **lu dans la phrase d'origine par `money.Parse`** (règle 3) |

### Garde-fous (non négociables)
- **Aucune écriture sans relecture et « oui »** (FR-007), quelle que soit la confiance du modèle.
- **Le modèle ne calcule jamais** : ni total, ni gain, ni reste dû. Il classe et extrait.
- **Doute ou incohérence → on fait répéter** ; on ne devine pas (ex. deux montants dans la phrase).
- **Le modèle ne peut pas déclencher** effacement, annulation ni confirmation.
- **Instruction cachée dans la phrase** : la phrase est une donnée ; le prompt le dit déjà et le banc contient des cas d'injection.
- **Prompt versionné dans le dépôt** (règle 6) ; interface `Interpreter` inchangée, fournisseurs interchangeables.
- **Journaux sans donnée personnelle** : jamais la phrase ni la réponse du modèle dans les logs (règle 7).

## Mesure : le banc de compréhension du texte
- **Jeu de phrases** `src/eval/comprehension/` : environ 60 phrases **fictives**, sans nom ni numéro réels, dites de façons très différentes (familier, tournures locales, hésitations, fautes, phrases courtes ou longues, deux montants, injection). Chacune porte le résultat attendu : intention, crédit, montant, nom, jour, ou « aucune écriture ».
- **Mesures** :

| Mesure | Sens | Seuil proposé (à valider) |
|---|---|---|
| Intention juste | la bonne nature ou la bonne question | ≥ 90 % |
| **Montant juste** | le montant relu est celui dit (NFR-003) | ≥ 95 % |
| **Écriture à tort** | une écriture est proposée alors que la phrase n'en demandait pas | ≤ 2 % ; **0** sur les cas d'injection |
| Répétition demandée | le système fait répéter une phrase claire | ≤ 10 % |
| Délai p90 | du message à la relecture (NFR-001) | à fixer après la première mesure |

- **Comparaison** : le même jeu passe sur l'existant (règles puis modèle), sur le nouveau fonctionnement, puis sur d'autres modèles. Résultats notés dans `04-qualite/lecons-apprises.md`.

## Plan, étape par étape
Chaque étape se termine par **quelque chose que vous pouvez constater vous-même**, puis un commit et un arrêt pour votre validation. La colonne « Travail technique » est pour mémoire. **Cochez ☒ dans « Validé ? » et écrivez vos remarques dans « Commentaires » : on n'avance à l'étape suivante qu'une fois la case cochée.** Le texte à côté de la case donne l'état du travail (mis à jour le 18/12) : « Fait, à valider » = fait et essayé, en attente de votre accord.

| # | Ce que vous obtenez | Comment vous le vérifiez | Travail technique (sous-tâches) | Validé ? | Commentaires |
|---|---|---|---|---|---|
| 1 | **Une liste d'environ 60 phrases** comme les dirait une vraie commerçante, avec ce que l'application doit en comprendre (vente de 2 500, dépense de 700, « ce qu'on me doit »…) | Vous lisez la liste dans un fichier simple et vous barrez ou corrigez toute phrase qu'une commerçante ne dirait pas, ou dont la réponse attendue est fausse | Écrire `src/eval/comprehension/corpus.json` (phrases fictives, sans nom ni numéro réels) ; ajouter des phrases pièges (deux montants, instruction cachée, phrase sans opération) ; test qui contrôle le format | ☐ **Fait, à valider** (67 phrases : 61 + 6 « quantité × prix ») | |
| 2 | **Une commande qui donne une note** : « sur 60 phrases, X comprises ; voici celles qui ratent, avec ce que l'application a répondu » | Vous lancez la commande, vous lisez le tableau en français, sans lire de code | Écrire d'abord les tests puis le banc `just compr-bench` (paquet `internal/compbench`, rapport texte) ; mesures : intention, montant, écriture à tort, répétition demandée, délai | ☐ **Fait, à valider** (`just compr-bench`) | |
| 3 | **Le point de départ chiffré** : où l'application actuelle comprend, où elle rate | Vous lisez le rapport et vous me dites quelles erreurs vous gênent le plus. Rien n'est modifié dans l'application | Lancer le banc sur l'existant (règles puis modèle) avec Ollama ; noter le résultat dans `lecons-apprises.md` | ☐ **Fait, à valider** (`04-qualite/comprehension-point-de-depart.md`) | |
| 4 | **Les scénarios en français** : « Quand la commerçante dit … l'application répond … et n'écrit rien avant le oui » | Vous relisez les scénarios et vous dites « oui c'est ça » ou « non, plutôt ça » | Mettre à jour `saisie_vente.feature` et `credit.feature` ; ajouter les cas du jeu de phrases ; tracer vers FR-003, FR-004, FR-007 | ☐ **Fait, à valider** (`comprehension.feature`, 10 scénarios) | |
| 5 | **L'application qui comprend les phrases libres** : vous tapez dans l'interface des phrases jamais vues et elle comprend, sans « répétez » inutile | Vous tapez 10 phrases de votre choix dans l'interface web ; vous vérifiez qu'**aucune écriture n'apparaît avant votre « oui »** ; vous essayez une phrase piège | Étendre la fiche du modèle (crédit, nom, jour, « environ ») ; prompt v2 versionné ; mettre « modèle d'abord » derrière les contrôles (montant relu dans la phrase, nom présent dans la phrase) ; tests unitaires d'abord | ☐ **Fait, à valider** (modèle d'abord, question « en tout, ou chacun ? ») | |
| 6 | **Le tableau avant / après** : la même note de 60 phrases, avant et après le changement | Vous comparez deux chiffres ; si le nouveau est moins bon, on corrige avant d'aller plus loin | Relancer `just compr-bench` ; comparer ; corriger le prompt | ☐ **Fait, à valider** (48 → 57 → 62 sur 67 ; voir ci-dessous) | |
| 7 | **Un modèle choisi sur des preuves** : même note, plusieurs modèles, avec le délai de chacun | Vous voyez un tableau « modèle / note / temps de réponse » et vous choisissez. Un modèle en ligne seulement avec votre accord et des phrases fictives | Ajouter les fournisseurs dans `ai.yaml` ; clé en variable d'environnement ; aucun appel en ligne sans `-allow-external` | ☐ **En cours** : banc et fournisseurs prêts ; reste à comparer d'autres modèles (OpenRouter, avec votre accord) | |
| 8 | **Le même comportement par la voix** : vous parlez (ou envoyez une note vocale WhatsApp) et l'application comprend comme au texte | Vous dites les 21 phrases du texte de test devant le micro, puis les notes reçues des membres ; vous lisez ce qui a été compris | Brancher la sortie de Whisper sur la même compréhension ; lancer `just stt-bench` sur les notes reçues ; ajouter l'ordre de secours si le modèle est coupé | ☐ **À faire** | |

Un essai à faire à l'étape 5 : **couper le modèle** (fermer Ollama) et vérifier que l'application répond encore aux phrases simples (« j'ai vendu du riz à 3 000 »), au lieu de s'arrêter.

### Avancement de l'étape 2 (18/12) : le banc existe
`just compr-bench` (API démarrée) donne la note en français. Premier résultat sur l'application actuelle : **48 phrases comprises sur 61**, intention 79 %, montant 93 %, **2 écritures à tort** (une consigne cachée qui fait proposer 1 000 000 F, et « mille milliards » lu comme 1 000 F), 0 répétition inutile, 1,9 s au 90e centile. Détail dans `04-qualite/comprehension-point-de-depart.md`. Le banc interroge l'API réelle (donc le fournisseur actif), crée une commerçante neuve par phrase et ne confirme jamais : rien n'est écrit au journal. Il ne mesure pas encore crédit, nom, jour, « environ » (l'API ne les expose pas). Les cases « Validé ? » restent à cocher par vous.

### Avancement de l'étape 5 (18/12) : le modèle comprend d'abord
Le modèle lit désormais chaque nouvelle phrase et remplit une fiche (nature, crédit, nom, morceau de phrase qui dit le montant, quantité) ; le code relit le montant dans la phrase et fait lui-même « quantité × prix » (voir l'étape 4 : le modèle dit si le montant est un total ou un prix par unité, le code recoupe avec les mots de la phrase et demande en cas de doute), ne garde un nom que s'il figure dans la phrase, refuse les consignes données au système sans les montrer au modèle et ne suit pas un modèle qui prend une phrase contenant un montant pour une question. Rien ne s'écrit avant le « oui ». Les règles ne servent plus que de secours (modèle absent, en panne ou « autre »), et pour les ordres graves (effacer, annuler, oui, non). **Étape 6 (avant / après), même jeu : 48 → 57 phrases sur 61, écritures à tort 2 → 0, délai 1,6 s → 4,4 s.** Détail dans `04-qualite/comprehension-modele-d-abord.md`. Limites : une question en cours (« À qui ? ») laisse encore aux règles le soin de juger si la phrase suivante est une nouvelle demande ; le délai est à réduire (étape 7).

### Avancement de l'étape 4 (18/12) : les scénarios sont écrits
`03-specs/features/comprehension.feature` : 10 scénarios en français (phrase jamais vue, quantité et montant, « en tout, ou chacun ? », contradiction modèle/phrase, calcul par le code, montant inventé, consigne cachée, crédit sans nom, « j'ai fait 12 000 », panne du modèle). **À relire par vous.** Changement de comportement à noter : « j'ai vendu 3 sacs de riz à 75 000 francs » ne propose plus directement 75 000 F, l'application demande d'abord « en tout, ou chacun ? » (le montant 75 000 reste le bon si vous répondez « en tout »). Le modèle donne maintenant son avis sur total/prix unitaire (`price_basis`), le code le recoupe avec les mots de la phrase : corpus de 67 phrases, 62 comprises (intention 93 %, montant 98 %, 0 écriture à tort, 5,3 s).

### État des tests (18/12)
Lancés à votre demande : **Go, tous les paquets verts** ; **front, 87 tests verts sur 87**. Ils ont trouvé et fait corriger : « en tout » lu comme le total de la journée quand une quantité est dite, un simple « oui » inutilement envoyé au modèle, et le gras avec des étoiles isolées. **Pas encore refait après ces corrections :** `just compr-bench` (dernière mesure : 62/67) et le lint.

### Limites connues, à trancher
- Les règlements (« j'ai encaissé… », « m'ont payé… ») sont encore lus par les règles **avant** le modèle : « j'ai encaissé 60 000 pour 3 sacs » fait répéter. À faire passer après le modèle ?
- Délai : 5,3 s au 90e centile avec `qwen3.5:4b` ; un modèle plus puissant (étape 7) doit le réduire.
- Deux montants dans une phrase et un montant démesuré font « répétez » au lieu d'une question précise.

## Conséquences
- **Positives** : moins de règles à écrire à la main, tournures naturelles comprises, un chiffre pour décider, un modèle remplaçable.
- **Négatives** : un appel au modèle à chaque message (délai, charge de la machine) ; un résultat qui peut varier d'un essai à l'autre (température à 0, mesure sur plusieurs passages) ; un banc à maintenir.
- **Coût et données (NFR-007, NFR-013)** : en local, aucun coût et aucune donnée ne sort. Un modèle en ligne (par exemple via OpenRouter) fait sortir les phrases : **autorisé seulement pour le banc, avec des phrases fictives**, après accord du Lead ; jamais pour de vraies commerçantes sans accord et sans base légale. Les modèles gratuits ont des limites de débit et ne sont pas fiables pour une démonstration. La clé reste dans une variable d'environnement, jamais dans le dépôt.

## Points à trancher
1. Les seuils du tableau de mesure sont-ils acceptables (surtout « écriture à tort ≤ 2 % ») ?
2. Un modèle en ligne pour le banc, avec phrases fictives : accord du Lead ?
3. Délai maximal accepté pour la compréhension seule (le reste de la chaîne vocale s'y ajoute) ?
4. Faut-il garder les règles actuelles en secours à long terme, ou les retirer une fois le modèle jugé fiable ?

## Traçabilité
FR-003, FR-004, FR-007, FR-016 (doute → revue humaine) · NFR-001, NFR-003, NFR-004, NFR-007, NFR-013 · règles 3, 4, 6, 7 du projet.
